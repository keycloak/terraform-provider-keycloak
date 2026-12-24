package provider

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

func TestAccKeycloakUser_basic_wo_attribute(t *testing.T) {
	username := acctest.RandomWithPrefix("tf-acc")

	resourceName := "keycloak_user.user"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakUser_basic_wo_attribute(username),
				Check:  testAccCheckKeycloakUserExists(resourceName),
			},
			{
				ResourceName:        resourceName,
				ImportState:         true,
				ImportStateVerify:   true,
				ImportStateIdPrefix: testAccRealm.Realm + "/",
			},
		},
	})
}

func TestAccKeycloakUser_basic(t *testing.T) {
	username := acctest.RandomWithPrefix("tf-acc")
	attributeName := acctest.RandomWithPrefix("tf-acc")
	attributeValue := acctest.RandomWithPrefix("tf-acc")

	resourceName := "keycloak_user.user"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakUser_basic(username, attributeName, attributeValue),
				Check:  testAccCheckKeycloakUserExists(resourceName),
			},
			{
				ResourceName:        resourceName,
				ImportState:         true,
				ImportStateVerify:   true,
				ImportStateIdPrefix: testAccRealm.Realm + "/",
			},
		},
	})
}

func TestAccKeycloakUser_withInitialPassword(t *testing.T) {
	username := acctest.RandomWithPrefix("tf-acc")
	password := acctest.RandomWithPrefix("tf-acc")
	clientId := acctest.RandomWithPrefix("tf-acc")

	resourceName := "keycloak_user.user"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakUser_initialPassword(username, password, clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakUserExists(resourceName),
					testAccCheckKeycloakUserInitialPasswordLogin(username, password, clientId),
				),
			},
		},
	})
}

func TestAccKeycloakUser_withInitialPasswordWriteOnly(t *testing.T) {
	username := acctest.RandomWithPrefix("tf-acc")
	passwordWO := acctest.RandomWithPrefix("tf-acc")
	passwordWOUpdated := acctest.RandomWithPrefix("tf-acc")
	passwordExplicit := acctest.RandomWithPrefix("tf-acc")
	passwordWOVersion := "someString"
	clientId := acctest.RandomWithPrefix("tf-acc")

	resourceName := "keycloak_user.user"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				// test CREATION of the initial password via write-only attribute
				Config: testKeycloakUser_initialPasswordWriteOnly(username, passwordWO, passwordWOVersion, clientId),
				Check: resource.ComposeTestCheckFunc(
					// assert the user against Keycloak's API (the write-only password SHOULD work)
					testAccCheckKeycloakUserExists(resourceName),
					testAccCheckKeycloakUserInitialPasswordLogin(username, passwordWO, clientId),

					// assert the user against the Terraform state (the password value SHOULD NOT be stored in state)
					resource.TestCheckNoResourceAttr(resourceName, "initial_password.0.value_wo"),
					resource.TestCheckResourceAttr(resourceName, "initial_password.0.value", ""),
					resource.TestCheckResourceAttr(resourceName, "initial_password.0.value_wo_version", passwordWOVersion),
				),
			},
			{
				// test NO RESET of the password when value_wo_version is NOT MODIFIED
				Config: testKeycloakUser_initialPasswordWriteOnly(username, passwordWOUpdated, passwordWOVersion, clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakUserInitialPasswordLogin(username, passwordWO, clientId),
					resource.TestCheckNoResourceAttr(resourceName, "initial_password.0.value_wo"),
				),
			},
			{
				// test RESET of the password when value_wo_version is MODIFIED
				Config: testKeycloakUser_initialPasswordWriteOnly(username, passwordWOUpdated, passwordWOVersion+"Updated", clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakUserInitialPasswordLogin(username, passwordWOUpdated, clientId),
					resource.TestCheckNoResourceAttr(resourceName, "initial_password.0.value_wo"),
					resource.TestCheckResourceAttr(resourceName, "initial_password.0.value_wo_version", passwordWOVersion+"Updated"),
				),
			},
			{
				// test that re-applying the same config results in an empty plan
				Config:             testKeycloakUser_initialPasswordWriteOnly(username, passwordWOUpdated, passwordWOVersion+"Updated", clientId),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// test that switching back to the explicit value keeps the existing password,
				// as `value` is still only respected during user creation
				Config: testKeycloakUser_initialPassword(username, passwordExplicit, clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakUserInitialPasswordLogin(username, passwordWOUpdated, clientId),
					resource.TestCheckResourceAttr(resourceName, "initial_password.0.value", passwordExplicit),
					resource.TestCheckResourceAttr(resourceName, "initial_password.0.value_wo_version", ""),
				),
			},
		},
	})
}

// TestAccKeycloakUser_withInitialPasswordWriteOnlyFromComputedValue covers the documented use case
// where `value_wo` comes from an ephemeral or computed source, so its value is unknown while the
// plan is created. This is the only case that exercises the nested `GetRawConfigAt` lookup with an
// unknown value.
func TestAccKeycloakUser_withInitialPasswordWriteOnlyFromComputedValue(t *testing.T) {
	username := acctest.RandomWithPrefix("tf-acc")
	clientId := acctest.RandomWithPrefix("tf-acc")

	resourceName := "keycloak_user.user"
	passwordSourceName := "keycloak_openid_client.password_source"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				// test CREATION of the initial password from a value that is unknown during plan
				Config: testKeycloakUser_initialPasswordWriteOnlyFromComputedValue(username, clientId),
				Check: resource.ComposeTestCheckFunc(
					// assert the user against Keycloak's API (the computed write-only password SHOULD work)
					testAccCheckKeycloakUserExists(resourceName),
					testAccCheckKeycloakUserInitialPasswordLoginFromState(username, clientId, passwordSourceName, "client_secret"),

					// assert the user against the Terraform state (the password value SHOULD NOT be stored in state)
					resource.TestCheckNoResourceAttr(resourceName, "initial_password.0.value_wo"),
					resource.TestCheckResourceAttr(resourceName, "initial_password.0.value", ""),
					resource.TestCheckResourceAttr(resourceName, "initial_password.0.value_wo_version", "version1"),
				),
			},
			{
				// test that re-applying the same config results in an empty plan
				Config:             testKeycloakUser_initialPasswordWriteOnlyFromComputedValue(username, clientId),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

// TestAccKeycloakUser_initialPasswordMigrationToWriteOnly covers the migration of an existing user
// from `value` to `value_wo`, which is the case the configuration side of
// `initialPasswordUsesWriteOnly` is needed for. Without it, the diff of the appearing
// `value_wo_version` would be suppressed and the password would never be reset.
func TestAccKeycloakUser_initialPasswordMigrationToWriteOnly(t *testing.T) {
	username := acctest.RandomWithPrefix("tf-acc")
	passwordExplicit := acctest.RandomWithPrefix("tf-acc")
	passwordWO := acctest.RandomWithPrefix("tf-acc")
	passwordWOVersion := "someString"
	clientId := acctest.RandomWithPrefix("tf-acc")

	resourceName := "keycloak_user.user"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				// test CREATION of the initial password via the legacy value
				Config: testKeycloakUser_initialPassword(username, passwordExplicit, clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakUserExists(resourceName),
					testAccCheckKeycloakUserInitialPasswordLogin(username, passwordExplicit, clientId),
				),
			},
			{
				// test RESET of the password when an existing user is migrated to the write-only argument
				Config: testKeycloakUser_initialPasswordWriteOnly(username, passwordWO, passwordWOVersion, clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakUserInitialPasswordLogin(username, passwordWO, clientId),
					resource.TestCheckNoResourceAttr(resourceName, "initial_password.0.value_wo"),
					resource.TestCheckResourceAttr(resourceName, "initial_password.0.value", ""),
					resource.TestCheckResourceAttr(resourceName, "initial_password.0.value_wo_version", passwordWOVersion),
				),
			},
			{
				// test that re-applying the same config results in an empty plan
				Config:             testKeycloakUser_initialPasswordWriteOnly(username, passwordWO, passwordWOVersion, clientId),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestAccKeycloakUser_initialPasswordWriteOnlyValidation(t *testing.T) {
	username := acctest.RandomWithPrefix("tf-acc")
	password := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakUser_initialPasswordBlock(username, fmt.Sprintf(`value_wo = "%s"`, password)),
				ExpectError: regexp.MustCompile(`(Missing required argument|value_wo.+value_wo_version)`),
			},
			{
				Config:      testKeycloakUser_initialPasswordBlock(username, `value_wo_version = "1"`),
				ExpectError: regexp.MustCompile(`(Missing required argument|value_wo.+value_wo_version)`),
			},
			{
				Config:      testKeycloakUser_initialPasswordBlock(username, fmt.Sprintf("value_wo = \"%s\"\n\t\tvalue_wo_version = \"\"", password)),
				ExpectError: regexp.MustCompile(`value_wo_version.+ to not be an empty string`),
			},
			{
				Config:      testKeycloakUser_initialPasswordBlock(username, "value_wo = \"\"\n\t\tvalue_wo_version = \"1\""),
				ExpectError: regexp.MustCompile(`value_wo.+ to not be an empty string`),
			},
			{
				Config:      testKeycloakUser_initialPasswordBlock(username, fmt.Sprintf("value = \"%s\"\n\t\tvalue_wo = \"%s\"\n\t\tvalue_wo_version = \"1\"", password, password)),
				ExpectError: regexp.MustCompile(`(Conflicting configuration arguments|Invalid combination of arguments)`),
			},
			{
				Config:      testKeycloakUser_initialPasswordBlock(username, `temporary = true`),
				ExpectError: regexp.MustCompile(`(Invalid combination of arguments|one of .+value.+value_wo.+ must be specified)`),
			},
		},
	})
}

func TestAccKeycloakUser_createAfterManualDestroy(t *testing.T) {
	var user = &keycloak.User{}

	username := acctest.RandomWithPrefix("tf-acc")
	attributeName := acctest.RandomWithPrefix("tf-acc")
	attributeValue := acctest.RandomWithPrefix("tf-acc")
	resourceName := "keycloak_user.user"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakUser_basic(username, attributeName, attributeValue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakUserExists(resourceName),
					testAccCheckKeycloakUserFetch(resourceName, user),
				),
			},
			{
				PreConfig: func() {
					err := keycloakClient.DeleteUser(testCtx, user.RealmId, user.Id)
					if err != nil {
						t.Fatal(err)
					}
				},
				Config: testKeycloakUser_basic(username, attributeName, attributeValue),
				Check:  testAccCheckKeycloakUserExists(resourceName),
			},
		},
	})
}

func TestAccKeycloakUser_updateUsername(t *testing.T) {
	usernameOne := acctest.RandomWithPrefix("tf-acc")
	usernameTwo := acctest.RandomWithPrefix("tf-acc")
	attributeName := acctest.RandomWithPrefix("tf-acc")
	attributeValue := acctest.RandomWithPrefix("tf-acc")

	resourceName := "keycloak_user.user"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakUser_basic(usernameOne, attributeName, attributeValue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakUserExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "username", usernameOne),
				),
			},
			{
				Config: testKeycloakUser_basic(usernameTwo, attributeName, attributeValue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakUserExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "username", usernameTwo),
				),
			},
		},
	})
}

func TestAccKeycloakUser_updateWithInitialPasswordChangeDoesNotReset(t *testing.T) {
	username := acctest.RandomWithPrefix("tf-acc")
	passwordOne := acctest.RandomWithPrefix("tf-acc")
	passwordTwo := acctest.RandomWithPrefix("tf-acc")
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakUser_initialPassword(username, passwordOne, clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakUserInitialPasswordLogin(username, passwordOne, clientId),
				),
			},
			{
				Config: testKeycloakUser_initialPassword(username, passwordTwo, clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakUserInitialPasswordLogin(username, passwordOne, clientId),
				),
			},
		},
	})
}

func TestAccKeycloakUser_updateInPlace(t *testing.T) {
	userOne := &keycloak.User{
		RealmId:       "terraform-" + acctest.RandString(10),
		Username:      "terraform-user-" + acctest.RandString(10),
		Email:         fmt.Sprintf("%s@gmail.com", acctest.RandString(10)),
		FirstName:     acctest.RandString(10),
		LastName:      acctest.RandString(10),
		Enabled:       randomBool(),
		EmailVerified: randomBool(),
	}

	userTwo := &keycloak.User{
		RealmId:       userOne.RealmId,
		Username:      userOne.Username,
		Email:         fmt.Sprintf("%s@gmail.com", acctest.RandString(10)),
		FirstName:     acctest.RandString(10),
		LastName:      acctest.RandString(10),
		Enabled:       randomBool(),
		EmailVerified: !userOne.EmailVerified,
	}

	resourceName := "keycloak_user.user"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakUser_fromInterface(userOne),
				Check:  testAccCheckKeycloakUserExists(resourceName),
			},
			{
				Config: testKeycloakUser_fromInterface(userTwo),
				Check:  testAccCheckKeycloakUserExists(resourceName),
			},
		},
	})
}

func TestAccKeycloakUser_unsetOptionalAttributes(t *testing.T) {
	attributeName := acctest.RandomWithPrefix("tf-acc")
	userWithOptionalAttributes := &keycloak.User{
		RealmId:   "terraform-" + acctest.RandString(10),
		Username:  "terraform-user-" + acctest.RandString(10),
		Email:     fmt.Sprintf("%s@gmail.com", acctest.RandString(10)),
		FirstName: acctest.RandString(10),
		LastName:  acctest.RandString(10),
		Enabled:   randomBool(),
		Attributes: map[string][]string{
			attributeName: {
				acctest.RandString(230),
				acctest.RandString(12),
			},
		},
	}

	resourceName := "keycloak_user.user"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakUser_fromInterface(userWithOptionalAttributes),
				Check:  testAccCheckKeycloakUserExists(resourceName),
			},
			{
				Config: testKeycloakUser_basic(userWithOptionalAttributes.Username, attributeName, strings.Join(userWithOptionalAttributes.Attributes[attributeName], "")),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakUserExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "email", ""),
					resource.TestCheckResourceAttr(resourceName, "first_name", ""),
					resource.TestCheckResourceAttr(resourceName, "last_name", ""),
				),
			},
		},
	})
}

func TestAccKeycloakUser_validateLowercaseUsernames(t *testing.T) {
	username := "terraform-user-" + strings.ToUpper(acctest.RandString(10))
	attributeName := "terraform-attribute-" + acctest.RandString(10)
	attributeValue := acctest.RandString(250)

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakUser_basic(username, attributeName, attributeValue),
				ExpectError: regexp.MustCompile("expected username .+ to be all lowercase"),
			},
		},
	})
}

func TestAccKeycloakUser_federatedLink(t *testing.T) {
	sourceUserName := acctest.RandomWithPrefix("tf-acc")
	sourceUserName2 := acctest.RandomWithPrefix("tf-acc")
	destinationRealmName := acctest.RandomWithPrefix("tf-acc")

	resourceName := "keycloak_user.destination_user"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakUser_FederationLink(sourceUserName, destinationRealmName),
				Check:  testAccCheckKeycloakUserHasFederationLinkWithSourceUserName(resourceName, sourceUserName),
			},
			{
				Config: testKeycloakUser_FederationLink(sourceUserName2, destinationRealmName),
				Check:  testAccCheckKeycloakUserHasFederationLinkWithSourceUserName(resourceName, sourceUserName2),
			},
		},
	})
}

func TestAccKeycloakUser_import(t *testing.T) {
	t.Parallel()

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserNotDestroyed(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakUser_import("master", "non-existing-username"),
				ExpectError: regexp.MustCompile("no user found for username non-existing-username"),
			},
			{
				Config: testKeycloakUser_import("master", "service-account-terraform"),
				Check:  testAccCheckKeycloakUserExistsWithUsername("keycloak_user.user", "service-account-terraform"),
			},
		},
	})
}

func TestAccKeycloakUser_importDefaultBoolFieldMatrix(t *testing.T) {
	t.Parallel()

	boolPtr := func(b bool) *bool { return &b }

	tests := []struct {
		name                string
		serverEnabled       bool
		serverEmailVerified bool
		configEnabled       *bool // nil = omit from config
		configEmailVerified *bool
		expectEnabled       bool
		expectEmailVerified bool
	}{
		// enabled: Default:true — omit means config declares true
		{"enabled: server=true config=false", true, false, boolPtr(false), nil, false, false},
		{"enabled: server=false config=true", false, false, boolPtr(true), nil, true, false},
		{"enabled: server=false config=omit", false, false, nil, nil, true, false},
		// email_verified: Default:false — omit means config declares false
		{"email_verified: server=true config=false", true, true, nil, boolPtr(false), true, false},
		{"email_verified: server=true config=omit", true, true, nil, nil, true, false},
		{"email_verified: server=false config=true", true, false, nil, boolPtr(true), true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			username := acctest.RandomWithPrefix("tf-acc")

			user := &keycloak.User{
				RealmId:       testAccRealm.Realm,
				Username:      username,
				Enabled:       tt.serverEnabled,
				EmailVerified: tt.serverEmailVerified,
			}
			err := keycloakClient.NewUser(testCtx, user)
			if err != nil {
				t.Fatal(err)
			}

			resource.Test(t, resource.TestCase{
				ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
				PreCheck:                 func() { testAccPreCheck(t) },
				CheckDestroy:             testAccCheckKeycloakUserNotDestroyed(),
				Steps: []resource.TestStep{
					{
						Config: testKeycloakUser_importWithBoolFields(testAccRealm.Realm, username, tt.configEnabled, tt.configEmailVerified),
						Check: func(s *terraform.State) error {
							fetchedUser, err := getUserFromState(s, "keycloak_user.user")
							if err != nil {
								return err
							}
							if fetchedUser.Enabled != tt.expectEnabled {
								return fmt.Errorf("expected enabled=%t, got %t", tt.expectEnabled, fetchedUser.Enabled)
							}
							if fetchedUser.EmailVerified != tt.expectEmailVerified {
								return fmt.Errorf("expected email_verified=%t, got %t", tt.expectEmailVerified, fetchedUser.EmailVerified)
							}
							return nil
						},
					},
				},
			})
		})
	}
}

func TestAccKeycloakUser_multiValuedAttributeNoDrift(t *testing.T) {
	username := acctest.RandomWithPrefix("tf-acc")
	attributeName := acctest.RandomWithPrefix("tf-acc-tenant-roles")

	attributeValue := "role-1##role-2##role-3##role-4##role-5##role-6##role-7##role-8##role-9##role-10"
	resourceName := "keycloak_user.user"

	var user keycloak.User

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakUser_basic(username, attributeName, attributeValue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakUserExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "attributes."+attributeName, attributeValue),
					testAccCheckKeycloakUserFetch(resourceName, &user),
				),
			},
			{
				PreConfig: func() {
					// right now, Keycloak won't persist different order of items in a collection
					// if existing collection with roles has same items, so in order to achieve a different order
					// we need to first put there a different attribute and then the original items in a different order
					fullUser, err := keycloakClient.GetUser(testCtx, user.RealmId, user.Id)
					if err != nil {
						t.Fatal(err)
					}
					fullUser.Attributes = map[string][]string{
						attributeName: {"dummy"},
					}
					if err = keycloakClient.UpdateUser(testCtx, fullUser); err != nil {
						t.Fatal(err)
					}
					fullUser.Attributes = map[string][]string{
						attributeName: {"role-5", "role-3", "role-10", "role-1", "role-8", "role-2", "role-9", "role-4", "role-7", "role-6"},
					}
					if err = keycloakClient.UpdateUser(testCtx, fullUser); err != nil {
						t.Fatal(err)
					}
				},
				Config:             testKeycloakUser_basic(username, attributeName, attributeValue),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func testAccCheckKeycloakUserNotDestroyed() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "keycloak_user" {
				continue
			}

			id := rs.Primary.ID
			realm := rs.Primary.Attributes["realm_id"]

			user, _ := keycloakClient.GetUser(testCtx, realm, id)
			if user == nil {
				return fmt.Errorf("user %s does not exists", id)
			}
		}

		return nil
	}
}

func testAccCheckKeycloakUserExistsWithUsername(resourceName, username string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		user, err := getUserFromState(s, resourceName)
		if err != nil {
			return err
		}

		if user.Username != username {
			return fmt.Errorf("no user found for username %s", username)
		}

		return nil
	}
}

func testAccCheckKeycloakUserHasFederationLinkWithSourceUserName(resourceName, sourceUserName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		fetchedUser, err := getUserFromState(s, resourceName)
		if err != nil {
			return err
		}

		var found = false
		for _, federatedIdentity := range fetchedUser.FederatedIdentities {
			if federatedIdentity.UserName == sourceUserName {
				found = true
			}
			if !found {
				return fmt.Errorf("user had unexpected federatedLink %s or unexpected username %s", federatedIdentity.IdentityProvider, federatedIdentity.UserName)
			}
		}

		if !found {
			return fmt.Errorf("user had no federatedLink, but one was expected")
		}

		return nil
	}
}

func testAccCheckKeycloakUserExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		_, err := getUserFromState(s, resourceName)
		if err != nil {
			return err
		}

		return nil
	}
}

func testAccCheckKeycloakUserFetch(resourceName string, user *keycloak.User) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		fetchedUser, err := getUserFromState(s, resourceName)
		if err != nil {
			return err
		}

		user.Id = fetchedUser.Id
		user.RealmId = fetchedUser.RealmId

		return nil
	}
}

func testAccCheckKeycloakUserInitialPasswordLogin(username, password, clientId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		httpClient := keycloakClient.GetHttpClient()

		resourceUrl := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", os.Getenv("KEYCLOAK_URL"), testAccRealm.Realm)

		form := url.Values{}
		form.Add("username", username)
		form.Add("password", password)
		form.Add("client_id", clientId)
		form.Add("grant_type", "password")

		request, err := http.NewRequest(http.MethodPost, resourceUrl, strings.NewReader(form.Encode()))
		if err != nil {
			return err
		}
		request.Header.Add("Content-Type", "application/x-www-form-urlencoded")

		response, err := httpClient.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()

		if response.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(response.Body)
			return fmt.Errorf("user with username %s cannot login with password %s\n body: %s", username, password, string(body))
		}

		return nil
	}
}

// testAccCheckKeycloakUserInitialPasswordLoginFromState logs in with a password that is only known
// after apply, as it is taken from the state of the resource that produced it
func testAccCheckKeycloakUserInitialPasswordLoginFromState(username, clientId, resourceName, attribute string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		password := rs.Primary.Attributes[attribute]
		if password == "" {
			return fmt.Errorf("attribute %s of %s is empty", attribute, resourceName)
		}

		return testAccCheckKeycloakUserInitialPasswordLogin(username, password, clientId)(s)
	}
}

func testAccCheckKeycloakUserDestroy() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "keycloak_user" {
				continue
			}

			id := rs.Primary.ID
			realm := rs.Primary.Attributes["realm_id"]

			user, _ := keycloakClient.GetUser(testCtx, realm, id)
			if user != nil {
				return fmt.Errorf("user with id %s still exists", id)
			}
		}

		return nil
	}
}

func getUserFromState(s *terraform.State, resourceName string) (*keycloak.User, error) {
	rs, ok := s.RootModule().Resources[resourceName]
	if !ok {
		return nil, fmt.Errorf("resource not found: %s", resourceName)
	}

	id := rs.Primary.ID
	realm := rs.Primary.Attributes["realm_id"]

	user, err := keycloakClient.GetUser(testCtx, realm, id)
	if err != nil {
		return nil, fmt.Errorf("error getting user with id %s: %s", id, err)
	}

	return user, nil
}

func testKeycloakUser_basic_wo_attribute(username string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_user" "user" {
	realm_id = data.keycloak_realm.realm.id
	username = "%s"
}
	`, testAccRealm.Realm, username)
}

func userProfile(realmRef string) (string, string) {

	return fmt.Sprintf(`
resource "keycloak_realm_user_profile" "realm_user_profile" {
	realm_id = %s
	attribute {
		name = "username"
    }
	attribute {
		name = "email"
    }
	attribute {
		name = "firstName"
		display_name = "$${firstName}"
		permissions {
            view = ["admin", "user"]
            edit = ["admin", "user"]
        }
    }
	attribute {
		name = "lastName"
		display_name = "$${lastName}"
		permissions {
            view = ["admin", "user"]
            edit = ["admin", "user"]
        }
    }
	unmanaged_attribute_policy = "ENABLED"
}
`, realmRef), `
depends_on = [
    keycloak_realm_user_profile.realm_user_profile
  ]`
}

func testKeycloakUser_basic(username, attributeName, attributeValue string) string {
	userProfile, dependsOn := userProfile("data.keycloak_realm.realm.id")
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

%s

resource "keycloak_user" "user" {
	realm_id = data.keycloak_realm.realm.id
	username = "%s"
	attributes = {
		"%s" = "%s"
	}
	first_name = ""
	last_name  = ""

    %s
}
	`, testAccRealm.Realm, userProfile, username, attributeName, attributeValue, dependsOn)
}

func testKeycloakUser_initialPassword(username string, password string, clientId string) string {
	userProfile, dependsOn := userProfile("data.keycloak_realm.realm.id")
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}


%s

resource "keycloak_openid_client" "client" {
	realm_id                     = data.keycloak_realm.realm.id
	client_id                    = "%s"

	name                         = "test client"
	enabled                      = true

	access_type                  = "PUBLIC"
	direct_access_grants_enabled = true

	# deleting the user and the client of a session at the same time can end in a database deadlock
	depends_on = [keycloak_user.user]
}

resource "keycloak_user" "user" {
	realm_id         = data.keycloak_realm.realm.id
	username         = "%s"
	initial_password {
		value = "%s"
		temporary = false
	}
	%s
}
	`, testAccRealm.Realm, userProfile, clientId, username, password, dependsOn)
}

func testKeycloakUser_initialPasswordWriteOnly(username, passwordWriteOnly, passwordWriteOnlyVersion, clientId string) string {
	userProfile, dependsOn := userProfile("data.keycloak_realm.realm.id")
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}


%s

resource "keycloak_openid_client" "client" {
	realm_id                     = data.keycloak_realm.realm.id
	client_id                    = "%s"

	name                         = "test client"
	enabled                      = true

	access_type                  = "PUBLIC"
	direct_access_grants_enabled = true

	# deleting the user and the client of a session at the same time can end in a database deadlock
	depends_on = [keycloak_user.user]
}

resource "keycloak_user" "user" {
	realm_id         = data.keycloak_realm.realm.id
	username         = "%s"
	initial_password {
		value_wo         = "%s"
		value_wo_version = "%s"
		temporary        = false
	}
	%s
}
	`, testAccRealm.Realm, userProfile, clientId, username, passwordWriteOnly, passwordWriteOnlyVersion, dependsOn)
}

func testKeycloakUser_initialPasswordWriteOnlyFromComputedValue(username, clientId string) string {
	userProfile, dependsOn := userProfile("data.keycloak_realm.realm.id")
	// 'value_wo_version' always ends up as "version1", but making it conditional keeps the value
	// unknown during validation, which is the same situation as a value coming from another module
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}


%s

resource "keycloak_openid_client" "client" {
	realm_id                     = data.keycloak_realm.realm.id
	client_id                    = "%s"

	name                         = "test client"
	enabled                      = true

	access_type                  = "PUBLIC"
	direct_access_grants_enabled = true

	# deleting the user and the client of a session at the same time can end in a database deadlock
	depends_on = [keycloak_user.user]
}

resource "keycloak_openid_client" "password_source" {
	realm_id    = data.keycloak_realm.realm.id
	client_id   = "%s-password-source"

	access_type = "CONFIDENTIAL"
}

resource "keycloak_user" "user" {
	realm_id         = data.keycloak_realm.realm.id
	username         = "%s"
	initial_password {
		value_wo         = keycloak_openid_client.password_source.client_secret
		value_wo_version = keycloak_openid_client.password_source.id != "" ? "version1" : "version0"
		temporary        = false
	}
	%s
}
	`, testAccRealm.Realm, userProfile, clientId, clientId, username, dependsOn)
}

func testKeycloakUser_initialPasswordBlock(username, initialPasswordArguments string) string {
	userProfile, dependsOn := userProfile("data.keycloak_realm.realm.id")
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

%s

resource "keycloak_user" "user" {
	realm_id = data.keycloak_realm.realm.id
	username = "%s"
	initial_password {
		%s
	}
	%s
}
	`, testAccRealm.Realm, userProfile, username, initialPasswordArguments, dependsOn)
}

func testKeycloakUser_fromInterface(user *keycloak.User) string {
	userProfile, dependsOn := userProfile("data.keycloak_realm.realm.id")
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

%s

resource "keycloak_user" "user" {
	realm_id       = data.keycloak_realm.realm.id
	username       = "%s"

	email          = "%s"
	first_name     = "%s"
	last_name      = "%s"
	enabled        = %t
	email_verified = "%t"
	%s
}
	`, testAccRealm.Realm, userProfile, user.Username, user.Email, user.FirstName, user.LastName, user.Enabled, user.EmailVerified, dependsOn)
}

func testKeycloakUser_FederationLink(sourceRealmUserName, destinationRealmId string) string {
	userProfile, dependsOn := userProfile("keycloak_realm.source_realm.id")
	return fmt.Sprintf(`
resource "keycloak_realm" "source_realm" {
  realm   = "source_test_realm"
  enabled = true
}

%s

resource "keycloak_openid_client" "destination_client" {
  realm_id                 = "${keycloak_realm.source_realm.id}"
  client_id                = "destination_client"
  client_secret            = "secret"
  access_type              = "CONFIDENTIAL"
  standard_flow_enabled    = true
  valid_redirect_uris = [
    "http://localhost:8080/*",
  ]
}

resource "keycloak_user" "source_user" {
  realm_id   = "${keycloak_realm.source_realm.id}"
  username   = "%s"
  initial_password {
    value     = "source"
    temporary = false
  }
  %s
}

resource "keycloak_realm" "destination_realm" {
  realm   = "%s"
  enabled = true
}

resource keycloak_oidc_identity_provider source_oidc_idp {
  realm              = "${keycloak_realm.destination_realm.id}"
  alias              = "source"
  authorization_url  = "http://localhost:8080/auth/realms/${keycloak_realm.source_realm.id}/protocol/openid-connect/auth"
  token_url          = "http://localhost:8080/auth/realms/${keycloak_realm.source_realm.id}/protocol/openid-connect/token"
  client_id          = "${keycloak_openid_client.destination_client.client_id}"
  client_secret      = "${keycloak_openid_client.destination_client.client_secret}"
  default_scopes     = "openid"
}

resource "keycloak_user" "destination_user" {
  realm_id   = "${keycloak_realm.destination_realm.id}"
  username   = "my_destination_username"
  federated_identity {
    identity_provider = "${keycloak_oidc_identity_provider.source_oidc_idp.alias}"
    user_id           = "${keycloak_user.source_user.id}"
    user_name         = "${keycloak_user.source_user.username}"
  }
  %s
}
	`, userProfile, sourceRealmUserName, dependsOn, destinationRealmId, dependsOn)
}

func testKeycloakUser_import(realmId, username string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}
resource "keycloak_user" "user" {
	realm_id = data.keycloak_realm.realm.id
	username = "%s"
	import = "true"
}
	`, realmId, username)
}

func testKeycloakUser_importWithBoolFields(realmId, username string, enabled, emailVerified *bool) string {
	var fields string
	if enabled != nil {
		fields += fmt.Sprintf("\n\tenabled        = %t", *enabled)
	}
	if emailVerified != nil {
		fields += fmt.Sprintf("\n\temail_verified = %t", *emailVerified)
	}
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}
resource "keycloak_user" "user" {
	realm_id = data.keycloak_realm.realm.id
	username = "%s"%s
	import   = "true"
}
	`, realmId, username, fields)
}
