package provider

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

func TestAccKeycloakUser_clearRequiredActions(t *testing.T) {
	t.Parallel()

	username := acctest.RandomWithPrefix("tf-acc")

	resourceName := "keycloak_user.user"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakUser_requiredActions(username, false, `required_actions = ["UPDATE_PASSWORD", "VERIFY_EMAIL"]`),
				Check:  testAccCheckKeycloakUserRequiredActions(resourceName, "UPDATE_PASSWORD", "VERIFY_EMAIL"),
			},
			{
				Config: testKeycloakUser_requiredActions(username, false, `required_actions = ["UPDATE_PASSWORD"]`),
				Check:  testAccCheckKeycloakUserRequiredActions(resourceName, "UPDATE_PASSWORD"),
			},
			{
				// omitting the argument leaves the actions as they are
				Config: testKeycloakUser_requiredActions(username, true, ""),
				Check:  testAccCheckKeycloakUserRequiredActions(resourceName, "UPDATE_PASSWORD"),
			},
			{
				// an empty set removes the last action
				Config: testKeycloakUser_requiredActions(username, true, "required_actions = []"),
				Check:  testAccCheckKeycloakUserRequiredActions(resourceName),
			},
			{
				Config:             testKeycloakUser_requiredActions(username, true, "required_actions = []"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestAccKeycloakUser_temporaryPasswordKeepsRequiredAction(t *testing.T) {
	t.Parallel()

	username := acctest.RandomWithPrefix("tf-acc")
	initialPassword := `
	initial_password {
		value     = "` + acctest.RandomWithPrefix("tf-acc") + `"
		temporary = true
	}`

	resourceName := "keycloak_user.user"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakUser_requiredActions(username, false, initialPassword),
				Check:  testAccCheckKeycloakUserRequiredActions(resourceName, "UPDATE_PASSWORD"),
			},
			{
				Config:             testKeycloakUser_requiredActions(username, false, initialPassword),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// an update of another argument must not remove the action which Keycloak added
				Config: testKeycloakUser_requiredActions(username, true, initialPassword),
				Check:  testAccCheckKeycloakUserRequiredActions(resourceName, "UPDATE_PASSWORD"),
			},
			{
				Config: testKeycloakUser_requiredActions(username, true, initialPassword+"\n\trequired_actions = []"),
				Check:  testAccCheckKeycloakUserRequiredActions(resourceName),
			},
		},
	})
}

func TestAccKeycloakUser_importClearsRequiredActions(t *testing.T) {
	t.Parallel()

	username := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakUserNotDestroyed(),
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					err := keycloakClient.NewUser(testCtx, &keycloak.User{
						RealmId:         testAccRealm.Realm,
						Username:        username,
						Enabled:         true,
						RequiredActions: []string{"UPDATE_PASSWORD"},
					})
					if err != nil {
						t.Fatal(err)
					}
				},
				Config: testKeycloakUser_requiredActions(username, false, "import = true\n\trequired_actions = []"),
				Check:  testAccCheckKeycloakUserRequiredActions("keycloak_user.user"),
			},
		},
	})
}

// testAccCheckKeycloakUserRequiredActions asserts the required actions both in Keycloak and in the state.
func testAccCheckKeycloakUserRequiredActions(resourceName string, expected ...string) resource.TestCheckFunc {
	checks := []resource.TestCheckFunc{
		func(s *terraform.State) error {
			user, err := getUserFromState(s, resourceName)
			if err != nil {
				return err
			}

			actual := slices.Sorted(slices.Values(user.RequiredActions))
			if !slices.Equal(actual, expected) {
				return fmt.Errorf("expected user %s to have required actions %v, but got %v", user.Username, expected, actual)
			}

			return nil
		},
		resource.TestCheckResourceAttr(resourceName, "required_actions.#", fmt.Sprint(len(expected))),
	}
	for _, requiredAction := range expected {
		checks = append(checks, resource.TestCheckTypeSetElemAttr(resourceName, "required_actions.*", requiredAction))
	}

	return resource.ComposeTestCheckFunc(checks...)
}

func testKeycloakUser_requiredActions(username string, emailVerified bool, arguments string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_user" "user" {
	realm_id       = data.keycloak_realm.realm.id
	username       = "%s"
	email_verified = %t
	%s
}
	`, testAccRealm.Realm, username, emailVerified, arguments)
}

// Keycloak ignores "requiredActions": null on a user update and only removes
// the actions when it receives an empty list, so an omitted required_actions
// must be sent as null and an empty one as [].
func TestMapFromDataToUserRequiredActions(t *testing.T) {
	cases := map[string]struct {
		config   cty.Value
		state    map[string]string
		expected string
	}{
		"omitted": {
			config:   cty.NullVal(cty.Set(cty.String)),
			state:    map[string]string{"required_actions.#": "0"},
			expected: "null",
		},
		"omitted with an action in the state": {
			config:   cty.NullVal(cty.Set(cty.String)),
			state:    map[string]string{"required_actions.#": "1", "required_actions.0": "UPDATE_PASSWORD"},
			expected: "null",
		},
		"empty": {
			config:   cty.SetValEmpty(cty.String),
			state:    map[string]string{"required_actions.#": "0"},
			expected: "[]",
		},
		"configured": {
			config:   cty.SetVal([]cty.Value{cty.StringVal("UPDATE_PASSWORD")}),
			state:    map[string]string{"required_actions.#": "1", "required_actions.0": "UPDATE_PASSWORD"},
			expected: `["UPDATE_PASSWORD"]`,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			data := resourceKeycloakUser().Data(&sdkterraform.InstanceState{
				ID:         "example",
				Attributes: tc.state,
				RawConfig:  cty.ObjectVal(map[string]cty.Value{"required_actions": tc.config}),
			})

			body, err := json.Marshal(mapFromDataToUser(data))
			if err != nil {
				t.Fatal(err)
			}

			var decoded map[string]json.RawMessage
			if err := json.Unmarshal(body, &decoded); err != nil {
				t.Fatal(err)
			}
			if got := string(decoded["requiredActions"]); got != tc.expected {
				t.Fatalf("requiredActions = %s, want %s", got, tc.expected)
			}
		})
	}
}
