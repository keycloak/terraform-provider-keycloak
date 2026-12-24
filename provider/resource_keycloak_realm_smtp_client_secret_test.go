package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

// Exercise the Terraform protocol with an ephemeral variable and a local API,
// including checking the actual client secret sent to Keycloak (which its GET masks).
func TestKeycloakRealmSMTPClientSecretWriteOnly(t *testing.T) {
	var mu sync.Mutex
	var current keycloak.Realm
	var writes int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/admin/serverinfo" {
			fmt.Fprint(w, `{"systemInfo":{"version":"26.8.0"}}`)
			return
		}
		switch r.Method {
		case http.MethodPost, http.MethodPut:
			var next keycloak.Realm
			if err := json.NewDecoder(r.Body).Decode(&next); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if next.SmtpServer.AuthTokenClientSecret == "**********" {
				// Keycloak 26.8 removes masked credentials when the destination changes.
				// Compare here instead of calling realmSMTPDestinationUnchanged, so that the emulator checks it.
				old, new := current.SmtpServer, next.SmtpServer
				if old.Port == "" {
					old.Port = "25"
				}
				if new.Port == "" {
					new.Port = "25"
				}
				next.SmtpServer.AuthTokenClientSecret = ""
				if old.Host == new.Host && old.Port == new.Port && old.Ssl == new.Ssl &&
					old.StartTls == new.StartTls && old.From == new.From && old.User == new.User &&
					old.AuthTokenUrl == new.AuthTokenUrl && old.AuthTokenClientId == new.AuthTokenClientId && old.AuthTokenScope == new.AuthTokenScope {
					next.SmtpServer.AuthTokenClientSecret = current.SmtpServer.AuthTokenClientSecret
				}
			}
			current = next
			writes++
			w.WriteHeader(http.StatusNoContent)
		case http.MethodGet:
			response := current
			if response.SmtpServer.AuthTokenClientSecret != "" {
				response.SmtpServer.AuthTokenClientSecret = "**********"
			}
			if err := json.NewEncoder(w).Encode(response); err != nil {
				t.Error(err)
			}
		case http.MethodDelete:
			current = keycloak.Realm{}
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()

	client, err := keycloak.NewKeycloakClient(context.Background(), server.URL, "", "", "", "", "master", "", "", "test-token", "", "", "", "", false, 10, "", false, "", "", "", false, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	provider := &schema.Provider{
		ResourcesMap: map[string]*schema.Resource{"keycloak_realm": resourceKeycloakRealm()},
		ConfigureContextFunc: func(context.Context, *schema.ResourceData) (interface{}, diag.Diagnostics) {
			return client, nil
		},
	}
	factories := map[string]func() (tfprotov5.ProviderServer, error){
		"keycloak": func() (tfprotov5.ProviderServer, error) { return provider.GRPCProvider(), nil },
	}
	check := func(clientSecret, version string) resource.TestCheckFunc {
		return func(state *terraform.State) error {
			mu.Lock()
			defer mu.Unlock()
			if current.SmtpServer.AuthTokenClientSecret != clientSecret {
				return fmt.Errorf("unexpected SMTP client secret in API")
			}
			attrs := state.RootModule().Resources["keycloak_realm.realm"].Primary.Attributes
			if attrs["smtp_server.0.token_auth.0.client_secret_wo"] != "" {
				return fmt.Errorf("write-only client secret persisted in state")
			}
			if version != "" && attrs["smtp_server.0.token_auth.0.client_secret"] != "" {
				return fmt.Errorf("write-only client secret leaked into legacy client secret state")
			}
			if attrs["smtp_server.0.token_auth.0.client_secret_wo_version"] != version {
				return fmt.Errorf("unexpected SMTP client secret version in state")
			}
			return nil
		}
	}
	config := testKeycloakRealmSMTPClientSecretWriteOnlyConfig

	steps := []resource.TestStep{
		{
			Config: config("first-secret", "v1", "first"),
			Check:  check("first-secret", "v1"),
		},
		{
			// changing only the write-only value does not cause a diff
			Config:             config("second-secret", "v1", "first"),
			PlanOnly:           true,
			ExpectNonEmptyPlan: false,
		},
		{
			// other updates keep the stored secret
			Config: config("second-secret", "v1", "updated"),
			Check:  check("first-secret", "v1"),
		},
		{
			// a new version sends the new secret
			Config: config("second-secret", "v2", "updated"),
			Check:  check("second-secret", "v2"),
		},
		{
			Config: strings.ReplaceAll(config("second-secret", "v2", "updated"), `from = "admin@example.com"`, "from = \"admin@example.com\"\nfrom_display_name = \"Updated sender\""),
			Check:  check("second-secret", "v2"),
		},
	}
	// Each destination change must fail without a version bump, then succeed
	// with the real client secret when a new version is provided.
	for i, change := range []struct{ old, new string }{
		{`host = "smtp.example.com"`, `host = "other.example.com"`},
		{`host = "smtp.example.com"`, "host = \"smtp.example.com\"\nport = \"587\""},
		{`host = "smtp.example.com"`, "host = \"smtp.example.com\"\nssl = true"},
		{`host = "smtp.example.com"`, "host = \"smtp.example.com\"\nstarttls = true"},
		{`from = "admin@example.com"`, `from = "other@example.com"`},
		{`username = "user"`, `username = "other-user"`},
		{`url = "https://idp.example.com/token"`, `url = "https://other.example.com/token"`},
		{`client_id = "smtp-client"`, `client_id = "other-client"`},
		{`scope = "smtp"`, `scope = "other"`},
	} {
		version := fmt.Sprintf("destination-%d", i)
		previousVersion := "v2"
		if i > 0 {
			previousVersion = fmt.Sprintf("reset-%d", i-1)
		}
		changed := func(v string) string {
			return strings.ReplaceAll(config("second-secret", v, "updated"), change.old, change.new)
		}
		steps = append(steps,
			resource.TestStep{Config: changed(previousVersion), PlanOnly: true, ExpectError: regexp.MustCompile("SMTP destination settings changed")},
			resource.TestStep{Config: changed(version), Check: check("second-secret", version)},
			resource.TestStep{Config: config("second-secret", fmt.Sprintf("reset-%d", i), "updated"), Check: check("second-secret", fmt.Sprintf("reset-%d", i))},
		)
	}
	steps = append(steps, []resource.TestStep{
		{
			Config: `resource "keycloak_realm" "realm" {
					realm = "smtp-test"
					smtp_server {
						host = "smtp.example.com"
						from = "admin@example.com"
						token_auth {
							username      = "user"
							url           = "https://idp.example.com/token"
							client_id     = "smtp-client"
							client_secret = "legacy-secret"
							scope         = "smtp"
						}
					}
				}`,
			Check: check("legacy-secret", ""),
		},
		{
			// migrate from client_secret to client_secret_wo
			Config: config("migrated-secret", "v1", "updated"),
			Check:  check("migrated-secret", "v1"),
		},
		{
			ResourceName:      "keycloak_realm.realm",
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateVerifyIgnore: []string{
				"smtp_server.0.token_auth.0.client_secret", "smtp_server.0.token_auth.0.client_secret_wo_version",
			},
		},
		{
			Config:             config("migrated-secret", "v1", "updated"),
			PlanOnly:           true,
			ExpectNonEmptyPlan: false,
		},
		{
			// a secret that is unknown when planning and empty when applying is rejected by validation at apply time
			Config: `resource "terraform_data" "secret" {
					input = ""
				}
				resource "keycloak_realm" "realm" {
					realm = "smtp-test"
					display_name = "updated"
					smtp_server {
						host = "smtp.example.com"
						from = "admin@example.com"
						token_auth {
							username                 = "user"
							url                      = "https://idp.example.com/token"
							client_id                = "smtp-client"
							client_secret_wo         = terraform_data.secret.output
							client_secret_wo_version = "empty"
							scope                    = "smtp"
						}
					}
				}`,
			ExpectError: regexp.MustCompile(`client_secret_wo" to not be an empty string`),
		},
	}...)
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: factories,
		Steps:                    steps,
	})

	// Bypass planning and simulate destination drift before Apply. The provider
	// must refuse to write even when the Terraform diff only changes display_name.
	base := keycloak.Realm{Realm: "smtp-test", SmtpServer: keycloak.SmtpServer{
		Host: "smtp.example.com", From: "admin@example.com", User: "user", Auth: true, AuthType: "token",
		AuthTokenUrl: "https://idp.example.com/token", AuthTokenClientId: "smtp-client", AuthTokenScope: "smtp", AuthTokenClientSecret: "secret",
	}}
	if err := client.NewRealm(context.Background(), &base); err != nil {
		t.Fatal(err)
	}
	data := schema.TestResourceDataRaw(t, resourceKeycloakRealm().Schema, map[string]interface{}{
		"realm": "smtp-test", "display_name": "original",
		"smtp_server": []interface{}{map[string]interface{}{
			"host": "other.example.com", "from": "admin@example.com",
			"token_auth": []interface{}{map[string]interface{}{
				"username": "user", "url": "https://idp.example.com/token", "client_id": "smtp-client", "scope": "smtp",
				"client_secret_wo_version": "v1",
			}},
		}},
	})
	data.SetId("smtp-test")
	data = resourceKeycloakRealm().Data(data.State())
	if err := data.Set("display_name", "updated"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	before := writes
	mu.Unlock()
	diags := resourceKeycloakRealmUpdate(context.Background(), data, client)
	if !diags.HasError() || !strings.Contains(diags[0].Summary, "SMTP destination settings changed") {
		t.Fatalf("expected SMTP destination error, got %v", diags)
	}
	mu.Lock()
	unchanged := writes == before && current.SmtpServer.AuthTokenClientSecret == "secret"
	mu.Unlock()
	if !unchanged {
		t.Error("unsafe apply modified SMTP settings or client secret")
	}

	// An imported realm holds the masked client secret in state. Switching it to
	// client_secret_wo must plan the removal of that mask, as the apply removes it.
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: `resource "keycloak_realm" "realm" {
					realm = "smtp-test"
					smtp_server {
						host = "smtp.example.com"
						from = "admin@example.com"
						token_auth {
							username      = "user"
							url           = "https://idp.example.com/token"
							client_id     = "smtp-client"
							client_secret = "secret"
							scope         = "smtp"
						}
					}
				}`,
				ResourceName:       "keycloak_realm.realm",
				ImportState:        true,
				ImportStateId:      "smtp-test",
				ImportStatePersist: true,
			},
			{
				Config: config("imported-secret", "v1", "imported"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue("keycloak_realm.realm",
							tfjsonpath.New("smtp_server").AtSliceIndex(0).AtMapKey("token_auth").AtSliceIndex(0).AtMapKey("client_secret"),
							knownvalue.Null()),
					},
				},
				Check: check("imported-secret", "v1"),
			},
		},
	})
}

func testKeycloakRealmSMTPClientSecretWriteOnlyConfig(clientSecret, version, displayName string) string {
	return fmt.Sprintf(`
variable "smtp_client_secret" {
	default = %q
	type = string
	sensitive = true
	ephemeral = true
}
resource "keycloak_realm" "realm" {
	realm = "smtp-test"
	display_name = %q
	smtp_server {
		host = "smtp.example.com"
		from = "admin@example.com"
		token_auth {
			username = "user"
			url = "https://idp.example.com/token"
			client_id = "smtp-client"
			client_secret_wo = var.smtp_client_secret
			client_secret_wo_version = %q
			scope = "smtp"
		}
	}
}`, clientSecret, displayName, version)
}

func TestKeycloakRealmSMTPClientSecretValidation(t *testing.T) {
	for _, tc := range []struct {
		name      string
		tokenAuth map[string]interface{}
		wantError bool
	}{
		{"legacy", map[string]interface{}{"client_secret": "secret"}, false},
		{"write-only", map[string]interface{}{"client_secret_wo": "secret", "client_secret_wo_version": "v1"}, false},
		{"missing-client-secret", map[string]interface{}{}, true},
		{"missing-version", map[string]interface{}{"client_secret_wo": "secret"}, true},
		{"missing-write-only-client-secret", map[string]interface{}{"client_secret_wo_version": "v1"}, true},
		{"conflicting-client-secrets", map[string]interface{}{"client_secret": "legacy", "client_secret_wo": "secret", "client_secret_wo_version": "v1"}, true},
		{"legacy-with-version", map[string]interface{}{"client_secret": "secret", "client_secret_wo_version": "v1"}, true},
		{"empty-version", map[string]interface{}{"client_secret_wo": "secret", "client_secret_wo_version": ""}, true},
		{"empty-write-only-client-secret", map[string]interface{}{"client_secret_wo": "", "client_secret_wo_version": "v1"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.tokenAuth["username"] = "user"
			tc.tokenAuth["url"] = "https://idp.example.com/token"
			tc.tokenAuth["client_id"] = "smtp-client"
			tc.tokenAuth["scope"] = "smtp"
			config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{
				"realm": "smtp-test",
				"smtp_server": []interface{}{map[string]interface{}{
					"host": "smtp.example.com", "from": "admin@example.com", "token_auth": []interface{}{tc.tokenAuth},
				}},
			})
			if diags := resourceKeycloakRealm().Validate(config); diags.HasError() != tc.wantError {
				t.Fatalf("unexpected validation result: %v", diags)
			}
		})
	}
}
