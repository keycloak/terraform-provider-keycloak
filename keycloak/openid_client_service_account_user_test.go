package keycloak

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/go-version"
)

type response struct {
	status int
	body   string
}

var (
	clientWithServiceAccountUserId    = response{http.StatusOK, `{"id":"abc","clientId":"app","serviceAccountsEnabled":true,"serviceAccountUserId":"user-id"}`}
	clientWithoutServiceAccountUserId = response{http.StatusOK, `{"id":"abc","clientId":"app","serviceAccountsEnabled":true}`}
	serviceAccountUser                = response{http.StatusOK, `{"id":"user-id","username":"service-account-app"}`}
	serviceAccountsDisabled           = response{http.StatusBadRequest, `{"error":"Service account not enabled for the client 'app'"}`}
)

// A path that is not in responses answers 404, like the service-account-user
// endpoint that Keycloak 27.0 removed.
func serviceAccountUserServer(t *testing.T, responses map[string]response) *KeycloakClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		answer, found := responses[r.URL.Path]
		if !found {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"HTTP 404 Not Found"}`))
			return
		}
		w.WriteHeader(answer.status)
		w.Write([]byte(answer.body))
	}))
	t.Cleanup(server.Close)
	return &KeycloakClient{
		baseUrl: server.URL, httpClient: server.Client(), initialLogin: true, accessTokenProvided: true,
		version:           version.Must(version.NewVersion("26.8.4")),
		clientCredentials: &ClientCredentials{AccessToken: "test", TokenType: "Bearer"},
	}
}

func TestServiceAccountUserIdIsReadWithoutTheUsersApi(t *testing.T) {
	for name, responses := range map[string]map[string]response{
		"Keycloak 27.0": {
			"/admin/realms/realm/clients/abc": clientWithServiceAccountUserId,
		},
		"before Keycloak 27.0": {
			"/admin/realms/realm/clients/abc":                      clientWithoutServiceAccountUserId,
			"/admin/realms/realm/clients/abc/service-account-user": serviceAccountUser,
		},
	} {
		t.Run(name, func(t *testing.T) {
			userId, err := serviceAccountUserServer(t, responses).ResolveOpenidClientServiceAccountUserId(context.Background(), "realm", "abc")
			if err != nil {
				t.Fatal(err)
			}
			if userId != "user-id" {
				t.Fatalf("want user-id, got %q", userId)
			}
		})
	}
}

func TestServiceAccountUserIsReadInFull(t *testing.T) {
	for name, responses := range map[string]map[string]response{
		"Keycloak 27.0": {
			"/admin/realms/realm/clients/abc":   clientWithServiceAccountUserId,
			"/admin/realms/realm/users/user-id": serviceAccountUser,
		},
		"before Keycloak 27.0, without access to the users API": {
			"/admin/realms/realm/clients/abc":                      clientWithoutServiceAccountUserId,
			"/admin/realms/realm/clients/abc/service-account-user": serviceAccountUser,
		},
	} {
		t.Run(name, func(t *testing.T) {
			user, err := serviceAccountUserServer(t, responses).GetOpenidClientServiceAccountUserId(context.Background(), "realm", "abc")
			if err != nil {
				t.Fatal(err)
			}
			if user.Id != "user-id" || user.Username != "service-account-app" || user.RealmId != "realm" {
				t.Fatalf("want the service account user, got %+v", user)
			}
		})
	}
}

func TestServiceAccountUserErrors(t *testing.T) {
	for name, test := range map[string]struct {
		responses map[string]response
		want      string
	}{
		"Keycloak 27.0, no service account user": {
			responses: map[string]response{"/admin/realms/realm/clients/abc": clientWithoutServiceAccountUserId},
			want:      "client abc has no service account user",
		},
		"before Keycloak 27.0, service accounts disabled": {
			responses: map[string]response{
				"/admin/realms/realm/clients/abc":                      clientWithoutServiceAccountUserId,
				"/admin/realms/realm/clients/abc/service-account-user": serviceAccountsDisabled,
			},
			want: "Service account not enabled for the client 'app'",
		},
		"the client cannot be read": {
			responses: map[string]response{"/admin/realms/realm/clients/abc/service-account-user": serviceAccountUser},
			want:      "/admin/realms/realm/clients/abc: 404",
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := serviceAccountUserServer(t, test.responses)

			_, idErr := client.ResolveOpenidClientServiceAccountUserId(context.Background(), "realm", "abc")
			_, userErr := client.GetOpenidClientServiceAccountUserId(context.Background(), "realm", "abc")
			for _, err := range []error{idErr, userErr} {
				if err == nil || !strings.Contains(err.Error(), test.want) {
					t.Fatalf("want an error with %q, got %v", test.want, err)
				}
			}
		})
	}
}
