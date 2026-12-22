package keycloak

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/go-version"
)

// Keycloak before 27.0.0 stores whatever builtIn a flow update sends, and 27.0.0 rejects a changed value with a 400. So
// updating an imported built-in flow must send back the value the flow has (https://github.com/keycloak/terraform-provider-keycloak/issues/1082).
func updateFlowServer(t *testing.T, builtIn bool) (*KeycloakClient, *map[string]interface{}) {
	t.Helper()

	sent := map[string]interface{}{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /admin/realms/realm/authentication/flows/flow-id", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{"id": "flow-id", "alias": "flow", "builtIn": builtIn})
	})
	mux.HandleFunc("PUT /admin/realms/realm/authentication/flows/flow-id", func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
			t.Error(err)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /admin/realms/realm/authentication/flows/parent/executions", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]map[string]interface{}{{"id": "execution-id", "flowId": "flow-id"}})
	})
	mux.HandleFunc("PUT /admin/realms/realm/authentication/flows/parent/executions", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return &KeycloakClient{
		baseUrl: server.URL, httpClient: server.Client(), initialLogin: true, accessTokenProvided: true,
		version:           version.Must(version.NewVersion("26.8.4")),
		clientCredentials: &ClientCredentials{AccessToken: "test", TokenType: "Bearer"},
	}, &sent
}

func TestUpdateAuthenticationFlowKeepsBuiltIn(t *testing.T) {
	for _, builtIn := range []bool{true, false} {
		client, sent := updateFlowServer(t, builtIn)

		if err := client.UpdateAuthenticationFlow(context.Background(), &AuthenticationFlow{Id: "flow-id", RealmId: "realm", Alias: "flow"}); err != nil {
			t.Fatal(err)
		}
		if (*sent)["builtIn"] != builtIn || (*sent)["topLevel"] != true {
			t.Errorf("flow with builtIn %t: sent builtIn %v, topLevel %v", builtIn, (*sent)["builtIn"], (*sent)["topLevel"])
		}
	}
}

func TestUpdateAuthenticationSubFlowKeepsBuiltIn(t *testing.T) {
	for _, builtIn := range []bool{true, false} {
		client, sent := updateFlowServer(t, builtIn)

		if err := client.UpdateAuthenticationSubFlow(context.Background(), &AuthenticationSubFlow{Id: "flow-id", RealmId: "realm", ParentFlowAlias: "parent", Alias: "flow"}); err != nil {
			t.Fatal(err)
		}
		if (*sent)["builtIn"] != builtIn || (*sent)["topLevel"] != false {
			t.Errorf("subflow with builtIn %t: sent builtIn %v, topLevel %v", builtIn, (*sent)["builtIn"], (*sent)["topLevel"])
		}
	}
}
