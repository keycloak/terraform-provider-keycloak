package keycloak

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/keycloak/terraform-provider-keycloak/keycloak/types"
)

type OpenidClientRole struct {
	Id                 string `json:"id"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	ScopeParamRequired bool   `json:"scopeParamRequired"`
	ClientRole         bool   `json:"clientRole"`
	ContainerId        string `json:"ContainerId"`
}

type OpenidClientSecret struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type OpenidClientAuthorizationSettings struct {
	PolicyEnforcementMode         string `json:"policyEnforcementMode,omitempty"`
	DecisionStrategy              string `json:"decisionStrategy,omitempty"`
	AllowRemoteResourceManagement bool   `json:"allowRemoteResourceManagement"`
	KeepDefaults                  bool   `json:"-"`
}

type OpenidClient struct {
	Id                                 string                                   `json:"id,omitempty"`
	ClientId                           string                                   `json:"clientId"`
	RealmId                            string                                   `json:"-"`
	ClientSecretUnreadable             bool                                     `json:"-"` // 403 on its secret: Keycloak 26.8+ shows it to manage-clients only
	Name                               string                                   `json:"name"`
	Protocol                           string                                   `json:"protocol"` // always openid-connect for this resource
	ClientAuthenticatorType            string                                   `json:"clientAuthenticatorType"`
	ClientSecret                       string                                   `json:"secret,omitempty"`
	Enabled                            bool                                     `json:"enabled"`
	Description                        string                                   `json:"description"`
	PublicClient                       bool                                     `json:"publicClient"`
	BearerOnly                         bool                                     `json:"bearerOnly"`
	StandardFlowEnabled                bool                                     `json:"standardFlowEnabled"`
	ImplicitFlowEnabled                bool                                     `json:"implicitFlowEnabled"`
	DirectAccessGrantsEnabled          bool                                     `json:"directAccessGrantsEnabled"`
	ServiceAccountsEnabled             bool                                     `json:"serviceAccountsEnabled"`
	FrontChannelLogoutEnabled          bool                                     `json:"frontchannelLogout"`
	AuthorizationServicesEnabled       bool                                     `json:"authorizationServicesEnabled"`
	ValidRedirectUris                  []string                                 `json:"redirectUris"`
	WebOrigins                         []string                                 `json:"webOrigins"`
	AdminUrl                           string                                   `json:"adminUrl"`
	BaseUrl                            string                                   `json:"baseUrl"`
	RootUrl                            *string                                  `json:"rootUrl,omitempty"`
	FullScopeAllowed                   bool                                     `json:"fullScopeAllowed"`
	Attributes                         OpenidClientAttributes                   `json:"attributes"`
	AuthorizationSettings              *OpenidClientAuthorizationSettings       `json:"authorizationSettings,omitempty"`
	ConsentRequired                    bool                                     `json:"consentRequired"`
	AuthenticationFlowBindingOverrides OpenidAuthenticationFlowBindingOverrides `json:"authenticationFlowBindingOverrides,omitempty"`
	AlwaysDisplayInConsole             bool                                     `json:"alwaysDisplayInConsole"`
}

type OpenidClientAttributes struct {
	PkceCodeChallengeMethod                  string                           `json:"pkce.code.challenge.method"`
	RequireDPoPBoundTokens                   types.KeycloakBoolQuoted         `json:"dpop.bound.access.tokens,omitempty"`
	ExcludeSessionStateFromAuthResponse      types.KeycloakBoolQuoted         `json:"exclude.session.state.from.auth.response"`
	ExcludeIssuerFromAuthResponse            types.KeycloakBoolQuoted         `json:"exclude.issuer.from.auth.response"`
	AccessTokenLifespan                      string                           `json:"access.token.lifespan"`
	LoginTheme                               string                           `json:"login_theme"`
	ClientOfflineSessionIdleTimeout          string                           `json:"client.offline.session.idle.timeout,omitempty"`
	DisplayOnConsentScreen                   types.KeycloakBoolQuoted         `json:"display.on.consent.screen"`
	ConsentScreenText                        string                           `json:"consent.screen.text"`
	ClientOfflineSessionMaxLifespan          string                           `json:"client.offline.session.max.lifespan,omitempty"`
	ClientSessionIdleTimeout                 string                           `json:"client.session.idle.timeout,omitempty"`
	ClientSessionMaxLifespan                 string                           `json:"client.session.max.lifespan,omitempty"`
	UseRefreshTokens                         types.KeycloakBoolQuoted         `json:"use.refresh.tokens"`
	UseRefreshTokensClientCredentials        types.KeycloakBoolQuoted         `json:"client_credentials.use_refresh_token"`
	BackchannelLogoutUrl                     string                           `json:"backchannel.logout.url"`
	FrontchannelLogoutUrl                    string                           `json:"frontchannel.logout.url"`
	BackchannelLogoutRevokeOfflineTokens     types.KeycloakBoolQuoted         `json:"backchannel.logout.revoke.offline.tokens"`
	BackchannelLogoutSessionRequired         types.KeycloakBoolQuoted         `json:"backchannel.logout.session.required"`
	ExtraConfig                              map[string]interface{}           `json:"-"`
	Oauth2DeviceAuthorizationGrantEnabled    types.KeycloakBoolQuoted         `json:"oauth2.device.authorization.grant.enabled"`
	Oauth2DeviceCodeLifespan                 string                           `json:"oauth2.device.code.lifespan,omitempty"`
	Oauth2DevicePollingInterval              string                           `json:"oauth2.device.polling.interval,omitempty"`
	Oauth2JwtAuthorizationGrantEnabled       types.KeycloakBoolQuoted         `json:"oauth2.jwt.authorization.grant.enabled"`
	Oauth2JwtAuthorizationGrantIdp           string                           `json:"oauth2.jwt.authorization.grant.idp,omitempty"`
	PostLogoutRedirectUris                   types.KeycloakSliceHashDelimited `json:"post.logout.redirect.uris,omitempty"`
	StandardTokenExchangeEnabled             types.KeycloakBoolQuoted         `json:"standard.token.exchange.enabled,omitempty"`
	AllowRefreshTokenInStandardTokenExchange string                           `json:"standard.token.exchange.enableRefreshRequestedTokenType,omitempty"`
}

type OpenidAuthenticationFlowBindingOverrides struct {
	BrowserId     string `json:"browser"`
	DirectGrantId string `json:"direct_grant"`
}

func (keycloakClient *KeycloakClient) GetOpenidClientServiceAccountUserId(ctx context.Context, realmId, clientId string) (*User, error) {
	userId, err := keycloakClient.getServiceAccountUserIdFromRepresentation(ctx, realmId, clientId)
	if err != nil {
		return nil, err
	}

	if userId == "" {
		return keycloakClient.getLegacyServiceAccountUser(ctx, realmId, clientId)
	}

	return keycloakClient.GetUser(ctx, realmId, userId)
}

func (keycloakClient *KeycloakClient) ResolveOpenidClientServiceAccountUserId(ctx context.Context, realmId, clientId string) (string, error) {
	userId, err := keycloakClient.getServiceAccountUserIdFromRepresentation(ctx, realmId, clientId)
	if err != nil || userId != "" {
		return userId, err
	}

	user, err := keycloakClient.getLegacyServiceAccountUser(ctx, realmId, clientId)
	if err != nil {
		return "", err
	}

	return user.Id, nil
}

// Keycloak 27.0 added serviceAccountUserId to the client representation and
// removed the service-account-user endpoint. Before 27.0 this id is empty.
func (keycloakClient *KeycloakClient) getServiceAccountUserIdFromRepresentation(ctx context.Context, realmId, clientId string) (string, error) {
	var client struct {
		ServiceAccountUserId string `json:"serviceAccountUserId"`
	}

	err := keycloakClient.get(ctx, fmt.Sprintf("/realms/%s/clients/%s", realmId, clientId), &client, nil)
	if err != nil {
		return "", err
	}

	return client.ServiceAccountUserId, nil
}

func (keycloakClient *KeycloakClient) getLegacyServiceAccountUser(ctx context.Context, realmId, clientId string) (*User, error) {
	var serviceAccountUser User

	err := keycloakClient.get(ctx, fmt.Sprintf("/realms/%s/clients/%s/service-account-user", realmId, clientId), &serviceAccountUser, nil)
	if ErrorIs404(err) {
		return nil, fmt.Errorf("client %s has no service account user", clientId)
	}
	if err != nil {
		return nil, err
	}

	serviceAccountUser.RealmId = realmId

	return &serviceAccountUser, nil
}

func (keycloakClient *KeycloakClient) ValidateOpenidClient(ctx context.Context, client *OpenidClient) error {
	// Generated bearer-only clients retain standardFlowEnabled=true, although
	// the server never issues tokens for them. Preserve that stored flag.
	if client.BearerOnly && ((client.Id == "" && client.StandardFlowEnabled) || client.ImplicitFlowEnabled || client.DirectAccessGrantsEnabled || client.ServiceAccountsEnabled) {
		return fmt.Errorf("validation error: Keycloak cannot issue tokens for bearer-only clients; no oauth2 flows can be enabled for this client")
	}

	if !client.BearerOnly && (client.StandardFlowEnabled || client.ImplicitFlowEnabled) && len(client.ValidRedirectUris) == 0 {
		return fmt.Errorf("validation error: standard (authorization code) and implicit flows require at least one valid redirect uri")
	}

	if client.ServiceAccountsEnabled && client.PublicClient {
		return fmt.Errorf("validation error: service accounts (client credentials flow) cannot be enabled on public clients")
	}

	serverInfo, err := keycloakClient.GetServerInfo(ctx)
	if err != nil {
		return err
	}

	if client.Attributes.LoginTheme != "" && !serverInfo.ThemeIsInstalled("login", client.Attributes.LoginTheme) {
		return fmt.Errorf("validation error: theme \"%s\" does not exist on the server", client.Attributes.LoginTheme)
	}

	if client.Attributes.StandardTokenExchangeEnabled == true && client.PublicClient {
		return fmt.Errorf("validation error: standard token exchange cannot be enabled on public clients")
	}

	return nil
}

func (keycloakClient *KeycloakClient) NewOpenidClient(ctx context.Context, client *OpenidClient) error {
	client.Protocol = "openid-connect"

	_, location, err := keycloakClient.post(ctx, fmt.Sprintf("/realms/%s/clients", client.RealmId), client)
	if err != nil {
		return err
	}

	client.Id = getIdFromLocationHeader(location)

	if authorizationSettings := client.AuthorizationSettings; authorizationSettings != nil {
		if !(*authorizationSettings).KeepDefaults {
			resource, err := keycloakClient.GetOpenidClientAuthorizationResourceByName(ctx, client.RealmId, client.Id, "Default Resource")
			if err != nil {
				return err
			}
			// Only attempt to delete if the default resource exists
			// (Keycloak 26.5+ doesn't create default resources automatically)
			if resource != nil {
				err = keycloakClient.DeleteOpenidClientAuthorizationResource(ctx, resource.RealmId, resource.ResourceServerId, resource.Id)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// getOpenidClientSecret reads a client's secret into client. A refusal (403)
// is not an error: Keycloak 26.8 returns the secret only to manage-clients, and
// a caller that may view the client but not its secret gets the client with
// ClientSecretUnreadable set, so a read-only plan can still read it.
func (keycloakClient *KeycloakClient) getOpenidClientSecret(ctx context.Context, realmId string, client *OpenidClient) error {
	var clientSecret OpenidClientSecret

	err := keycloakClient.get(ctx, fmt.Sprintf("/realms/%s/clients/%s/client-secret", realmId, client.Id), &clientSecret, nil)
	if ErrorIs403(err) {
		client.ClientSecret = ""
		client.ClientSecretUnreadable = true
		return nil
	}
	if err != nil {
		return err
	}

	client.ClientSecret = clientSecret.Value
	return nil
}

func (keycloakClient *KeycloakClient) GetOpenidClients(ctx context.Context, realmId string, withSecrets bool) ([]*OpenidClient, error) {
	var clients []*OpenidClient

	err := keycloakClient.get(ctx, fmt.Sprintf("/realms/%s/clients", realmId), &clients, nil)
	if err != nil {
		return nil, err
	}

	for _, client := range clients {
		client.RealmId = realmId
		if !withSecrets {
			continue
		}

		err = keycloakClient.getOpenidClientSecret(ctx, realmId, client)
		if err != nil {
			return nil, err
		}
	}

	return clients, nil
}

func (keycloakClient *KeycloakClient) GetOpenidClient(ctx context.Context, realmId, id string) (*OpenidClient, error) {
	var client OpenidClient

	err := keycloakClient.get(ctx, fmt.Sprintf("/realms/%s/clients/%s", realmId, id), &client, nil)
	if err != nil {
		return nil, err
	}

	client.Id = id
	err = keycloakClient.getOpenidClientSecret(ctx, realmId, &client)
	if err != nil {
		return nil, err
	}

	client.RealmId = realmId

	if client.AuthorizationServicesEnabled {
		var authSettings OpenidClientAuthorizationSettings
		err = keycloakClient.get(ctx, fmt.Sprintf("/realms/%s/clients/%s/authz/resource-server", realmId, id), &authSettings, nil)
		if err != nil {
			return nil, err
		}
		client.AuthorizationSettings = &authSettings
	}

	return &client, nil
}

func (keycloakClient *KeycloakClient) GetOpenidClientByClientId(ctx context.Context, realmId, clientId string) (*OpenidClient, error) {
	var clients []OpenidClient

	params := map[string]string{
		"clientId": clientId,
	}

	err := keycloakClient.get(ctx, fmt.Sprintf("/realms/%s/clients", realmId), &clients, params)
	if err != nil {
		return nil, err
	}

	if len(clients) == 0 {
		return nil, fmt.Errorf("openid client with name %s does not exist", clientId)
	}

	client := clients[0]

	err = keycloakClient.getOpenidClientSecret(ctx, realmId, &client)
	if err != nil {
		return nil, err
	}

	client.RealmId = realmId

	return &client, nil
}

func (keycloakClient *KeycloakClient) GetOpenidClientByClientIdSkipSecret(ctx context.Context, realmId, clientId string) (*OpenidClient, error) {
	var clients []OpenidClient

	params := map[string]string{
		"clientId": clientId,
	}

	err := keycloakClient.get(ctx, fmt.Sprintf("/realms/%s/clients", realmId), &clients, params)
	if err != nil {
		return nil, err
	}

	if len(clients) == 0 {
		return nil, fmt.Errorf("openid client with name %s does not exist", clientId)
	}

	client := clients[0]

	client.RealmId = realmId

	return &client, nil
}

func (keycloakClient *KeycloakClient) UpdateOpenidClient(ctx context.Context, client *OpenidClient) error {
	client.Protocol = "openid-connect"

	err := keycloakClient.put(ctx, fmt.Sprintf("/realms/%s/clients/%s", client.RealmId, client.Id), client)
	if err != nil {
		return err
	}

	if client.AuthorizationServicesEnabled && client.AuthorizationSettings != nil {
		return keycloakClient.put(ctx, fmt.Sprintf("/realms/%s/clients/%s/authz/resource-server", client.RealmId, client.Id), client.AuthorizationSettings)
	}

	return nil
}

func (keycloakClient *KeycloakClient) DeleteOpenidClient(ctx context.Context, realmId, id string) error {
	return keycloakClient.delete(ctx, fmt.Sprintf("/realms/%s/clients/%s", realmId, id), nil)
}

func (keycloakClient *KeycloakClient) getOpenidClientScopes(ctx context.Context, realmId, clientId, t string) ([]*OpenidClientScope, error) {
	var scopes []*OpenidClientScope

	err := keycloakClient.get(ctx, fmt.Sprintf("/realms/%s/clients/%s/%s-client-scopes", realmId, clientId, t), &scopes, nil)
	if err != nil {
		return nil, err
	}

	return scopes, nil
}

func (keycloakClient *KeycloakClient) GetOpenidClientDefaultScopes(ctx context.Context, realmId, clientId string) ([]*OpenidClientScope, error) {
	return keycloakClient.getOpenidClientScopes(ctx, realmId, clientId, "default")
}

func (keycloakClient *KeycloakClient) GetOpenidClientOptionalScopes(ctx context.Context, realmId, clientId string) ([]*OpenidClientScope, error) {
	return keycloakClient.getOpenidClientScopes(ctx, realmId, clientId, "optional")
}

func (keycloakClient *KeycloakClient) attachOpenidClientScopes(ctx context.Context, realmId, clientId, t string, scopeNames []string) error {
	var openidClient OpenidClient
	// Validate existence without reading credentials: attaching scopes does not
	// need a secret, and internal admin clients can forbid secret retrieval.
	err := keycloakClient.get(ctx, fmt.Sprintf("/realms/%s/clients/%s", realmId, clientId), &openidClient, nil)
	if err != nil && ErrorIs404(err) {
		return fmt.Errorf("validation error: client with id %s does not exist", clientId)
	} else if err != nil {
		return err
	}

	allOpenidClientScopes, err := keycloakClient.ListOpenidClientScopesWithFilter(ctx, realmId, IncludeOpenidClientScopesMatchingNames(scopeNames))
	if err != nil {
		return err
	}

	foundNames := make(map[string]bool, len(allOpenidClientScopes))
	for _, s := range allOpenidClientScopes {
		foundNames[s.Name] = true
	}
	for _, name := range scopeNames {
		if !foundNames[name] {
			return fmt.Errorf("validation error: scope %s does not exist", name)
		}
	}

	var attachedClientScopes []*OpenidClientScope
	var duplicateScopeAssignmentErrorMessage string
	switch t {
	case "optional":
		attachedDefaultClientScopes, err := keycloakClient.GetOpenidClientDefaultScopes(ctx, realmId, clientId)
		if err != nil {
			return err
		}
		attachedClientScopes = append(attachedClientScopes, attachedDefaultClientScopes...)
		duplicateScopeAssignmentErrorMessage = "validation error: scope %s is already attached to client as a default scope"
	case "default":
		attachedOptionalClientScopes, err := keycloakClient.GetOpenidClientOptionalScopes(ctx, realmId, clientId)
		if err != nil {
			return err
		}
		attachedClientScopes = append(attachedClientScopes, attachedOptionalClientScopes...)
		duplicateScopeAssignmentErrorMessage = "validation error: scope %s is already attached to client as an optional scope"
	}

	for _, openidClientScope := range allOpenidClientScopes {
		for _, attachedClientScope := range attachedClientScopes {
			if openidClientScope.Id == attachedClientScope.Id {
				return fmt.Errorf(duplicateScopeAssignmentErrorMessage, attachedClientScope.Name)
			}
		}

		err := keycloakClient.put(ctx, fmt.Sprintf("/realms/%s/clients/%s/%s-client-scopes/%s", realmId, clientId, t, openidClientScope.Id), nil)
		if err != nil {
			return err
		}
	}

	return nil
}

func (keycloakClient *KeycloakClient) RegenerateOpenIdClientSecret(ctx context.Context, client *OpenidClient) (*OpenidClientSecret, error) {
	body, _, err := keycloakClient.post(ctx, fmt.Sprintf("/realms/%s/clients/%s/client-secret", client.RealmId, client.Id), nil)
	if err != nil {
		return nil, err
	}

	var clientSecret OpenidClientSecret
	if err := json.Unmarshal(body, &clientSecret); err != nil {
		return nil, err
	}

	return &clientSecret, nil
}

func (keycloakClient *KeycloakClient) AttachOpenidClientDefaultScopes(ctx context.Context, realmId, clientId string, scopeNames []string) error {
	return keycloakClient.attachOpenidClientScopes(ctx, realmId, clientId, "default", scopeNames)
}

func (keycloakClient *KeycloakClient) AttachOpenidClientOptionalScopes(ctx context.Context, realmId, clientId string, scopeNames []string) error {
	return keycloakClient.attachOpenidClientScopes(ctx, realmId, clientId, "optional", scopeNames)
}

func (keycloakClient *KeycloakClient) detachOpenidClientScopes(ctx context.Context, realmId, clientId, t string, scopeNames []string) error {
	allOpenidClientScopes, err := keycloakClient.ListOpenidClientScopesWithFilter(ctx, realmId, IncludeOpenidClientScopesMatchingNames(scopeNames))
	if err != nil {
		return err
	}

	for _, openidClientScope := range allOpenidClientScopes {
		err := keycloakClient.delete(ctx, fmt.Sprintf("/realms/%s/clients/%s/%s-client-scopes/%s", realmId, clientId, t, openidClientScope.Id), nil)
		if err != nil {
			return err
		}
	}

	return nil
}

func (keycloakClient *KeycloakClient) DetachOpenidClientDefaultScopes(ctx context.Context, realmId, clientId string, scopeNames []string) error {
	return keycloakClient.detachOpenidClientScopes(ctx, realmId, clientId, "default", scopeNames)
}

func (keycloakClient *KeycloakClient) DetachOpenidClientOptionalScopes(ctx context.Context, realmId, clientId string, scopeNames []string) error {
	return keycloakClient.detachOpenidClientScopes(ctx, realmId, clientId, "optional", scopeNames)
}

func (f *OpenidClientAttributes) UnmarshalJSON(data []byte) error {
	// Keycloak treats an omitted use.refresh.tokens attribute as true.
	f.UseRefreshTokens = true
	return unmarshalExtraConfig(data, reflect.ValueOf(f).Elem(), &f.ExtraConfig)
}

func (f *OpenidClientAttributes) MarshalJSON() ([]byte, error) {
	return marshalExtraConfig(reflect.ValueOf(f).Elem(), f.ExtraConfig)
}
