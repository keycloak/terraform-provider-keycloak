package keycloak

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/go-version"
)

func authorizationLookupClient(t *testing.T, handler http.HandlerFunc) *KeycloakClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &KeycloakClient{
		baseUrl:             server.URL,
		httpClient:          server.Client(),
		initialLogin:        true,
		accessTokenProvided: true,
		version:             version.Must(version.NewVersion("26.8.1")),
		clientCredentials:   &ClientCredentials{AccessToken: "test", TokenType: "Bearer"},
	}
}

func TestGetClientAuthorizationPolicyByNameUsesExactSearch(t *testing.T) {
	client := authorizationLookupClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/admin/realms/realm/clients/client/authz/resource-server/policy/search"; got != want {
			t.Errorf("path = %q, want %q", got, want)
		}
		if got := r.URL.Query().Get("name"); got != "topic-a/r" {
			t.Errorf("name = %q, want %q", got, "topic-a/r")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"exact-id","name":"topic-a/r","type":"group"}`))
	})

	policy, err := client.GetClientAuthorizationPolicyByName(context.Background(), "realm", "client", "topic-a/r")
	if err != nil {
		t.Fatal(err)
	}
	if policy.Id != "exact-id" || policy.Name != "topic-a/r" || policy.Type != "group" {
		t.Fatalf("unexpected policy: %+v", policy)
	}
}

func TestGetClientAuthorizationPolicyByNameHandlesNoResult(t *testing.T) {
	client := authorizationLookupClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	if policy, err := client.GetClientAuthorizationPolicyByName(context.Background(), "realm", "client", "missing"); err == nil || policy != nil {
		t.Fatalf("got policy %v and error %v, want not found", policy, err)
	}
}

func TestGetClientAuthorizationPolicyByNameRejectsMismatchedName(t *testing.T) {
	for _, tc := range []struct {
		name, requested, returned string
	}{
		{name: "substring", requested: "topic-a/r", returned: "topic-a/rw"},
		{name: "legacy default", requested: "default", returned: "Default Permission"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := authorizationLookupClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"wrong-id","name":"` + tc.returned + `","type":"group"}`))
			})

			if policy, err := client.GetClientAuthorizationPolicyByName(context.Background(), "realm", "client", tc.requested); err == nil || policy != nil {
				t.Fatalf("got policy %v and error %v, want mismatched name rejected", policy, err)
			}
		})
	}
}

func TestGetAuthorizationResourceByNameUsesExactSearch(t *testing.T) {
	client := authorizationLookupClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/admin/realms/realm/clients/client/authz/resource-server/resource"; got != want {
			t.Errorf("path = %q, want %q", got, want)
		}
		if got := r.URL.Query().Get("name"); got != "topic-a/r" {
			t.Errorf("name = %q, want %q", got, "topic-a/r")
		}
		if got := r.URL.Query().Get("exactName"); got != "true" {
			t.Errorf("exactName = %q, want true", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"_id":"substring-id","name":"topic-a/rw"},{"_id":"exact-id","name":"topic-a/r"}]`))
	})

	resource, err := client.GetOpenidClientAuthorizationResourceByName(context.Background(), "realm", "client", "topic-a/r")
	if err != nil {
		t.Fatal(err)
	}
	if resource == nil || resource.Id != "exact-id" || resource.Name != "topic-a/r" {
		t.Fatalf("unexpected resource: %+v", resource)
	}
}

func TestGetAuthorizationResourceByNameRejectsSubstringOnlyResult(t *testing.T) {
	client := authorizationLookupClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"_id":"wrong-id","name":"topic-a/rw"}]`))
	})

	resource, err := client.GetOpenidClientAuthorizationResourceByName(context.Background(), "realm", "client", "topic-a/r")
	if err != nil {
		t.Fatal(err)
	}
	if resource != nil {
		t.Fatalf("got resource %+v, want nil", resource)
	}
}

func TestNewOpenidClientDeletesLegacyDefaultResourceByExactName(t *testing.T) {
	var deleted bool
	client := authorizationLookupClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/admin/realms/realm/clients":
			w.Header().Set("Location", "/admin/realms/realm/clients/client-id")
			w.WriteHeader(http.StatusCreated)
		case r.Method == http.MethodGet && r.URL.Path == "/admin/realms/realm/clients/client-id/authz/resource-server/resource":
			if got := r.URL.Query().Get("name"); got != "Default Resource" {
				t.Errorf("name = %q, want %q", got, "Default Resource")
			}
			if got := r.URL.Query().Get("exactName"); got != "true" {
				t.Errorf("exactName = %q, want true", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"_id":"default-resource-id","name":"Default Resource"}]`))
		case r.Method == http.MethodDelete && r.URL.Path == "/admin/realms/realm/clients/client-id/authz/resource-server/resource/default-resource-id":
			deleted = true
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "unexpected request", http.StatusNotFound)
		}
	})

	openidClient := &OpenidClient{
		RealmId:  "realm",
		ClientId: "client",
		AuthorizationSettings: &OpenidClientAuthorizationSettings{
			KeepDefaults: false,
		},
	}
	if err := client.NewOpenidClient(context.Background(), openidClient); err != nil {
		t.Fatal(err)
	}
	if !deleted {
		t.Fatal("legacy default resource was not deleted")
	}
}
