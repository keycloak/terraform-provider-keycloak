package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccKeycloakDockerClient_basic(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakDockerClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakDockerClient_basic(clientId, "first"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakDockerClientHasProtocol("keycloak_docker_client.docker_client"),
					resource.TestCheckResourceAttr("keycloak_docker_client.docker_client", "description", "first"),
				),
			},
			{
				Config: testKeycloakDockerClient_basic(clientId, "second"),
				Check:  resource.TestCheckResourceAttr("keycloak_docker_client.docker_client", "description", "second"),
			},
			{
				ResourceName:        "keycloak_docker_client.docker_client",
				ImportState:         true,
				ImportStateVerify:   true,
				ImportStateIdPrefix: testAccRealm.Realm + "/",
			},
		},
	})
}

func testAccCheckKeycloakDockerClientHasProtocol(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		client, err := keycloakClient.GetDockerClient(testCtx, rs.Primary.Attributes["realm_id"], rs.Primary.ID)
		if err != nil {
			return err
		}

		if client.Protocol != "docker-v2" {
			return fmt.Errorf("expected protocol docker-v2, got %s", client.Protocol)
		}

		return nil
	}
}

func testAccCheckKeycloakDockerClientDestroy() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "keycloak_docker_client" {
				continue
			}

			client, _ := keycloakClient.GetDockerClient(testCtx, rs.Primary.Attributes["realm_id"], rs.Primary.ID)
			if client != nil {
				return fmt.Errorf("docker client %s still exists", rs.Primary.ID)
			}
		}

		return nil
	}
}

func testKeycloakDockerClient_basic(clientId, description string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_docker_client" "docker_client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	description = "%s"
}
`, testAccRealm.Realm, clientId, description)
}

func TestAccKeycloakDockerClient_rejectsOtherProtocol(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "openid_client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "PUBLIC"
}
`, testAccRealm.Realm, clientId),
				Check: func(s *terraform.State) error {
					rs := s.RootModule().Resources["keycloak_openid_client.openid_client"]
					if _, err := keycloakClient.GetDockerClient(testCtx, rs.Primary.Attributes["realm_id"], rs.Primary.ID); err == nil {
						return fmt.Errorf("expected an error for an openid client, got none")
					}

					return nil
				},
			},
		},
	})
}
