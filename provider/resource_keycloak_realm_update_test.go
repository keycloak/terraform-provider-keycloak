package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

const (
	realmUpdateTestRealm      = "realm-update-test"
	realmUpdateTestInternalId = "5a2d5b0c-3f6a-4d57-9d0e-0f6f1b1f7a11"
)

type realmUpdateTestRequest struct {
	method string
	// whether the realm's update lock was held while the request was served
	locked bool
	// the body of a PUT; raw, so that a missing field, null and {} can be told apart
	body map[string]json.RawMessage
}

// realmUpdateTestServer is a local API with a single realm. It records every read and write of that
// realm, see https://github.com/keycloak/terraform-provider-keycloak/issues/1031
type realmUpdateTestServer struct {
	t      *testing.T
	client *keycloak.KeycloakClient

	mu sync.Mutex
	// the key that readers and writers of the realm are expected to hold
	lockKey string
	// when set, reading the realm fails with this status
	readStatus int
	// the number of access tokens that were issued
	tokens int
	// when set, this access token is older than the realm: like Keycloak 26.0, the API then only
	// shows the name of the realm and rejects updates
	staleToken string
	realm      map[string]json.RawMessage
	requests   []realmUpdateTestRequest
}

func newRealmUpdateTestServer(t *testing.T, attributes map[string]interface{}) *realmUpdateTestServer {
	t.Helper()

	return newRealmUpdateTestServerWithClient(t, attributes, func(url string) (*keycloak.KeycloakClient, error) {
		return keycloak.NewKeycloakClient(context.Background(), url, "", "", "", "", "master", "", "", "test-token", "", "", "", "", false, 10, "", false, "", "", "", false, nil, "")
	})
}

// newRealmUpdateTestServerWithStaleToken returns an API whose client logged in before the realm was
// created, and can get a new access token.
func newRealmUpdateTestServerWithStaleToken(t *testing.T, attributes map[string]interface{}) *realmUpdateTestServer {
	t.Helper()

	server := newRealmUpdateTestServerWithClient(t, attributes, func(url string) (*keycloak.KeycloakClient, error) {
		return keycloak.NewKeycloakClient(context.Background(), url, "", "", "terraform", "client-secret", "master", "", "", "", "", "", "", "", true, 10, "", false, "", "", "", false, nil, "")
	})

	server.mu.Lock()
	defer server.mu.Unlock()
	if server.tokens != 1 {
		t.Fatalf("expected the client to have logged in once, got %d logins", server.tokens)
	}
	server.staleToken = "token-1"

	return server
}

func newRealmUpdateTestServerWithClient(t *testing.T, attributes map[string]interface{}, newClient func(url string) (*keycloak.KeycloakClient, error)) *realmUpdateTestServer {
	t.Helper()

	server := &realmUpdateTestServer{
		t:       t,
		lockKey: realmUpdateMutexKey(realmUpdateTestInternalId),
		realm:   map[string]json.RawMessage{},
	}
	server.set("id", realmUpdateTestInternalId)
	server.set("realm", realmUpdateTestRealm)
	server.set("enabled", true)
	server.set("sslRequired", "external")
	server.set("browserFlow", "browser")
	server.set("attributes", attributes)

	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)

	client, err := newClient(httpServer.URL)
	if err != nil {
		t.Fatal(err)
	}

	server.mu.Lock()
	server.client = client
	server.mu.Unlock()

	return server
}

func (server *realmUpdateTestServer) set(field string, value interface{}) {
	raw, err := json.Marshal(value)
	if err != nil {
		server.t.Fatal(err)
	}

	server.mu.Lock()
	defer server.mu.Unlock()
	server.realm[field] = raw
}

func (server *realmUpdateTestServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	server.mu.Lock()
	defer server.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")

	if r.URL.Path == "/admin/serverinfo" {
		fmt.Fprint(w, `{"systemInfo":{"version":"26.8.4"}}`)
		return
	}

	if r.URL.Path == "/realms/master/protocol/openid-connect/token" {
		server.tokens++
		fmt.Fprintf(w, `{"access_token":"token-%d","token_type":"Bearer","expires_in":300}`, server.tokens)
		return
	}

	if r.URL.Path != "/admin/realms/"+realmUpdateTestRealm {
		server.t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	stale := server.staleToken != "" && r.Header.Get("Authorization") == "Bearer "+server.staleToken

	request := realmUpdateTestRequest{method: r.Method, locked: true}
	if server.client != nil && server.client.Mutex.TryLock(server.lockKey) {
		server.client.Mutex.Unlock(server.lockKey)
		request.locked = false
	}

	switch r.Method {
	case http.MethodGet:
		if server.readStatus != 0 {
			w.WriteHeader(server.readStatus)
			return
		}

		realm := server.realm
		if stale {
			realm = map[string]json.RawMessage{"realm": server.realm["realm"]}
		}

		server.requests = append(server.requests, request)
		if err := json.NewEncoder(w).Encode(realm); err != nil {
			server.t.Error(err)
		}
	case http.MethodPut:
		if stale {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"error":"HTTP 403 Forbidden"}`)
			return
		}

		if err := json.NewDecoder(r.Body).Decode(&request.body); err != nil {
			server.t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		server.requests = append(server.requests, request)
		for field, value := range request.body {
			// like Keycloak: attributes are replaced as a whole, unless the request has none
			if field == "attributes" && string(value) == "null" {
				continue
			}
			server.realm[field] = value
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		server.t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// write returns the only update of the realm. The update and the read it is based on must both
// have happened while the realm's update lock was held.
func (server *realmUpdateTestServer) write(t *testing.T) map[string]json.RawMessage {
	t.Helper()

	server.mu.Lock()
	defer server.mu.Unlock()

	var body map[string]json.RawMessage
	for i, request := range server.requests {
		if request.method != http.MethodPut {
			continue
		}
		if body != nil {
			t.Fatal("the realm was updated more than once")
		}
		if !request.locked {
			t.Error("the realm was updated without the update lock")
		}
		if i == 0 || server.requests[i-1].method != http.MethodGet {
			t.Fatal("the realm was updated without reading it first")
		}
		if !server.requests[i-1].locked {
			t.Error("the realm was read for the update before the update lock was taken")
		}
		body = request.body
	}
	if body == nil {
		t.Fatal("the realm was not updated")
	}

	return body
}

// assertRealmUpdateTestAttributes checks the attributes of an update request. null and a missing
// field are never right: Keycloak resets the CIBA and PAR settings of the realm for both.
func assertRealmUpdateTestAttributes(t *testing.T, body map[string]json.RawMessage, expected map[string]interface{}) {
	t.Helper()

	raw, ok := body["attributes"]
	if !ok {
		t.Fatal("the update has no attributes field")
	}
	if string(raw) == "null" {
		t.Fatal("the update has null attributes")
	}

	var attributes map[string]interface{}
	if err := json.Unmarshal(raw, &attributes); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(attributes, expected) {
		t.Fatalf("expected the update to have the attributes %v, got %s", expected, raw)
	}
}

func assertRealmUpdateTestField(t *testing.T, body map[string]json.RawMessage, field, expected string) {
	t.Helper()

	var value string
	if err := json.Unmarshal(body[field], &value); err != nil || value != expected {
		t.Fatalf("expected the update to have %s %q, got %s", field, expected, body[field])
	}
}

// realmUpdateTestData returns the data of a resource that was applied with oldConfig and is now
// updated to newConfig, the way an update function gets it from Terraform.
func realmUpdateTestData(t *testing.T, resource *schema.Resource, oldConfig, newConfig map[string]interface{}) *schema.ResourceData {
	t.Helper()

	applied := schema.TestResourceDataRaw(t, resource.Schema, oldConfig)
	applied.SetId(realmUpdateTestRealm)
	state := applied.State()

	diff, err := schema.InternalMap(resource.Schema).Diff(context.Background(), state, sdkterraform.NewResourceConfigRaw(newConfig), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}

	data, err := schema.InternalMap(resource.Schema).Data(state, diff)
	if err != nil {
		t.Fatal(err)
	}

	return data
}

// An update of the realm sends the attributes that Keycloak has at that moment, changed by what the
// configuration adds, changes and removes. It never leaves them out, not even when only another
// setting of the realm changes.
func TestKeycloakRealmUpdateSendsMergedAttributes(t *testing.T) {
	for _, tc := range []struct {
		name string
		// the attributes of the realm in Keycloak
		current map[string]interface{}
		// the configured attributes before and after; nil means that the argument is not set
		oldConfig map[string]interface{}
		newConfig map[string]interface{}
		expected  map[string]interface{}
	}{
		{
			name:     "no attributes argument",
			current:  map[string]interface{}{"unmanaged": "x", "cibaExpiresIn": "300"},
			expected: map[string]interface{}{"unmanaged": "x", "cibaExpiresIn": "300"},
		},
		{
			name:      "attributes unchanged",
			current:   map[string]interface{}{"managed": "a", "unmanaged": "x", "cibaExpiresIn": "300"},
			oldConfig: map[string]interface{}{"managed": "a"},
			newConfig: map[string]interface{}{"managed": "a"},
			expected:  map[string]interface{}{"managed": "a", "unmanaged": "x", "cibaExpiresIn": "300"},
		},
		{
			name:      "managed attribute changed",
			current:   map[string]interface{}{"managed": "a", "unmanaged": "x"},
			oldConfig: map[string]interface{}{"managed": "a"},
			newConfig: map[string]interface{}{"managed": "b"},
			expected:  map[string]interface{}{"managed": "b", "unmanaged": "x"},
		},
		{
			name:      "managed attribute added",
			current:   map[string]interface{}{"unmanaged": "x"},
			newConfig: map[string]interface{}{"managed": "a"},
			expected:  map[string]interface{}{"managed": "a", "unmanaged": "x"},
		},
		{
			name:      "managed attribute removed",
			current:   map[string]interface{}{"managed": "a", "unmanaged": "x"},
			oldConfig: map[string]interface{}{"managed": "a"},
			newConfig: map[string]interface{}{},
			expected:  map[string]interface{}{"unmanaged": "x"},
		},
		{
			name:      "last attribute removed",
			current:   map[string]interface{}{"managed": "a"},
			oldConfig: map[string]interface{}{"managed": "a"},
			newConfig: map[string]interface{}{},
			expected:  map[string]interface{}{},
		},
		{
			name:      "managed attribute changed outside of Terraform",
			current:   map[string]interface{}{"managed": "changed", "unmanaged": "x"},
			oldConfig: map[string]interface{}{"managed": "a"},
			newConfig: map[string]interface{}{"managed": "a"},
			expected:  map[string]interface{}{"managed": "a", "unmanaged": "x"},
		},
		{
			name:      "managed attribute removed outside of Terraform",
			current:   map[string]interface{}{"unmanaged": "x"},
			oldConfig: map[string]interface{}{"managed": "a"},
			newConfig: map[string]interface{}{"managed": "a"},
			expected:  map[string]interface{}{"managed": "a", "unmanaged": "x"},
		},
		{
			// client_session_idle_timeout and client_session_max_lifespan decide these, also when they are zero
			name:     "attribute of an argument",
			current:  map[string]interface{}{"clientSessionIdleTimeout": "420", "clientSessionMaxLifespan": "600", "unmanaged": "x"},
			expected: map[string]interface{}{"unmanaged": "x"},
		},
		{
			name:      "attribute of an argument that is configured as an attribute",
			current:   map[string]interface{}{"clientSessionIdleTimeout": "420", "clientSessionMaxLifespan": "600", "unmanaged": "x"},
			oldConfig: map[string]interface{}{"clientSessionIdleTimeout": "420"},
			newConfig: map[string]interface{}{"clientSessionIdleTimeout": "420"},
			expected:  map[string]interface{}{"clientSessionIdleTimeout": "420", "unmanaged": "x"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newRealmUpdateTestServer(t, tc.current)

			config := func(sslRequired string, attributes map[string]interface{}) map[string]interface{} {
				config := map[string]interface{}{
					"realm":        realmUpdateTestRealm,
					"internal_id":  realmUpdateTestInternalId,
					"ssl_required": sslRequired,
				}
				if attributes != nil {
					config["attributes"] = attributes
				}

				return config
			}
			data := realmUpdateTestData(t, resourceKeycloakRealm(), config("external", tc.oldConfig), config("all", tc.newConfig))

			if diags := resourceKeycloakRealmUpdate(context.Background(), data, server.client); diags.HasError() {
				t.Fatalf("unexpected error: %v", diags)
			}

			body := server.write(t)
			assertRealmUpdateTestField(t, body, "sslRequired", "all")
			assertRealmUpdateTestAttributes(t, body, tc.expected)

			// the state only has the attributes that are configured
			configured := tc.newConfig
			if configured == nil {
				configured = map[string]interface{}{}
			}
			if attributes := data.Get("attributes").(map[string]interface{}); !reflect.DeepEqual(attributes, configured) {
				t.Fatalf("expected the state to have the attributes %v, got %v", configured, attributes)
			}
		})
	}
}

// An update that fails leaves the attributes of the last successful update in the state. With the
// planned attributes in the state, an attribute that this update was to remove would look like one
// that is set outside of Terraform, and the next update would keep it.
func TestKeycloakRealmUpdateFailedKeepsAttributesInState(t *testing.T) {
	server := newRealmUpdateTestServer(t, map[string]interface{}{"managed": "a"})

	data := realmUpdateTestData(t, resourceKeycloakRealm(),
		map[string]interface{}{"realm": realmUpdateTestRealm, "internal_id": realmUpdateTestInternalId, "ssl_required": "external", "attributes": map[string]interface{}{"managed": "a"}},
		// not a value that Keycloak knows, so the update is rejected before it is sent
		map[string]interface{}{"realm": realmUpdateTestRealm, "internal_id": realmUpdateTestInternalId, "ssl_required": "invalid"},
	)

	if diags := resourceKeycloakRealmUpdate(context.Background(), data, server.client); !diags.HasError() {
		t.Fatal("expected an error")
	}

	server.mu.Lock()
	for _, request := range server.requests {
		if request.method == http.MethodPut {
			t.Error("the realm was updated")
		}
	}
	server.mu.Unlock()

	state := data.State()
	if value := state.Attributes["attributes.managed"]; value != "a" {
		t.Fatalf("expected the state to keep the attribute managed with the value a, got %q", value)
	}
	if value := state.Attributes["ssl_required"]; value != "external" {
		t.Fatalf("expected the state to keep ssl_required external, got %q", value)
	}
}

// State from before internal_id existed has no id to lock on. The realm update looks it up, so that it
// still shares the lock with the other resources that write the realm.
func TestKeycloakRealmUpdateWithoutInternalIdInState(t *testing.T) {
	server := newRealmUpdateTestServer(t, map[string]interface{}{"unmanaged": "x"})

	data := realmUpdateTestData(t, resourceKeycloakRealm(),
		map[string]interface{}{"realm": realmUpdateTestRealm, "ssl_required": "external"},
		map[string]interface{}{"realm": realmUpdateTestRealm, "ssl_required": "all"},
	)

	if diags := resourceKeycloakRealmUpdate(context.Background(), data, server.client); diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}

	assertRealmUpdateTestAttributes(t, server.write(t), map[string]interface{}{"unmanaged": "x"})
}

// The resource as the provider registers it, with realm_internal_id.
func authenticationBindingsTestResource() *schema.Resource {
	bindings := resourceKeycloakAuthenticationBindings()
	withRealmInternalId(bindings, resourceRealmIDFormats["keycloak_authentication_bindings"])

	return bindings
}

// keycloak_authentication_bindings writes the whole realm as well. It takes the same lock as keycloak_realm
// before it reads the realm, and sends back the attributes it read.
func TestKeycloakAuthenticationBindingsKeepRealmAttributes(t *testing.T) {
	attributes := map[string]interface{}{"unmanaged": "x", "cibaExpiresIn": "300", "parRequestUriLifespan": "120"}

	t.Run("create", func(t *testing.T) {
		server := newRealmUpdateTestServer(t, attributes)
		bindings := authenticationBindingsTestResource()

		data := schema.TestResourceDataRaw(t, bindings.Schema, map[string]interface{}{
			"realm_id":     realmUpdateTestRealm,
			"browser_flow": "custom",
		})

		if diags := bindings.CreateContext(context.Background(), data, server.client); diags.HasError() {
			t.Fatalf("unexpected error: %v", diags)
		}

		body := server.write(t)
		assertRealmUpdateTestField(t, body, "browserFlow", "custom")
		assertRealmUpdateTestAttributes(t, body, attributes)

		if realmInternalId := data.Get("realm_internal_id").(string); realmInternalId != realmUpdateTestInternalId {
			t.Fatalf("expected realm_internal_id %q, got %q", realmUpdateTestInternalId, realmInternalId)
		}
	})

	for _, tc := range []struct {
		name string
		// whether the state knows the internal id of the realm
		realmInternalId string
	}{
		{"update", realmUpdateTestInternalId},
		{"update without realm_internal_id in state", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newRealmUpdateTestServer(t, attributes)
			server.set("browserFlow", "custom")
			bindings := authenticationBindingsTestResource()

			data := realmUpdateTestData(t, bindings, authenticationBindingsTestConfig("custom", tc.realmInternalId), authenticationBindingsTestConfig("other", tc.realmInternalId))

			if diags := bindings.UpdateContext(context.Background(), data, server.client); diags.HasError() {
				t.Fatalf("unexpected error: %v", diags)
			}

			body := server.write(t)
			assertRealmUpdateTestField(t, body, "browserFlow", "other")
			assertRealmUpdateTestAttributes(t, body, attributes)
		})
	}

	t.Run("delete", func(t *testing.T) {
		server := newRealmUpdateTestServer(t, attributes)
		server.set("browserFlow", "custom")
		bindings := authenticationBindingsTestResource()

		config := authenticationBindingsTestConfig("custom", realmUpdateTestInternalId)
		data := realmUpdateTestData(t, bindings, config, config)

		if diags := bindings.DeleteContext(context.Background(), data, server.client); diags.HasError() {
			t.Fatalf("unexpected error: %v", diags)
		}

		body := server.write(t)
		assertRealmUpdateTestField(t, body, "browserFlow", "browser")
		assertRealmUpdateTestAttributes(t, body, attributes)
	})
}

func authenticationBindingsTestConfig(browserFlow, realmInternalId string) map[string]interface{} {
	config := map[string]interface{}{
		"realm_id":     realmUpdateTestRealm,
		"browser_flow": browserFlow,
	}
	if realmInternalId != "" {
		config["realm_internal_id"] = realmInternalId
	}

	return config
}

// Keycloak 26.0 shows a token that is older than a realm only the name of that realm. An update that
// is based on such an answer would be rejected, sent again with a new token, and then reset the
// attributes and everything else that the answer left out. The realm is therefore read again with a
// new token before it is written.
func TestKeycloakRealmUpdateWithTokenOlderThanRealm(t *testing.T) {
	attributes := map[string]interface{}{"unmanaged": "x", "cibaExpiresIn": "300"}

	assertFullRealm := func(t *testing.T, server *realmUpdateTestServer, body map[string]json.RawMessage) {
		t.Helper()

		assertRealmUpdateTestAttributes(t, body, attributes)
		if string(body["enabled"]) != "true" {
			t.Fatalf("expected the update to keep the realm enabled, got %s", body["enabled"])
		}

		server.mu.Lock()
		defer server.mu.Unlock()
		if server.tokens != 2 {
			t.Fatalf("expected one new access token, got %d", server.tokens-1)
		}
	}

	t.Run("realm", func(t *testing.T) {
		server := newRealmUpdateTestServerWithStaleToken(t, attributes)

		// a realm that was imported with the old token has no internal id in state
		data := realmUpdateTestData(t, resourceKeycloakRealm(),
			map[string]interface{}{"realm": realmUpdateTestRealm, "ssl_required": "external"},
			map[string]interface{}{"realm": realmUpdateTestRealm, "ssl_required": "all"},
		)

		if diags := resourceKeycloakRealmUpdate(context.Background(), data, server.client); diags.HasError() {
			t.Fatalf("unexpected error: %v", diags)
		}

		body := server.write(t)
		assertRealmUpdateTestField(t, body, "sslRequired", "all")
		assertFullRealm(t, server, body)
	})

	t.Run("authentication bindings", func(t *testing.T) {
		server := newRealmUpdateTestServerWithStaleToken(t, attributes)
		bindings := authenticationBindingsTestResource()

		data := schema.TestResourceDataRaw(t, bindings.Schema, authenticationBindingsTestConfig("custom", ""))

		if diags := bindings.CreateContext(context.Background(), data, server.client); diags.HasError() {
			t.Fatalf("unexpected error: %v", diags)
		}

		body := server.write(t)
		assertRealmUpdateTestField(t, body, "browserFlow", "custom")
		assertFullRealm(t, server, body)
	})
}

// Everything that writes a realm must end up with the same lock, whether it knows the realm's
// internal id or only its name.
func TestLockRealmUpdate(t *testing.T) {
	idKey := realmUpdateMutexKey(realmUpdateTestInternalId)
	nameKey := realmUpdateMutexKey(realmUpdateTestRealm)

	for _, tc := range []struct {
		name            string
		realmInternalId string
		// what Keycloak answers when the realm is looked up by name
		hideId     bool
		readStatus int
		// the lock that is expected to be held; empty when an error is expected
		expectedKey string
	}{
		{name: "known internal id", realmInternalId: realmUpdateTestInternalId, readStatus: http.StatusForbidden, expectedKey: idKey},
		{name: "internal id looked up by name", expectedKey: idKey},
		{name: "internal id hidden from the account", hideId: true, expectedKey: nameKey},
		{name: "realm cannot be read", readStatus: http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newRealmUpdateTestServer(t, map[string]interface{}{})
			server.mu.Lock()
			server.readStatus = tc.readStatus
			if tc.hideId {
				delete(server.realm, "id")
			}
			server.mu.Unlock()

			mutex := server.client.Mutex
			free := func(key string) bool {
				if !mutex.TryLock(key) {
					return false
				}
				mutex.Unlock(key)

				return true
			}

			unlock, err := lockRealmUpdate(context.Background(), server.client, tc.realmInternalId, realmUpdateTestRealm)
			if tc.expectedKey == "" {
				if err == nil {
					unlock()
					t.Fatal("expected an error")
				}
				if !free(idKey) || !free(nameKey) {
					t.Fatal("a lock is held after an error")
				}

				return
			}
			if err != nil {
				t.Fatal(err)
			}

			if free(tc.expectedKey) {
				t.Fatalf("expected the lock %q to be held", tc.expectedKey)
			}

			unlock()

			if !free(idKey) || !free(nameKey) {
				t.Fatal("a lock is still held after unlocking")
			}
		})
	}
}
