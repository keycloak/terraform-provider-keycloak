package keycloak

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/go-uuid"
	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/keycloak/terraform-provider-keycloak/mutex"

	"github.com/golang-jwt/jwt/v5"

	"golang.org/x/net/publicsuffix"

	"github.com/hashicorp/go-retryablehttp"
)

type KeycloakClient struct {
	baseUrl             string
	authUrl             string
	realm               string
	clientCredentials   *ClientCredentials
	tokenMu             sync.RWMutex // guards the tokens in clientCredentials
	httpClient          *http.Client
	initialLogin        bool
	userAgent           string
	version             *version.Version
	additionalHeaders   map[string]string
	debug               bool
	redHatSSO           bool
	accessTokenProvided bool
	keycloakVersion     string
	Mutex               *mutex.KeyValue

	// fgapv2Cached memoises the FGAPv2 feature-flag lookup, which is a
	// server-level setting that does not change during a Terraform run.
	fgapv2Mu     sync.Mutex
	fgapv2Cached *bool

	// realmCache remembers realm ids and names for a short while, see GetRealmNameByInternalId.
	realmCache realmCache

	serverInfo     *ServerInfo
	serverInfoErr  error
	serverInfoOnce sync.Once
}

// GetServerInfoCached returns the server info, fetching it from Keycloak on first use and
// caching it for the lifetime of the client. The server info (component types, installed
// providers, themes) is server-global and static, so it is safe to reuse across operations
// instead of hitting /serverinfo on every plan/apply.
func (keycloakClient *KeycloakClient) GetServerInfoCached(ctx context.Context) (*ServerInfo, error) {
	keycloakClient.serverInfoOnce.Do(func() {
		keycloakClient.serverInfo, keycloakClient.serverInfoErr = keycloakClient.GetServerInfo(ctx)
	})

	return keycloakClient.serverInfo, keycloakClient.serverInfoErr
}

type ClientCredentials struct {
	ClientId      string
	ClientSecret  string
	JWTSigningKey string
	JWTSigningAlg string
	JWTToken      string
	JWTTokenFile  string
	Username      string
	Password      string
	GrantType     string
	AccessToken   string `json:"access_token"`
	RefreshToken  string `json:"refresh_token"`
	TokenType     string `json:"token_type"`
}

const (
	apiUrl    = "/admin"
	issuerUrl = "%s/realms/%s"
	tokenUrl  = "%s/realms/%s/protocol/openid-connect/token"
)

// https://access.redhat.com/articles/2342881
var redHatSSO7VersionMap = map[int]string{
	6: "18.0.0",
	5: "15.0.6",
	4: "9.0.17",
}

func NewKeycloakClient(ctx context.Context, url, basePath, adminUrl, clientId, clientSecret, realm, username, password, accessToken, jwtSigningAlg, jwtSigningKey, jwtToken, jwtTokenFile string, initialLogin bool, clientTimeout int, caCert string, tlsInsecureSkipVerify bool, tlsClientCert string, tlsClientPrivateKey string, userAgent string, redHatSSO bool, additionalHeaders map[string]string, keycloakVersion string) (*KeycloakClient, error) {
	clientCredentials := &ClientCredentials{
		ClientId:      clientId,
		ClientSecret:  clientSecret,
		JWTSigningKey: jwtSigningKey,
		JWTSigningAlg: jwtSigningAlg,
		JWTToken:      jwtToken,
		JWTTokenFile:  jwtTokenFile,
	}

	if password != "" && username != "" {
		if clientId == "" {
			return nil, fmt.Errorf("client_id is required for password grant")
		}
		clientCredentials.Username = username
		clientCredentials.Password = password
		clientCredentials.GrantType = "password"
	} else if clientSecret != "" || jwtSigningKey != "" || jwtToken != "" || jwtTokenFile != "" {
		if clientId == "" && clientSecret != "" {
			return nil, fmt.Errorf("client_id is required for client secret authentication")
		}
		if clientId == "" && jwtSigningKey != "" && jwtToken == "" && jwtTokenFile == "" {
			return nil, fmt.Errorf("client_id is required when using jwt_signing_key because it is used for the JWT iss/sub claims")
		}
		clientCredentials.GrantType = "client_credentials"
	} else if accessToken != "" {
		clientCredentials.AccessToken = accessToken
		clientCredentials.TokenType = "bearer"
	} else {
		if initialLogin {
			return nil, fmt.Errorf("must specify client id, username and password for password grant, either client id and client secret or JWT Signing Key for client credentials grant")
		} else {
			tflog.Warn(ctx, "missing required keycloak credentials, but proceeding anyways as initial_login is false")
		}
	}

	httpClient, err := newHttpClient(tlsInsecureSkipVerify, clientTimeout, caCert, tlsClientCert, tlsClientPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create http client: %v", err)
	}

	authUrl := url + basePath
	baseUrl := authUrl
	if adminUrl != "" {
		baseUrl = adminUrl + basePath
	}

	keycloakClient := KeycloakClient{
		baseUrl:             baseUrl,
		authUrl:             authUrl,
		clientCredentials:   clientCredentials,
		httpClient:          httpClient,
		initialLogin:        initialLogin,
		realm:               realm,
		userAgent:           userAgent,
		redHatSSO:           redHatSSO,
		additionalHeaders:   additionalHeaders,
		accessTokenProvided: accessToken != "",
		keycloakVersion:     keycloakVersion,
		Mutex:               mutex.New(),
	}

	if accessToken == "" && keycloakClient.initialLogin {
		err = keycloakClient.login(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to perform initial login to Keycloak: %v", err)
		}
	}

	if tfLog, ok := os.LookupEnv("TF_LOG"); ok && tfLog == "DEBUG" {
		keycloakClient.debug = true
	}

	return &keycloakClient, nil
}

func (keycloakClient *KeycloakClient) login(ctx context.Context) error {

	if !keycloakClient.accessTokenProvided {
		accessTokenUrl := fmt.Sprintf(tokenUrl, keycloakClient.authUrl, keycloakClient.realm)
		accessTokenData, err := keycloakClient.getAuthenticationFormData(ctx, accessTokenUrl)
		if err != nil {
			return err
		}

		tflog.Debug(ctx, "Login request", map[string]interface{}{
			"request": redactFormData(accessTokenData),
		})

		accessTokenRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, accessTokenUrl, strings.NewReader(accessTokenData.Encode()))
		if err != nil {
			return err
		}

		keycloakClient.applyAdditionalHeaders(accessTokenRequest)

		accessTokenRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		if keycloakClient.userAgent != "" {
			accessTokenRequest.Header.Set("User-Agent", keycloakClient.userAgent)
		}

		accessTokenResponse, err := keycloakClient.httpClient.Do(accessTokenRequest)
		if err != nil {
			return err
		}
		defer accessTokenResponse.Body.Close()
		if accessTokenResponse.StatusCode != http.StatusOK {
			return fmt.Errorf("error sending POST request to %s: %s", accessTokenUrl, accessTokenResponse.Status)
		}

		body, err := io.ReadAll(accessTokenResponse.Body)
		if err != nil {
			return fmt.Errorf("cannot read token endpoint response: %w", err)
		}

		tflog.Debug(ctx, "Login response", map[string]interface{}{
			"response": redactedLogBody(body, false),
		})

		credentials, err := decodeTokenResponse(body)
		if err != nil {
			return err
		}
		keycloakClient.setTokens(credentials)
	} else {
		tflog.Debug(ctx, "Using provided access_token")
	}

	info, err := keycloakClient.GetServerInfo(ctx)
	if err != nil {
		return err
	}

	// On Keycloak 26.4+ a service account that cannot read the restricted
	// /admin/serverinfo endpoint still gets a successful (HTTP 200) response, but
	// with an empty systemInfo (and therefore an empty version) rather than an
	// HTTP error. resolveServerVersion handles that empty-version case.
	v, err := resolveServerVersion(ctx, info.SystemInfo.ServerVersion, keycloakClient.keycloakVersion)
	if err != nil {
		return err
	}

	if keycloakClient.redHatSSO {
		keycloakVersion, err := version.NewVersion(redHatSSO7VersionMap[v.Segments()[1]])
		if err != nil {
			return err
		}

		keycloakClient.version = keycloakVersion
	} else {
		keycloakClient.version = v
	}

	return nil
}

// resolveServerVersion turns the raw version reported by Keycloak's
// /admin/serverinfo endpoint into a parsed version, normalizing the Red Hat
// build suffixes (".GA" and ".redhat-*") that some distributions append.
//
// Keycloak 26.4+ restricts /admin/serverinfo to master-realm admins and users
// with the view-system role (since 26.5.4, the manage-realms role grants it
// too), so service accounts in other realms receive an empty version. When that
// happens we fall back to the explicitly configured keycloak_version, and
// failing that to the latest version this provider has been tested against, so
// the provider keeps working instead of hard-failing. See
// https://github.com/keycloak/terraform-provider-keycloak/issues/1342.
func resolveServerVersion(ctx context.Context, reportedVersion, configuredVersion string) (*version.Version, error) {
	serverVersion := reportedVersion
	if serverVersion == "" {
		if configuredVersion != "" {
			serverVersion = configuredVersion
			tflog.Info(ctx, "the Keycloak server did not report its version; using the configured keycloak_version", map[string]interface{}{
				"keycloak_version": serverVersion,
			})
		} else {
			serverVersion = string(Version_Latest)
			tflog.Warn(ctx, "the Keycloak server did not report its version; assuming the latest version this provider was tested against", map[string]interface{}{
				"assumed_keycloak_version": serverVersion,
				"reason":                   "Keycloak 26.4+ restricts the /admin/serverinfo endpoint when the service account lacks the required role",
				"hint":                     "set the keycloak_version provider attribute (or the KEYCLOAK_VERSION environment variable) to pin the version, or grant the service account the manage-realms role of the realm-management client (Keycloak 26.5.4+) so the version can be detected automatically",
			})
		}
	}

	if strings.Contains(serverVersion, ".GA") {
		serverVersion = strings.ReplaceAll(serverVersion, ".GA", "")
	} else {
		regex, err := regexp.Compile(`\.redhat-\w+`)
		if err != nil {
			return nil, fmt.Errorf("error compiling Red Hat SSO version regex: %w", err)
		}

		// Strip the Red Hat build suffix (e.g. "18.0.0.redhat-00001") if present.
		if regex.MatchString(serverVersion) {
			serverVersion = regex.ReplaceAllString(serverVersion, "")
		}
	}

	v, err := version.NewVersion(serverVersion)
	if err != nil {
		// Make the failure actionable: the offending value differs depending on
		// whether it came from the server or from the configured keycloak_version.
		if reportedVersion == "" && configuredVersion != "" {
			return nil, fmt.Errorf("the configured keycloak_version %q could not be parsed: %w", configuredVersion, err)
		}
		return nil, fmt.Errorf("could not parse the Keycloak server version %q: %w", serverVersion, err)
	}

	return v, nil
}

func (keycloakClient *KeycloakClient) Refresh(ctx context.Context) error {

	if keycloakClient.accessTokenProvided {
		// If an access_token was provided, we skip refresh
		return nil
	}

	refreshTokenUrl := fmt.Sprintf(tokenUrl, keycloakClient.authUrl, keycloakClient.realm)
	refreshTokenData, err := keycloakClient.getAuthenticationFormData(ctx, refreshTokenUrl)
	if err != nil {
		return err
	}

	tflog.Debug(ctx, "Refresh request", map[string]interface{}{
		"request": redactFormData(refreshTokenData),
	})

	refreshTokenRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, refreshTokenUrl, strings.NewReader(refreshTokenData.Encode()))
	if err != nil {
		return err
	}

	keycloakClient.applyAdditionalHeaders(refreshTokenRequest)

	refreshTokenRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if keycloakClient.userAgent != "" {
		refreshTokenRequest.Header.Set("User-Agent", keycloakClient.userAgent)
	}

	refreshTokenResponse, err := keycloakClient.httpClient.Do(refreshTokenRequest)
	if err != nil {
		return err
	}

	defer refreshTokenResponse.Body.Close()

	body, err := io.ReadAll(refreshTokenResponse.Body)
	if err != nil {
		return fmt.Errorf("error refreshing credentials: cannot read the response of the token endpoint: %w", err)
	}

	tflog.Debug(ctx, "Refresh response", map[string]interface{}{
		"response": redactedLogBody(body, false),
	})

	// Handle 401 "User or client no longer has role permissions for client key" until I better understand why that happens in the first place
	if refreshTokenResponse.StatusCode == http.StatusBadRequest {
		tflog.Debug(ctx, "Unexpected 400, attempting to log in again")

		return keycloakClient.login(ctx)
	}

	// an error answer can be valid JSON as well, and must not replace a working token
	if refreshTokenResponse.StatusCode != http.StatusOK {
		return fmt.Errorf("error refreshing credentials: the token endpoint answered %s", refreshTokenResponse.Status)
	}

	credentials, err := decodeTokenResponse(body)
	if err != nil {
		return fmt.Errorf("error refreshing credentials: %w", err)
	}
	keycloakClient.setTokens(credentials)
	return nil
}

func decodeTokenResponse(body []byte) (*ClientCredentials, error) {
	var credentials ClientCredentials
	if err := json.Unmarshal(body, &credentials); err != nil {
		return nil, fmt.Errorf("cannot decode token endpoint response: %w", err)
	}
	if strings.TrimSpace(credentials.AccessToken) == "" || strings.TrimSpace(credentials.TokenType) == "" {
		return nil, fmt.Errorf("token endpoint response is missing access_token or token_type")
	}
	return &credentials, nil
}

func (keycloakClient *KeycloakClient) getAuthenticationFormData(ctx context.Context, kc_url string) (url.Values, error) {
	authenticationFormData := url.Values{}
	if keycloakClient.clientCredentials.ClientId != "" {
		authenticationFormData.Set("client_id", keycloakClient.clientCredentials.ClientId)
	}
	authenticationFormData.Set("grant_type", keycloakClient.clientCredentials.GrantType)

	if keycloakClient.clientCredentials.GrantType == "password" {
		authenticationFormData.Set("username", keycloakClient.clientCredentials.Username)
		authenticationFormData.Set("password", keycloakClient.clientCredentials.Password)

		if keycloakClient.clientCredentials.ClientSecret != "" {
			authenticationFormData.Set("client_secret", keycloakClient.clientCredentials.ClientSecret)
		}

	} else if keycloakClient.clientCredentials.GrantType == "client_credentials" {
		if len(keycloakClient.clientCredentials.JWTToken) > 0 || len(keycloakClient.clientCredentials.JWTTokenFile) > 0 || len(keycloakClient.clientCredentials.JWTSigningKey) > 0 {
			var signedJWT string
			var err error
			signedJWT, err = keycloakClient.clientCredentials.JWTToken, nil
			if len(signedJWT) == 0 && len(keycloakClient.clientCredentials.JWTTokenFile) > 0 {
				var content []byte
				content, err = os.ReadFile(keycloakClient.clientCredentials.JWTTokenFile)
				if err != nil {
					return nil, fmt.Errorf("failed to read JWT token from file: %v", err)
				}
				signedJWT = strings.TrimSpace(string(content))
			}

			if len(signedJWT) == 0 {
				signedJWT, err = NewSignedJWT(
					ctx,
					fmt.Sprintf(issuerUrl, keycloakClient.baseUrl, keycloakClient.realm),
					keycloakClient.clientCredentials.ClientId,
					keycloakClient.clientCredentials.JWTSigningAlg,
					keycloakClient.clientCredentials.JWTSigningKey,
				)
				if err != nil {
					return nil, fmt.Errorf("failed to create signed JWT: %v", err)
				}
			}

			authenticationFormData.Set("client_assertion_type", "urn:ietf:params:oauth:client-assertion-type:jwt-bearer")
			authenticationFormData.Set("client_assertion", signedJWT)
		} else {
			authenticationFormData.Set("client_secret", keycloakClient.clientCredentials.ClientSecret)
		}
	}

	return authenticationFormData, nil
}

func (keycloakClient *KeycloakClient) applyAdditionalHeaders(request *http.Request) {
	for header, value := range keycloakClient.additionalHeaders {
		if strings.EqualFold(header, "host") {
			request.Host = value
		} else {
			request.Header.Set(header, value)
		}
	}
}

// setTokens stores a new set of tokens. Requests are built on other goroutines while a token is refreshed.
func (keycloakClient *KeycloakClient) setTokens(tokens *ClientCredentials) {
	keycloakClient.tokenMu.Lock()
	defer keycloakClient.tokenMu.Unlock()

	keycloakClient.clientCredentials.AccessToken = tokens.AccessToken
	keycloakClient.clientCredentials.RefreshToken = tokens.RefreshToken
	keycloakClient.clientCredentials.TokenType = tokens.TokenType
}

// AccessTokenProvided reports whether the provider was given an access token instead of credentials. Such a token
// cannot be refreshed.
func (keycloakClient *KeycloakClient) AccessTokenProvided() bool {
	return keycloakClient.accessTokenProvided
}

func (keycloakClient *KeycloakClient) tokenTypeAndAccessToken() (string, string) {
	keycloakClient.tokenMu.RLock()
	defer keycloakClient.tokenMu.RUnlock()

	return keycloakClient.clientCredentials.TokenType, keycloakClient.clientCredentials.AccessToken
}

func (keycloakClient *KeycloakClient) addRequestHeaders(request *http.Request) {
	tokenType, accessToken := keycloakClient.tokenTypeAndAccessToken()

	keycloakClient.applyAdditionalHeaders(request)

	request.Header.Set("Authorization", fmt.Sprintf("%s %s", tokenType, accessToken))
	request.Header.Set("Accept", "application/json")

	if keycloakClient.userAgent != "" {
		request.Header.Set("User-Agent", keycloakClient.userAgent)
	}

	if request.Header.Get("Content-type") == "" && (request.Method == http.MethodPost || request.Method == http.MethodPut || request.Method == http.MethodDelete) {
		request.Header.Set("Content-type", "application/json")
	}
}

/*
*
Sends an HTTP request and refreshes credentials on 403 or 401 errors
*/
func (keycloakClient *KeycloakClient) sendRequest(ctx context.Context, request *http.Request, body []byte) ([]byte, string, error) {
	if !keycloakClient.initialLogin {
		keycloakClient.initialLogin = true
		err := keycloakClient.login(ctx)
		if err != nil {
			return nil, "", fmt.Errorf("error logging in: %s", err)
		}
	}

	requestMethod := request.Method
	requestPath := request.URL.Path

	requestLogArgs := map[string]interface{}{
		"method": requestMethod,
		"path":   requestPath,
	}

	if body != nil {
		request.Body = io.NopCloser(bytes.NewReader(body))
		requestLogArgs["body"] = redactedLogBody(body, keycloakClient.debug)
	}

	tflog.Debug(ctx, "Sending request", requestLogArgs)

	keycloakClient.addRequestHeaders(request)

	response, err := keycloakClient.httpClient.Do(request)
	if err != nil {
		return nil, "", fmt.Errorf("error sending request: %v", err)
	}
	defer response.Body.Close()

	// Unauthorized: Token could have expired
	// Forbidden: After creating a realm, following GETs for the realm return 403 until you refresh
	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
		tflog.Debug(ctx, "Got unexpected response, attempting refresh", map[string]interface{}{
			"status": response.Status,
		})

		err := keycloakClient.Refresh(ctx)
		if err != nil {
			return nil, "", fmt.Errorf("error refreshing credentials: %s", err)
		}

		keycloakClient.addRequestHeaders(request)

		if body != nil {
			request.Body = io.NopCloser(bytes.NewReader(body))
		}
		response, err = keycloakClient.httpClient.Do(request)
		if err != nil {
			return nil, "", fmt.Errorf("error sending request after refresh: %v", err)
		}
		defer response.Body.Close()
	}

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, "", err
	}

	responseLogArgs := map[string]interface{}{
		"status": response.Status,
	}

	if len(responseBody) != 0 && request.URL.Path != "/auth/admin/serverinfo" {
		responseLogArgs["body"] = redactedLogBody(responseBody, false)
	}

	tflog.Debug(ctx, "Received response", responseLogArgs)

	if response.StatusCode >= 400 {
		errorMessage := fmt.Sprintf("error sending %s request to %s: %s.", request.Method, request.URL.Path, response.Status)

		if len(responseBody) != 0 {
			errorMessage = fmt.Sprintf("%s Response body: %s", errorMessage, responseBody)
		}

		return nil, "", &ApiError{
			Code:    response.StatusCode,
			Message: errorMessage,
		}
	}

	return responseBody, response.Header.Get("Location"), nil
}

func (keycloakClient *KeycloakClient) get(ctx context.Context, path string, resource interface{}, params map[string]string) error {
	body, err := keycloakClient.getRaw(ctx, path, params)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, resource); err != nil {
		// the response is left out: it can hold a secret, for example when a client secret is read
		return fmt.Errorf("error reading the response of GET %s: %w", path, err)
	}

	return nil
}

func (keycloakClient *KeycloakClient) getRaw(ctx context.Context, path string, params map[string]string) ([]byte, error) {
	resourceUrl := keycloakClient.baseUrl + apiUrl + path

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, resourceUrl, nil)
	if err != nil {
		return nil, err
	}

	if params != nil {
		query := url.Values{}
		for k, v := range params {
			query.Add(k, v)
		}
		request.URL.RawQuery = query.Encode()
	}

	body, _, err := keycloakClient.sendRequest(ctx, request, nil)
	return body, err
}

func (keycloakClient *KeycloakClient) sendRaw(ctx context.Context, path string, requestBody []byte) ([]byte, error) {
	resourceUrl := keycloakClient.baseUrl + apiUrl + path

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, resourceUrl, nil)
	if err != nil {
		return nil, err
	}

	body, _, err := keycloakClient.sendRequest(ctx, request, requestBody)

	return body, err
}

func (keycloakClient *KeycloakClient) post(ctx context.Context, path string, requestBody interface{}) ([]byte, string, error) {
	resourceUrl := keycloakClient.baseUrl + apiUrl + path

	payload, err := keycloakClient.marshal(requestBody)
	if err != nil {
		return nil, "", err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, resourceUrl, nil)
	if err != nil {
		return nil, "", err
	}

	body, location, err := keycloakClient.sendRequest(ctx, request, payload)

	return body, location, err
}

func (keycloakClient *KeycloakClient) put(ctx context.Context, path string, requestBody interface{}) error {
	resourceUrl := keycloakClient.baseUrl + apiUrl + path

	payload, err := keycloakClient.marshal(requestBody)
	if err != nil {
		return err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPut, resourceUrl, nil)
	if err != nil {
		return err
	}

	_, _, err = keycloakClient.sendRequest(ctx, request, payload)

	return err
}

func (keycloakClient *KeycloakClient) delete(ctx context.Context, path string, requestBody interface{}) error {
	resourceUrl := keycloakClient.baseUrl + apiUrl + path

	var (
		payload []byte
		err     error
	)

	if requestBody != nil {
		payload, err = keycloakClient.marshal(requestBody)
		if err != nil {
			return err
		}
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodDelete, resourceUrl, nil)
	if err != nil {
		return err
	}

	_, _, err = keycloakClient.sendRequest(ctx, request, payload)

	return err
}

func (keycloakClient *KeycloakClient) marshal(body interface{}) ([]byte, error) {
	if keycloakClient.debug {
		return json.MarshalIndent(body, "", "    ")
	}

	return json.Marshal(body)
}

func RetryPolicy(ctx context.Context, resp *http.Response, err error) (bool, error) {
	// do retry on context.Canceled or context.DeadlineExceeded
	if ctx.Err() != nil {
		return true, ctx.Err()
	}

	// Connection errors come without a response, so let the default
	// policy decide (it retries unless the error is permanent, e.g. a
	// TLS certificate verification failure).
	if err != nil || resp == nil {
		return retryablehttp.DefaultRetryPolicy(ctx, resp, err)
	}

	// 429 Too Many Requests is recoverable. Sometimes the server puts
	// a Retry-After response header to indicate when the server is
	// available to start processing request from client.
	if resp.StatusCode == http.StatusTooManyRequests {
		return true, nil
	}

	// Check the response code. We retry on 500-range responses to allow
	// the server time to recover, as 500's are typically not permanent
	// errors and may relate to outages on the server side. This will catch
	// invalid response codes as well, like 0 and 999.
	if resp.StatusCode == 0 || (resp.StatusCode >= 500 && resp.StatusCode != http.StatusNotImplemented) {
		return true, nil
	}

	return false, nil
}

func newHttpClient(tlsInsecureSkipVerify bool, clientTimeout int, caCert string, tlsClientCert string, tlsClientPrivateKey string) (*http.Client, error) {
	cookieJar, err := cookiejar.New(&cookiejar.Options{
		PublicSuffixList: publicsuffix.List,
	})
	if err != nil {
		return nil, err
	}

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: tlsInsecureSkipVerify},
		Proxy:           http.ProxyFromEnvironment,
	}
	transport.MaxIdleConnsPerHost = 100

	if caCert != "" {
		caCertPool := x509.NewCertPool()
		if !caCertPool.AppendCertsFromPEM([]byte(caCert)) {
			return nil, fmt.Errorf("root_ca_certificate does not contain a valid PEM certificate; it must be the PEM content of the CA certificate, not a file path")
		}
		transport.TLSClientConfig.RootCAs = caCertPool
	}

	if tlsClientCert != "" && tlsClientPrivateKey != "" {
		clientKeyPairCert, err := tls.X509KeyPair([]byte(tlsClientCert), []byte(tlsClientPrivateKey))
		if err != nil {
			return nil, err
		}
		transport.TLSClientConfig.Certificates = []tls.Certificate{clientKeyPairCert}
	}

	retryClient := retryablehttp.NewClient()
	retryClient.CheckRetry = RetryPolicy
	retryClient.RetryMax = 5
	retryClient.RetryWaitMin = time.Second * 1
	retryClient.RetryWaitMax = time.Second * 60
	// Hand the last response back to the caller once retries run out, so
	// the Keycloak error body and status code are still reported.
	retryClient.ErrorHandler = retryablehttp.PassthroughErrorHandler
	// The inner client follows redirects, so it holds the cookie jar: it
	// keeps cookies set by intermediate responses and, like any http.Client
	// with a Jar, lets them replace same-name cookies the caller set.
	retryClient.HTTPClient.Jar = cookieJar
	retryClient.HTTPClient.Transport = &replacedCallerCookiesTransport{next: transport}
	// http.Client adds the jar's cookies to the request it is given, and
	// retryablehttp reuses that request for every attempt, so reset the
	// Cookie header to what the caller sent before each retry. Otherwise a
	// retry after a response that rotated a cookie sends both values.
	retryClient.PrepareRetry = restoreCallerCookies

	httpClient := retryClient.StandardClient()
	httpClient.Timeout = time.Second * time.Duration(clientTimeout)
	httpClient.Transport = &callerCookiesTransport{next: httpClient.Transport}

	return httpClient, nil
}

type callerCookiesKey struct{}

// callerCookies holds the Cookie header the caller set. A response that sets
// a cookie with the same name removes it, so a retry does not bring back a
// value that a redirect already replaced or deleted.
type callerCookies struct {
	mu     sync.Mutex
	header []string
	// origin is the URL of the caller's request. Caller cookies are only
	// removed when a response sets a same-name cookie that would be sent
	// back to this host, so a cookie set by another host (e.g. after a
	// cross-host redirect) does not strip them from a retry.
	origin *url.URL
}

// cookieScope is the host scope of a cookie set by a response.
type cookieScope struct {
	host     string
	hostOnly bool
}

// drop removes the caller cookies that set, sent in the response to a
// request for respURL, replaces for the original host, the same way
// http.Client does for the redirect that follows such a response, but only
// for cookies whose host scope covers the original request's host.
func (c *callerCookies) drop(respURL *url.URL, set []*http.Cookie) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.header) == 0 || len(set) == 0 {
		return
	}
	originHost := strings.ToLower(c.origin.Hostname())
	names := make(map[string]bool, len(set))
	for _, cookie := range set {
		if scope, ok := cookieScopeFor(respURL, cookie); ok && scope.covers(originHost) {
			names[cookie.Name] = true
		}
	}
	if len(names) == 0 {
		return
	}
	parsed := (&http.Request{Header: http.Header{"Cookie": c.header}}).Cookies()
	kept := make([]string, 0, len(parsed))
	for _, cookie := range parsed {
		if !names[cookie.Name] {
			kept = append(kept, cookie.Name+"="+cookie.Value)
		}
	}
	if len(kept) == len(parsed) {
		return
	}
	c.header = nil
	if len(kept) > 0 {
		slices.Sort(kept)
		c.header = []string{strings.Join(kept, "; ")}
	}
}

// cookieScopeFor returns the host scope a Set-Cookie from respURL gets in
// the cookie jar. ok is false when the jar would reject the cookie.
func cookieScopeFor(respURL *url.URL, cookie *http.Cookie) (cookieScope, bool) {
	host := strings.ToLower(respURL.Hostname())
	domain := cookie.Domain
	if domain == "" {
		return cookieScope{host: host, hostOnly: true}, true
	}
	if _, err := netip.ParseAddr(host); err == nil {
		// IP hosts only accept their own address, as a host-only cookie.
		if strings.TrimPrefix(domain, ".") != host {
			return cookieScope{}, false
		}
		return cookieScope{host: host, hostOnly: true}, true
	}
	domain = strings.ToLower(strings.TrimPrefix(domain, "."))
	if domain == "" || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return cookieScope{}, false
	}
	if host != domain && !hasDotSuffix(host, domain) {
		return cookieScope{}, false
	}
	if suffix, _ := publicsuffix.PublicSuffix(domain); suffix == domain {
		// A public suffix is stored as a host-only cookie.
		return cookieScope{host: host, hostOnly: true}, true
	}
	return cookieScope{host: domain}, true
}

// covers reports whether a cookie with this scope is sent to host.
func (s cookieScope) covers(host string) bool {
	return s.host == host || (!s.hostOnly && hasDotSuffix(host, s.host))
}

func hasDotSuffix(s, suffix string) bool {
	return len(s) > len(suffix) && s[len(s)-len(suffix)-1] == '.' && s[len(s)-len(suffix):] == suffix
}

func (c *callerCookies) values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.header)
}

// callerCookiesTransport records the Cookie header the caller set, for
// restoreCallerCookies, and works on a copy of the request so the caller's
// request is not changed by the jar.
type callerCookiesTransport struct {
	next http.RoundTripper
}

func (t *callerCookiesTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	cookies := &callerCookies{header: slices.Clone(req.Header.Values("Cookie")), origin: req.URL}
	ctx := context.WithValue(req.Context(), callerCookiesKey{}, cookies)
	return t.next.RoundTrip(req.Clone(ctx))
}

// replacedCallerCookiesTransport sits under the inner client, so it sees
// every response of every attempt, redirects included, and removes the
// caller cookies that a response replaced or deleted. The jar keeps the
// newer values.
type replacedCallerCookiesTransport struct {
	next http.RoundTripper
}

func (t *replacedCallerCookiesTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.next.RoundTrip(req)
	if err == nil && len(resp.Header["Set-Cookie"]) > 0 {
		if cookies, ok := req.Context().Value(callerCookiesKey{}).(*callerCookies); ok {
			cookies.drop(req.URL, resp.Cookies())
		}
	}
	return resp, err
}

func restoreCallerCookies(req *http.Request) error {
	cookies, ok := req.Context().Value(callerCookiesKey{}).(*callerCookies)
	if !ok {
		return nil
	}
	// retryablehttp makes a shallow copy of the request before a retry, so
	// the header map is still shared with the previous attempt.
	req.Header = req.Header.Clone()
	req.Header.Del("Cookie")
	for _, cookie := range cookies.values() {
		req.Header.Add("Cookie", cookie)
	}
	return nil
}

func NewSignedJWT(ctx context.Context, url, clientId, alg, jwtSigningKey string) (string, error) {
	// Create the Claims
	jti, err := uuid.GenerateUUID()
	if err != nil {
		return "", fmt.Errorf("failed to generate JWT ID: %v", err)
	}

	claims := jwt.MapClaims{
		"jti": jti,
		"iss": clientId,
		"sub": clientId,
		"aud": url,
		"exp": jwt.NewNumericDate(time.Now().Add(time.Second * 60)),
		"iat": jwt.NewNumericDate(time.Now()),
	}

	signingMethod := jwt.GetSigningMethod(alg)
	if signingMethod == nil {
		return "", fmt.Errorf("unsupported signing method: %s", alg)
	}

	// Create the token
	token := jwt.NewWithClaims(jwt.GetSigningMethod(alg), claims)

	var key any
	if _, isRsa := signingMethod.(*jwt.SigningMethodRSA); isRsa {
		key, err = jwt.ParseRSAPrivateKeyFromPEM([]byte(jwtSigningKey))
	} else if _, isEcdsa := signingMethod.(*jwt.SigningMethodECDSA); isEcdsa {
		key, err = jwt.ParseECPrivateKeyFromPEM([]byte(jwtSigningKey))
	} else if _, isEd25519 := signingMethod.(*jwt.SigningMethodEd25519); isEd25519 {
		key, err = jwt.ParseEdPrivateKeyFromPEM([]byte(jwtSigningKey))
	} else {
		err = fmt.Errorf("unsupported signing method: %s", signingMethod)
	}

	if err != nil {
		return "", err
	}
	tokenString, err := token.SignedString(key)
	if err != nil {
		fmt.Println(err)
		return "", err
	}

	jwtClientAssertionArgs := map[string]any{
		"jti": jti,
	}
	tflog.Debug(ctx, "Generated client_assertion", jwtClientAssertionArgs)

	return tokenString, nil
}

// Expose the underlying http client for tests
func (kc *KeycloakClient) GetHttpClient() *http.Client {
	return kc.httpClient
}
