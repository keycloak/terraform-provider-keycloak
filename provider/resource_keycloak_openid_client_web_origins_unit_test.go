package provider

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

func openidClientDataWithWebOrigins(t *testing.T, flags map[string]interface{}) *schema.ResourceData {
	t.Helper()
	raw := map[string]interface{}{
		"realm_id":    "realm",
		"client_id":   "client",
		"access_type": "CONFIDENTIAL",
		"web_origins": []interface{}{"https://app.example"},
	}
	for name, value := range flags {
		raw[name] = value
	}
	return schema.TestResourceDataRaw(t, resourceKeycloakOpenidClient().Schema, raw)
}

func TestGetOpenidClientFromData_webOriginsAllowedWithJwtAuthorizationGrantOnly(t *testing.T) {
	t.Parallel()

	data := openidClientDataWithWebOrigins(t, map[string]interface{}{
		"oauth2_jwt_authorization_grant_enabled": true,
		"oauth2_jwt_authorization_grant_idp":     "bank-jwt",
	})

	client, err := getOpenidClientFromData(context.Background(), keycloakClient, data)
	if err != nil {
		t.Fatalf("expected web_origins to be accepted with only the JWT authorization grant enabled, got: %v", err)
	}
	if len(client.WebOrigins) != 1 || client.WebOrigins[0] != "https://app.example" {
		t.Fatalf("expected web origins [https://app.example], got %v", client.WebOrigins)
	}
}

func TestGetOpenidClientFromData_webOriginsRejectedWithoutAnyBrowserFacingFlow(t *testing.T) {
	t.Parallel()

	data := openidClientDataWithWebOrigins(t, map[string]interface{}{})

	if _, err := getOpenidClientFromData(context.Background(), keycloakClient, data); err == nil {
		t.Fatal("expected web_origins to be rejected when no flow that uses them is enabled")
	}
}

func TestAccKeycloakOpenidClient_webOriginsWithJwtAuthorizationGrantOnly(t *testing.T) {
	if ok, _ := keycloakClient.VersionIsGreaterThanOrEqualTo(testCtx, keycloak.Version_26_6); !ok {
		t.Skip()
	}
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_webOriginsWithJwtAuthorizationGrantOnly(clientId, "https://app.example"),
				Check:  testAccCheckKeycloakOpenidClientWebOrigins("keycloak_openid_client.client", "https://app.example"),
			},
			{
				Config: testKeycloakOpenidClient_webOriginsWithJwtAuthorizationGrantOnly(clientId, "https://other.example"),
				Check:  testAccCheckKeycloakOpenidClientWebOrigins("keycloak_openid_client.client", "https://other.example"),
			},
		},
	})
}

func testAccCheckKeycloakOpenidClientWebOrigins(resourceName string, origin string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}
		if len(client.WebOrigins) != 1 || client.WebOrigins[0] != origin {
			return fmt.Errorf("expected web origins [%s], got %v", origin, client.WebOrigins)
		}
		return nil
	}
}

func testKeycloakOpenidClient_webOriginsWithJwtAuthorizationGrantOnly(clientId string, origin string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id                              = "%s"
	realm_id                               = data.keycloak_realm.realm.id
	access_type                            = "CONFIDENTIAL"
	standard_flow_enabled                  = false
	direct_access_grants_enabled           = false
	oauth2_jwt_authorization_grant_enabled = true
	oauth2_jwt_authorization_grant_idp     = "example-idp"
	web_origins                            = ["%s"]
}
	`, testAccRealm.Realm, clientId, origin)
}
