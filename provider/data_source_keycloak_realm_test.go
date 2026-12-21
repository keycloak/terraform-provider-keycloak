package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccKeycloakDataSourceRealm_basic(t *testing.T) {
	realm := acctest.RandomWithPrefix("tf-acc")

	resourceName := "keycloak_realm.my_realm"
	dataSourceName := "data.keycloak_realm.realm"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRealmDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testDataSourceKeycloakRealm_basic(realm),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "realm", resourceName, "realm"),
					resource.TestCheckResourceAttrPair(dataSourceName, "enabled", resourceName, "enabled"),
					resource.TestCheckResourceAttrPair(dataSourceName, "display_name", resourceName, "display_name"),
					resource.TestCheckResourceAttrPair(dataSourceName, "display_name_html", resourceName, "display_name_html"),
				),
			},
		},
	})
}

func testDataSourceKeycloakRealm_basic(realm string) string {
	return fmt.Sprintf(`
resource "keycloak_realm" "my_realm" {
	realm             = "%s"
	enabled           = true
	display_name      = "foo"
	display_name_html = "<b>foo</b>"
}

data "keycloak_realm" "realm" {
	realm = keycloak_realm.my_realm.id
}`, realm)
}

func TestAccKeycloakDataSourceRealm_smtpServerAllowUtf8(t *testing.T) {
	realm := acctest.RandomWithPrefix("tf-acc")

	resourceName := "keycloak_realm.my_realm"
	dataSourceName := "data.keycloak_realm.realm"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRealmDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testDataSourceKeycloakRealm_smtpServerAllowUtf8(realm),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "smtp_server.0.allow_utf8", resourceName, "smtp_server.0.allow_utf8"),
					resource.TestCheckResourceAttr(dataSourceName, "smtp_server.0.allow_utf8", "true"),
				),
			},
		},
	})
}

func testDataSourceKeycloakRealm_smtpServerAllowUtf8(realm string) string {
	return fmt.Sprintf(`
resource "keycloak_realm" "my_realm" {
	realm   = "%s"
	enabled = true
	smtp_server {
		host       = "myhost.com"
		port       = "25"
		from       = "tom@myhost.com"
		reply_to   = "tom@myhost.com"
		allow_utf8 = true
	}
}

data "keycloak_realm" "realm" {
	realm = keycloak_realm.my_realm.id
}`, realm)
}
