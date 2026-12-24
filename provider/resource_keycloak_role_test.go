package provider

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

func TestAccKeycloakRole_basicRealm(t *testing.T) {
	t.Parallel()
	roleName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakRole_basicRealm(roleName),
				Check:  testAccCheckKeycloakRoleExists("keycloak_role.role"),
			},
			{
				ResourceName:        "keycloak_role.role",
				ImportState:         true,
				ImportStateVerify:   true,
				ImportStateIdPrefix: testAccRealm.Realm + "/",
			},
		},
	})
}

func TestAccKeycloakRole_basicRealmUrlRoleName(t *testing.T) {
	t.Parallel()
	roleName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakRole_basicRealm(roleName),
				Check:  testAccCheckKeycloakRoleExists("keycloak_role.role"),
			},
			{
				ResourceName:        "keycloak_role.role",
				ImportState:         true,
				ImportStateVerify:   true,
				ImportStateIdPrefix: testAccRealm.Realm + "/",
			},
		},
	})
}

func TestAccKeycloakRole_basicClient(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	roleName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakRole_basicClient(clientId, roleName),
				Check:  testAccCheckKeycloakRoleExists("keycloak_role.role"),
			},
			{
				ResourceName:        "keycloak_role.role",
				ImportState:         true,
				ImportStateVerify:   true,
				ImportStateIdPrefix: testAccRealm.Realm + "/",
			},
		},
	})
}

func TestAccKeycloakRole_basicSamlClient(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	roleName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakRole_basicSamlClient(clientId, roleName),
				Check:  testAccCheckKeycloakRoleExists("keycloak_role.role"),
			},
			{
				ResourceName:        "keycloak_role.role",
				ImportState:         true,
				ImportStateVerify:   true,
				ImportStateIdPrefix: testAccRealm.Realm + "/",
			},
		},
	})
}

func TestAccKeycloakRole_basicRealmUpdate(t *testing.T) {
	t.Parallel()
	roleName := acctest.RandomWithPrefix("tf-acc")
	descriptionOne := acctest.RandomWithPrefix("tf-acc")
	descriptionTwo := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakRole_basicRealmWithDescription(roleName, descriptionOne),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakRoleExists("keycloak_role.role"),
					resource.TestCheckResourceAttr("keycloak_role.role", "description", descriptionOne),
					testAccCheckKeycloakRoleHasComposites("keycloak_role.role", []string{}),
				),
			},
			{
				Config: testKeycloakRole_basicRealmWithDescription(roleName, descriptionTwo),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakRoleExists("keycloak_role.role"),
					resource.TestCheckResourceAttr("keycloak_role.role", "description", descriptionTwo),
					testAccCheckKeycloakRoleHasComposites("keycloak_role.role", []string{}),
				),
			},
			{
				Config: testKeycloakRole_basicRealm(roleName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakRoleExists("keycloak_role.role"),
					testAccCheckKeycloakRoleHasComposites("keycloak_role.role", []string{}),
				),
			},
		},
	})
}

func TestAccKeycloakRole_basicClientUpdate(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	roleName := acctest.RandomWithPrefix("tf-acc")
	descriptionOne := acctest.RandomWithPrefix("tf-acc")
	descriptionTwo := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakRole_basicClientWithDescription(clientId, roleName, descriptionOne),
				Check:  testAccCheckKeycloakRoleExists("keycloak_role.role"),
			},
			{
				Config: testKeycloakRole_basicClientWithDescription(clientId, roleName, descriptionTwo),
				Check:  testAccCheckKeycloakRoleExists("keycloak_role.role"),
			},
			{
				Config: testKeycloakRole_basicClient(clientId, roleName),
				Check:  testAccCheckKeycloakRoleExists("keycloak_role.role"),
			},
		},
	})
}

func TestAccKeycloakRole_createAfterManualDestroy(t *testing.T) {
	t.Parallel()
	var role = &keycloak.Role{}

	roleName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakRole_basicRealm(roleName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakRoleExists("keycloak_role.role"),
					testAccCheckKeycloakRoleFetch("keycloak_role.role", role),
				),
			},
			{
				PreConfig: func() {
					err := keycloakClient.DeleteRole(testCtx, role.RealmId, role.Id)
					if err != nil {
						t.Fatal(err)
					}
				},
				Config: testKeycloakRole_basicRealm(roleName),
				Check:  testAccCheckKeycloakRoleExists("keycloak_role.role"),
			},
		},
	})
}

func TestAccKeycloakRole_composites(t *testing.T) {
	t.Parallel()
	clientOne := acctest.RandomWithPrefix("tf-acc")
	clientTwo := acctest.RandomWithPrefix("tf-acc")
	roleOne := acctest.RandomWithPrefix("tf-acc")
	roleTwo := acctest.RandomWithPrefix("tf-acc")
	roleThree := acctest.RandomWithPrefix("tf-acc")
	roleFour := acctest.RandomWithPrefix("tf-acc")
	roleWithComposites := acctest.RandomWithPrefix("tf-acc")
	roleWithCompositesResourceName := "keycloak_role.role_with_composites"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			// initial setup - no composites attached
			{
				Config: testKeycloakRole_composites(clientOne, clientTwo, roleOne, roleTwo, roleThree, roleFour, roleWithComposites, []string{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakRoleExists("keycloak_role.role_1"),
					testAccCheckKeycloakRoleExists("keycloak_role.role_2"),
					testAccCheckKeycloakRoleExists("keycloak_role.role_3"),
					testAccCheckKeycloakRoleExists("keycloak_role.role_with_composites"),
					testAccCheckKeycloakRoleHasComposites(roleWithCompositesResourceName, []string{}),
				),
			},
			// add all composites
			{
				Config: testKeycloakRole_composites(clientOne, clientTwo, roleOne, roleTwo, roleThree, roleFour, roleWithComposites, []string{
					"${keycloak_role.role_1.id}",
					"${keycloak_role.role_2.id}",
					"${keycloak_role.role_3.id}",
					"${keycloak_role.role_4.id}",
				}),
				Check: testAccCheckKeycloakRoleHasComposites(roleWithCompositesResourceName, []string{
					roleOne,
					roleTwo,
					roleThree,
					roleFour,
				}),
			},
			// remove two composites
			{
				Config: testKeycloakRole_composites(clientOne, clientTwo, roleOne, roleTwo, roleThree, roleFour, roleWithComposites, []string{
					"${keycloak_role.role_1.id}",
					"${keycloak_role.role_2.id}",
				}),
				Check: testAccCheckKeycloakRoleHasComposites(roleWithCompositesResourceName, []string{
					roleOne,
					roleTwo,
				}),
			},
			// add them back and remove the others
			{
				Config: testKeycloakRole_composites(clientOne, clientTwo, roleOne, roleTwo, roleThree, roleFour, roleWithComposites, []string{
					"${keycloak_role.role_3.id}",
					"${keycloak_role.role_4.id}",
				}),
				Check: testAccCheckKeycloakRoleHasComposites(roleWithCompositesResourceName, []string{
					roleThree,
					roleFour,
				}),
			},
			// remove them all
			{
				Config: testKeycloakRole_composites(clientOne, clientTwo, roleOne, roleTwo, roleThree, roleFour, roleWithComposites, []string{}),
				Check:  testAccCheckKeycloakRoleHasComposites(roleWithCompositesResourceName, []string{}),
			},
		},
	})
}

func TestAccKeycloakRole_basicWithAttributes(t *testing.T) {
	t.Parallel()
	roleName := acctest.RandomWithPrefix("tf-acc")
	attributeName := acctest.RandomWithPrefix("tf-acc")
	attributeValue := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakRole_basicWithAttributes(roleName, attributeName, attributeValue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakRoleExists("keycloak_role.role"),
					testAccCheckKeycloakRoleHasAttribute("keycloak_role.role", attributeName, attributeValue),
				),
			},
			{
				ResourceName:        "keycloak_role.role",
				ImportState:         true,
				ImportStateVerify:   true,
				ImportStateIdPrefix: testAccRealm.Realm + "/",
			},
		},
	})
}

func TestAccKeycloakRole_attributeChangedToEmptyValue(t *testing.T) {
	t.Parallel()

	name := acctest.RandomWithPrefix("tf-acc")
	attributeName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakRole_basicWithAttributes(name, attributeName, "value"),
				Check:  testAccCheckKeycloakRoleHasAttribute("keycloak_role.role", attributeName, "value"),
			},
			{
				Config: testKeycloakRole_basicWithAttributes(name, attributeName, ""),
				Check:  testAccCheckKeycloakRoleHasAttribute("keycloak_role.role", attributeName, ""),
			},
		},
	})
}

// Only the empty value may show up in the plan, not the changed order of the other attribute.
func TestAccKeycloakRole_attributeChangedToEmptyValueWithOtherOrder(t *testing.T) {
	t.Parallel()

	name := acctest.RandomWithPrefix("tf-acc")
	resourceName := "keycloak_role.role"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakRole_twoAttributes(name, "value", "a##b"),
				Check:  resource.TestCheckResourceAttr(resourceName, "attributes.single", "value"),
			},
			{
				Config: testKeycloakRole_twoAttributes(name, "", "b##a"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("attributes"), knownvalue.MapExact(map[string]knownvalue.Check{
							"single": knownvalue.StringExact(""),
							"multi":  knownvalue.StringExact("a##b"),
						})),
					},
				},
				Check: resource.TestCheckResourceAttr(resourceName, "attributes.single", ""),
			},
		},
	})
}

// During the apply, the config also has the values that are ignored. They must not be written to Keycloak.
func TestAccKeycloakRole_ignoredEmptyAttribute(t *testing.T) {
	t.Parallel()

	name := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakRole_ignoredAttribute(name, "one", "value"),
				Check:  testAccCheckKeycloakRoleHasAttribute("keycloak_role.role", "attribute", "value"),
			},
			{
				Config: testKeycloakRole_ignoredAttribute(name, "two", ""),
				Check:  testAccCheckKeycloakRoleHasAttribute("keycloak_role.role", "attribute", "value"),
			},
		},
	})
}

func TestAccKeycloakRole_multiValuedAttributeNoDrift(t *testing.T) {
	t.Parallel()
	roleName := acctest.RandomWithPrefix("tf-acc")
	attributeName := acctest.RandomWithPrefix("tf-acc-tenant-roles")

	orderedValues := []string{"role-1", "role-2", "role-3", "role-4", "role-5"}
	attributeValue := strings.Join(orderedValues, MULTIVALUE_ATTRIBUTE_SEPARATOR)

	resourceName := "keycloak_role.role"

	var role keycloak.Role

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakRole_basicWithAttributes(roleName, attributeName, attributeValue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakRoleExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "attributes."+attributeName, attributeValue),
					testAccCheckKeycloakRoleFetch(resourceName, &role),
				),
			},
			{
				PreConfig: func() {
					// Keycloak won't persist a different order for a collection that already
					// holds the same items, so the values have to be replaced with a dummy
					// before they can be written back in a different order
					fetchedRole, err := keycloakClient.GetRole(testCtx, role.RealmId, role.Id)
					if err != nil {
						t.Fatal(err)
					}
					fetchedRole.Attributes = map[string][]string{
						attributeName: {"dummy"},
					}
					if err = keycloakClient.UpdateRole(testCtx, fetchedRole); err != nil {
						t.Fatal(err)
					}
					fetchedRole.Attributes = map[string][]string{
						attributeName: {"role-3", "role-5", "role-1", "role-4", "role-2"},
					}
					if err = keycloakClient.UpdateRole(testCtx, fetchedRole); err != nil {
						t.Fatal(err)
					}
				},
				Config:             testKeycloakRole_basicWithAttributes(roleName, attributeName, attributeValue),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestAccKeycloakRole_importWithAttributes(t *testing.T) {
	t.Parallel()
	roleName := acctest.RandomWithPrefix("tf-acc")
	attributeName := acctest.RandomWithPrefix("tf-acc")
	attributeValue := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakRole_basicWithAttributes(roleName, attributeName, attributeValue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakRoleExists("keycloak_role.role"),
					testAccCheckKeycloakRoleHasAttribute("keycloak_role.role", attributeName, attributeValue),
				),
			},
			{
				Config: testKeycloakRole_importRealmRoleWithAttributes(roleName, attributeName, attributeValue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakRoleExists("keycloak_role.imported-realm-role"),
					testAccCheckKeycloakRoleHasAttribute("keycloak_role.imported-realm-role", attributeName, attributeValue),
				),
			},
			{
				Config: testKeycloakRole_importRealmRoleWithoutAttributes(roleName, attributeName, attributeValue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakRoleExists("keycloak_role.imported-realm-role"),
					testAccCheckKeycloakRoleHasNoAttributes("keycloak_role.imported-realm-role"),
				),
			},
		},
	})
}

func TestAccKeycloakRole_import(t *testing.T) {
	t.Parallel()

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRoleNotDestroyed(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakRole_importRealmRole("non-existing-role"),
				ExpectError: regexp.MustCompile("Could not find role"),
			},
			{
				Config:      testKeycloakRole_importClientRole("view-profile", "non-existing-client"),
				ExpectError: regexp.MustCompile("openid client with name non-existing-client does not exist"),
			},
			{
				Config:      testKeycloakRole_importClientRole("non-existing-role", "account"),
				ExpectError: regexp.MustCompile("Could not find role"),
			},
			{
				Config: testKeycloakRole_importRealmRole("offline_access"),
				Check:  testAccCheckKeycloakRoleHasDescription("keycloak_role.imported-realm-role", "${role_offline-access}"),
			},
			{
				Config: testKeycloakRole_importClientRole("view-profile", "account"),
				Check:  testAccCheckKeycloakRoleHasDescription("keycloak_role.imported-client-role", "${role_view-profile}"),
			},
			{
				Config: testKeycloakRole_importAndModifyRealmRole("offline_access", "$${role_offline-access}"), // $ needs to be escaped
				Check:  testAccCheckKeycloakRoleHasDescription("keycloak_role.imported-realm-role", "${role_offline-access}"),
			},
			{
				Config: testKeycloakRole_importAndModifyRealmRole("offline_access", "updated-descr"),
				Check:  testAccCheckKeycloakRoleHasDescription("keycloak_role.imported-realm-role", "updated-descr"),
			},
			{
				Config: testKeycloakRole_importAndModifyClientRole("view-profile", "account", "updated-descr"),
				Check:  testAccCheckKeycloakRoleHasDescription("keycloak_role.imported-client-role", "updated-descr"),
			},
			{
				Config: testKeycloakRole_importCompositeRole("default-roles-" + testAccRealm.Realm),
				Check:  testAccCheckKeycloakRoleHasComposites("keycloak_role.imported-composite-role", []string{"uma_authorization", "offline_access", "view-profile", "manage-account"}),
			},
			{
				Config: testKeycloakRole_importAndModifyCompositeRole("default-roles-"+testAccRealm.Realm, []NestedRole{{Name: "offline_access"}, {Name: "uma_authorization"}}),
				Check:  testAccCheckKeycloakRoleHasComposites("keycloak_role.imported-composite-role", []string{"offline_access", "uma_authorization"}),
			},
			{
				Config: testKeycloakRole_importCompositeRole("default-roles-" + testAccRealm.Realm),
				Check:  testAccCheckKeycloakRoleHasComposites("keycloak_role.imported-composite-role", []string{"offline_access", "uma_authorization"}),
			},
			{
				Config: testKeycloakRole_importAndModifyCompositeRole("default-roles-"+testAccRealm.Realm, []NestedRole{{Name: "uma_authorization"}}),
				Check:  testAccCheckKeycloakRoleHasComposites("keycloak_role.imported-composite-role", []string{"uma_authorization"}),
			},
			{
				Config: testKeycloakRole_importCompositeRole("default-roles-" + testAccRealm.Realm),
				Check:  testAccCheckKeycloakRoleHasComposites("keycloak_role.imported-composite-role", []string{"uma_authorization"}),
			},
			{
				Config: testKeycloakRole_importAndModifyCompositeRole("default-roles-"+testAccRealm.Realm, []NestedRole{{Name: "uma_authorization"}, {Name: "manage-account", ClientId: stringPointer("account")}}),
				Check:  testAccCheckKeycloakRoleHasComposites("keycloak_role.imported-composite-role", []string{"uma_authorization", "manage-account"}),
			},
			{
				Config: testKeycloakRole_importCompositeRole("default-roles-" + testAccRealm.Realm),
				Check:  testAccCheckKeycloakRoleHasComposites("keycloak_role.imported-composite-role", []string{"uma_authorization", "manage-account"}),
			},
			{
				Config: testKeycloakRole_importNoCompositeRole("default-roles-" + testAccRealm.Realm),
				Check:  testAccCheckKeycloakRoleHasComposites("keycloak_role.imported-composite-role", []string{}),
			},
			{
				Config: testKeycloakRole_importCompositeRole("default-roles-" + testAccRealm.Realm),
				Check:  testAccCheckKeycloakRoleHasComposites("keycloak_role.imported-composite-role", []string{}),
			},
		},
	})
}

func testAccCheckKeycloakRoleNotDestroyed() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "keycloak_role" {
				continue
			}

			id := rs.Primary.ID
			realm := rs.Primary.Attributes["realm_id"]

			role, _ := keycloakClient.GetRole(testCtx, realm, id)
			if role == nil {
				return fmt.Errorf("role %s does not exists", id)
			}
		}

		return nil
	}
}

func testAccCheckKeycloakRoleHasDescription(resourceName, expectedDescription string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		role, err := getRoleFromState(state, resourceName)
		if err != nil {
			return err
		}

		if role.Description != expectedDescription {
			return fmt.Errorf("expected role's description to be %s, but was %s", expectedDescription, role.Description)
		}

		return nil
	}
}

func testAccCheckKeycloakRoleExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		_, err := getRoleFromState(s, resourceName)
		if err != nil {
			return err
		}

		return nil
	}
}

func testAccCheckKeycloakRoleDestroy() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for name, rs := range s.RootModule().Resources {
			if rs.Type != "keycloak_role" || strings.HasPrefix(name, "data") {
				continue
			}

			id := rs.Primary.ID
			realm := rs.Primary.Attributes["realm_id"]

			role, _ := keycloakClient.GetRole(testCtx, realm, id)
			if role != nil {
				return fmt.Errorf("%s with id %s still exists", name, id)
			}
		}

		return nil
	}
}

func testAccCheckKeycloakRoleFetch(resourceName string, role *keycloak.Role) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		fetchedRole, err := getRoleFromState(state, resourceName)
		if err != nil {
			return err
		}

		role.Id = fetchedRole.Id
		role.Name = fetchedRole.Name
		role.RealmId = fetchedRole.RealmId
		role.ClientId = fetchedRole.ClientId

		return nil
	}
}

func testAccCheckKeycloakRoleHasAttribute(resourceName, attributeName, attributeValue string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		role, err := getRoleFromState(state, resourceName)
		if err != nil {
			return err
		}

		if len(role.Attributes) != 1 || role.Attributes[attributeName][0] != attributeValue {
			return fmt.Errorf("expected role %s to have attribute %s with value %s", role.Name, attributeName, attributeValue)
		}

		return nil
	}
}

func testAccCheckKeycloakRoleHasNoAttributes(resourceName string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		role, err := getRoleFromState(state, resourceName)
		if err != nil {
			return err
		}

		if len(role.Attributes) != 0 {
			return fmt.Errorf("expected role %s to have no attributes", role.Name)
		}

		return nil
	}
}

func testAccCheckKeycloakRoleHasComposites(resourceName string, compositeRoleNames []string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		role, err := getRoleFromState(state, resourceName)
		if err != nil {
			return err
		}

		if len(compositeRoleNames) != 0 && !role.Composite {
			return fmt.Errorf("expected role %s to have composites, but has none", role.Name)
		}

		if len(compositeRoleNames) == 0 && role.Composite {
			return fmt.Errorf("expected role %s to have no composites, but has some", role.Name)
		}

		composites, err := keycloakClient.GetRoleComposites(testCtx, role)
		if err != nil {
			return err
		}

		for _, compositeRoleName := range compositeRoleNames {
			var found bool

			for _, composite := range composites {
				if composite.Name == compositeRoleName {
					found = true
				}
			}

			if !found {
				return fmt.Errorf("expected role %s to have composite %s", role.Name, compositeRoleName)
			}
		}

		for _, composite := range composites {
			var found bool

			for _, compositeRoleName := range compositeRoleNames {
				if composite.Name == compositeRoleName {
					found = true
				}
			}

			if !found {
				return fmt.Errorf("role %s had unexpected composite %s", role.Name, composite.Name)
			}
		}

		return nil
	}
}

func getRoleFromState(s *terraform.State, resourceName string) (*keycloak.Role, error) {
	rs, ok := s.RootModule().Resources[resourceName]
	if !ok {
		return nil, fmt.Errorf("resource not found: %s", resourceName)
	}

	id := rs.Primary.ID
	realm := rs.Primary.Attributes["realm_id"]

	role, err := keycloakClient.GetRole(testCtx, realm, id)
	if err != nil {
		return nil, fmt.Errorf("error getting role with id %s: %s", id, err)
	}

	return role, nil
}

func testKeycloakRole_basicRealm(role string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_role" "role" {
	name     = "%s"
	realm_id = data.keycloak_realm.realm.id
}
	`, testAccRealm.Realm, role)
}

func testKeycloakRole_basicRealmWithDescription(role, description string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_role" "role" {
	name        = "%s"
	description = "%s"
	realm_id    = data.keycloak_realm.realm.id
}
	`, testAccRealm.Realm, role, description)
}

func testKeycloakRole_basicClient(clientId, role string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
}

resource "keycloak_role" "role" {
	name      = "%s"
	realm_id  = data.keycloak_realm.realm.id
	client_id = keycloak_openid_client.client.id
}
	`, testAccRealm.Realm, clientId, role)
}

func testKeycloakRole_basicSamlClient(clientId, role string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_saml_client" "client" {
	client_id = "%s"
	realm_id  = data.keycloak_realm.realm.id
}

resource "keycloak_role" "role" {
	name      = "%s"
	realm_id  = data.keycloak_realm.realm.id
	client_id = keycloak_saml_client.client.id
}
	`, testAccRealm.Realm, clientId, role)
}

func testKeycloakRole_basicClientWithDescription(clientId, role, description string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
}

resource "keycloak_role" "role" {
	name        = "%s"
	realm_id    = data.keycloak_realm.realm.id
	client_id   = keycloak_openid_client.client.id
	description = "%s"
}
	`, testAccRealm.Realm, clientId, role, description)
}

func testKeycloakRole_composites(clientOne, clientTwo, roleOne, roleTwo, roleThree, roleFour, roleWithComposites string, composites []string) string {
	tfComposites := fmt.Sprintf("composite_roles = %s", arrayOfStringsForTerraformResource(composites))

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client_one" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
}

resource "keycloak_openid_client" "client_two" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
}

resource "keycloak_role" "role_1" {
	name     = "%s"
	realm_id = data.keycloak_realm.realm.id
}

resource "keycloak_role" "role_2" {
	name      = "%s"
	realm_id  = data.keycloak_realm.realm.id
	client_id = keycloak_openid_client.client_one.id
}

resource "keycloak_role" "role_3" {
	name     = "%s"
	realm_id = data.keycloak_realm.realm.id
}

resource "keycloak_role" "role_4" {
	name      = "%s"
	realm_id  = data.keycloak_realm.realm.id
	client_id = keycloak_openid_client.client_two.id
}

resource "keycloak_role" "role_with_composites" {
	name     = "%s"
	realm_id = data.keycloak_realm.realm.id

	%s
}
	`, testAccRealm.Realm, clientOne, clientTwo, roleOne, roleTwo, roleThree, roleFour, roleWithComposites, tfComposites)
}

func testKeycloakRole_twoAttributes(role, single, multi string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_role" "role" {
	name     = "%s"
	realm_id = data.keycloak_realm.realm.id
	attributes = {
		single = "%s"
		multi  = "%s"
	}
}
	`, testAccRealm.Realm, role, single, multi)
}

func testKeycloakRole_ignoredAttribute(role, description, attributeValue string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_role" "role" {
	name        = "%s"
	realm_id    = data.keycloak_realm.realm.id
	description = "%s"
	attributes = {
		attribute = "%s"
	}
	lifecycle {
		ignore_changes = [attributes]
	}
}
	`, testAccRealm.Realm, role, description, attributeValue)
}

func testKeycloakRole_basicWithAttributes(role, attributeName, attributeValue string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_role" "role" {
	name     = "%s"
	realm_id = data.keycloak_realm.realm.id
	attributes = {
		"%s" = "%s"
	}
}
	`, testAccRealm.Realm, role, attributeName, attributeValue)
}

func testKeycloakRole_importRealmRoleWithAttributes(role, attributeName, attributeValue string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_role" "role" {
	name     = "%s"
	realm_id = data.keycloak_realm.realm.id
	attributes = {
		"%s" = "%s"
	}
}

resource "keycloak_role" "imported-realm-role" {
	name     	= "%s"
	realm_id 	= data.keycloak_realm.realm.id
	import 		= true
	depends_on = [
		keycloak_role.role,
	]
}
	`, testAccRealm.Realm, role, attributeName, attributeValue, role)
}

func testKeycloakRole_importRealmRoleWithoutAttributes(role, attributeName, attributeValue string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_role" "role" {
	name     = "%s"
	realm_id = data.keycloak_realm.realm.id
	attributes = {
		"%s" = "%s"
	}
 	lifecycle {
		ignore_changes = [
		  attributes,
		]
  	}
}

resource "keycloak_role" "imported-realm-role" {
	name     	= "%s"
	realm_id 	= data.keycloak_realm.realm.id
	import 		= true
	attributes  = {}
	depends_on = [
		keycloak_role.role,
	]
}
	`, testAccRealm.Realm, role, attributeName, attributeValue, role)
}

func testKeycloakRole_importRealmRole(name string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}
resource "keycloak_role" "imported-realm-role" {
	name     	= "%s"
	realm_id 	= data.keycloak_realm.realm.id
	import 		= true
}
	`, testAccRealm.Realm, name)
}

func testKeycloakRole_importAndModifyRealmRole(name, newDescription string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}
resource "keycloak_role" "imported-realm-role" {
	name     	= "%s"
	realm_id 	= data.keycloak_realm.realm.id
	import 		= true
	description = "%s"
}
	`, testAccRealm.Realm, name, newDescription)
}

func testKeycloakRole_importClientRole(name, clientId string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}
resource "keycloak_openid_client" "imported-client" {
	realm_id    = data.keycloak_realm.realm.id
	client_id   = "%s"
	import		= true
	access_type = "PUBLIC"
}
resource "keycloak_role" "imported-client-role" {
	realm_id 	= data.keycloak_realm.realm.id
	client_id 	= keycloak_openid_client.imported-client.id
	name     	= "%s"
	import 		= true
}
	`, testAccRealm.Realm, clientId, name)
}

func testKeycloakRole_importAndModifyClientRole(name, clientId, newDescription string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}
resource "keycloak_openid_client" "imported-client" {
	realm_id    = data.keycloak_realm.realm.id
	client_id   = "%s"
	import		= true
	access_type = "PUBLIC"
}
resource "keycloak_role" "imported-client-role" {
	realm_id 	= data.keycloak_realm.realm.id
	client_id 	= keycloak_openid_client.imported-client.id
	name     	= "%s"
	import 		= true
	description = "%s"
}
	`, testAccRealm.Realm, clientId, name, newDescription)
}

type NestedRole struct {
	Name     string
	ClientId *string
}

func testKeycloakRole_importAndModifyCompositeRole(name string, nestedRoles []NestedRole) string {
	importedRoles := ""
	importedRoleRefs := ""

	for i, nestedRole := range nestedRoles {
		importedRoleRef := fmt.Sprintf("imported-noncomposite-role-%d", i)
		if nestedRole.ClientId == nil {
			importedRoles += fmt.Sprintf(`
resource "keycloak_role" "%s" {
	name     	= "%s"
	realm_id 	= data.keycloak_realm.realm.id
	import		= true
}
`, importedRoleRef, nestedRole.Name)
		} else {

			importedClientIdRef := fmt.Sprintf("imported-client-%d", i)

			importedRoles += fmt.Sprintf(`
resource "keycloak_openid_client" "%s" {
	realm_id    = data.keycloak_realm.realm.id
	client_id   = "%s"
	import		= true
	access_type = "PUBLIC"
}

resource "keycloak_role" "%s" {
	realm_id 	= data.keycloak_realm.realm.id
	client_id 	= keycloak_openid_client.%s.id
	name     	= "%s"
	import 		= true
}
`, importedClientIdRef, *nestedRole.ClientId, importedRoleRef, importedClientIdRef, nestedRole.Name)
		}

		if i != 0 {
			importedRoleRefs += ", "
		}
		importedRoleRefs += fmt.Sprintf("keycloak_role.%s.id", importedRoleRef)
	}

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

%s

resource "keycloak_role" "imported-composite-role" {
	name     	= "%s"
	realm_id 	= data.keycloak_realm.realm.id
	import 		= true
	composite_roles = [%s]
}
	`, testAccRealm.Realm, importedRoles, name, importedRoleRefs)
}

func testKeycloakRole_importCompositeRole(name string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_role" "imported-composite-role" {
	name     	= "%s"
	realm_id 	= data.keycloak_realm.realm.id
	import 		= true
}
	`, testAccRealm.Realm, name)
}

func testKeycloakRole_importNoCompositeRole(name string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_role" "imported-composite-role" {
	name     	= "%s"
	realm_id 	= data.keycloak_realm.realm.id
	import 		= true
	composite_roles  = []
}
	`, testAccRealm.Realm, name)
}
