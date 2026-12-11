package provider

import (
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

func TestAccKeycloakOidcIdentityProvider_basic(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_basic(oidcName),
				Check:  testAccCheckKeycloakOidcIdentityProviderExists("keycloak_oidc_identity_provider.oidc"),
			},
		},
	})
}

func TestAccKeycloakOidcIdentityProvider_customDisplayName(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm             = data.keycloak_realm.realm.id
	alias             = "%s"
	authorization_url = "https://example.com/auth"
	token_url         = "https://example.com/token"
	client_id         = "example_id"
	client_secret     = "example_token"

	issuer = "hello"

	display_name = "Example Provider"
}
	`, testAccRealm.Realm, oidcName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOidcIdentityProviderExists("keycloak_oidc_identity_provider.oidc"),
					resource.TestCheckResourceAttr("keycloak_oidc_identity_provider.oidc", "display_name", "Example Provider"),
				),
			},
		},
	})
}

func TestAccKeycloakOidcIdentityProvider_extraConfig(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")
	customConfigValue := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_extra_config(oidcName, "dummyConfig", customConfigValue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOidcIdentityProviderHasCustomConfigValue("keycloak_oidc_identity_provider.oidc", customConfigValue),
				),
			},
		},
	})
}

// ensure that extra_config keys which are covered by top-level attributes are not allowed
func TestAccKeycloakOidcIdentityProvider_extraConfigInvalid(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")
	customConfigValue := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakOidcIdentityProvider_extra_config(oidcName, "syncMode", customConfigValue),
				ExpectError: regexp.MustCompile("extra_config key \"syncMode\" is not allowed"),
			},
		},
	})
}

func TestAccKeycloakOidcIdentityProvider_keyDefaultScopes(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_keyDefaultScopes(oidcName, "openid random"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOidcIdentityProviderExists("keycloak_oidc_identity_provider.oidc"),
					testAccCheckKeycloakOidcIdentityProviderDefaultScopes("keycloak_oidc_identity_provider.oidc", "openid random"),
				),
			},
		},
	})
}

func TestAccKeycloakOidcIdentityProvider_linkOrganization(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")
	organizationName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_linkOrganization(oidcName, organizationName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOidcIdentityProviderExists("keycloak_oidc_identity_provider.oidc"),
					testAccCheckKeycloakIdentityProviderLinkOrganization("keycloak_oidc_identity_provider.oidc"),
				),
			},
		},
	})
}

func TestAccKeycloakOidcIdentityProvider_importLinkedToOrganization(t *testing.T) {
	t.Parallel()
	skipIfVersionIsLessThan(testCtx, t, keycloakClient, keycloak.Version_26_8)

	oidcName := acctest.RandomWithPrefix("tf-acc")
	organizationName := acctest.RandomWithPrefix("tf-acc")
	domainName := acctest.RandomWithPrefix("tf-acc") + ".example.com"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_linkOrganizationDomain(oidcName, organizationName, domainName),
			},
			{
				// Removes the identity provider from the state only, so that the next step imports it.
				Config: testKeycloakOidcIdentityProvider_removedFromState(organizationName, domainName),
			},
			{
				// On Keycloak 26.8 or later an import does not read the organization link.
				Config:             testKeycloakOidcIdentityProvider_linkOrganizationDomain(oidcName, organizationName, domainName),
				ResourceName:       "keycloak_oidc_identity_provider.oidc",
				ImportState:        true,
				ImportStateId:      testAccRealm.Realm + "/" + oidcName,
				ImportStatePersist: true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if organizationId := states[0].Attributes["organization_id"]; organizationId != "" {
						return fmt.Errorf("expected the import to leave organization_id empty, got %s", organizationId)
					}
					return nil
				},
			},
			{
				// The apply after the import keeps the link that already exists.
				Config: testKeycloakOidcIdentityProvider_linkOrganizationDomain(oidcName, organizationName, domainName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakIdentityProviderLinkOrganization("keycloak_oidc_identity_provider.oidc"),
					testAccCheckKeycloakOrganizationHasIdentityProvider("keycloak_organization.org", oidcName, true, "MANAGED"),
					testAccCheckKeycloakOrganizationDomainRoutesTo("keycloak_organization.org", domainName, oidcName, true),
				),
			},
		},
	})
}

func TestAccKeycloakOidcIdentityProvider_organizationRemovedAfterFailedUpdate(t *testing.T) {
	t.Parallel()
	skipIfVersionIsLessThan(testCtx, t, keycloakClient, keycloak.Version_26_8)

	oidcName := acctest.RandomWithPrefix("tf-acc")
	organizationName := acctest.RandomWithPrefix("tf-acc")
	domainName := acctest.RandomWithPrefix("tf-acc") + ".example.com"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_linkOrganizationDomain(oidcName, organizationName, domainName),
				Check:  testAccCheckKeycloakOrganizationHasIdentityProvider("keycloak_organization.org", oidcName, true, "MANAGED"),
			},
			{
				// The update removes organization_id, but Keycloak 26.8 or later refuses org_domain
				// without it, so the link stays.
				Config:      testKeycloakOidcIdentityProvider_organizationDomainWithoutOrganization(oidcName, organizationName, domainName),
				ExpectError: regexp.MustCompile("organization_id is required for organization domain routing"),
			},
			{
				// The link stayed in state, so this update removes it.
				Config: testKeycloakOidcIdentityProvider_unlinkedFromOrganization(oidcName, organizationName, domainName),
				Check:  testAccCheckKeycloakOrganizationHasNoIdentityProvider("keycloak_organization.org", oidcName),
			},
		},
	})
}

func TestAccKeycloakOidcIdentityProvider_createAfterManualDestroy(t *testing.T) {
	t.Parallel()

	var oidc = &keycloak.IdentityProvider{}

	oidcName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_basic(oidcName),
				Check:  testAccCheckKeycloakOidcIdentityProviderFetch("keycloak_oidc_identity_provider.oidc", oidc),
			},
			{
				PreConfig: func() {
					err := keycloakClient.DeleteIdentityProvider(testCtx, oidc.Realm, oidc.Alias)
					if err != nil {
						t.Fatal(err)
					}
				},
				Config: testKeycloakOidcIdentityProvider_basic(oidcName),
				Check:  testAccCheckKeycloakOidcIdentityProviderExists("keycloak_oidc_identity_provider.oidc"),
			},
		},
	})
}

func TestAccKeycloakOidcIdentityProvider_basicUpdateAll(t *testing.T) {
	t.Parallel()

	firstEnabled := randomBool()
	firstHideOnLogin := randomBool()

	firstOidc := &keycloak.IdentityProvider{
		Realm:       testAccRealm.Realm,
		Alias:       acctest.RandString(10),
		Enabled:     firstEnabled,
		HideOnLogin: firstHideOnLogin,
		Config: &keycloak.IdentityProviderConfig{
			AuthorizationUrl: "https://example.com/auth",
			TokenUrl:         "https://example.com/token",
			ClientId:         acctest.RandString(10),
			ClientSecret:     acctest.RandString(10),
			GuiOrder:         strconv.Itoa(acctest.RandIntRange(1, 3)),
			SyncMode:         randomStringInSlice(syncModes),
		},
	}

	secondOidc := &keycloak.IdentityProvider{
		Realm:       testAccRealm.Realm,
		Alias:       acctest.RandString(10),
		Enabled:     !firstEnabled,
		HideOnLogin: !firstHideOnLogin,
		Config: &keycloak.IdentityProviderConfig{
			AuthorizationUrl: "https://example.com/auth",
			TokenUrl:         "https://example.com/token",
			ClientId:         acctest.RandString(10),
			ClientSecret:     acctest.RandString(10),
			GuiOrder:         strconv.Itoa(acctest.RandIntRange(1, 3)),
			SyncMode:         randomStringInSlice(syncModes),
		},
	}

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_basicFromInterface(firstOidc),
				Check:  testAccCheckKeycloakOidcIdentityProviderExists("keycloak_oidc_identity_provider.oidc"),
			},
			{
				Config: testKeycloakOidcIdentityProvider_basicFromInterface(secondOidc),
				Check:  testAccCheckKeycloakOidcIdentityProviderExists("keycloak_oidc_identity_provider.oidc"),
			},
		},
	})
}

func TestAccKeycloakOidcIdentityProvider_clientSecretWriteOnly(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")
	clientSecretWO := acctest.RandomWithPrefix("tf-acc")
	clientSecretWOVersion := "someString"

	// the keycloak client is obfuscating the client_secret value, therefore we can't assert its value
	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				// test CREATION of the client_secret via write-only attribute
				Config: testKeycloakOidcIdentityProvider_clientSecretWriteOnly(oidcName, clientSecretWO, clientSecretWOVersion),
				Check: resource.ComposeTestCheckFunc(
					// assert openid client against the Keycloak's API response (value SHOULD be the new one)
					testAccCheckKeycloakOidcIdentityProviderExists("keycloak_oidc_identity_provider.oidc"),

					// assert openid client against the Terraform state (client_secret value SHOULD NOT be stored in state)
					resource.TestCheckNoResourceAttr("keycloak_oidc_identity_provider.oidc", "client_secret"),
					resource.TestCheckResourceAttr("keycloak_oidc_identity_provider.oidc", "client_secret_wo_version", clientSecretWOVersion),
				),
			},
		},
	})
}

func TestAccKeycloakOidcIdentityProvider_clientSecretMissing(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakOidcIdentityProvider_noClientSecret(oidcName),
				ExpectError: regexp.MustCompile("Missing required argument"),
			},
		},
	})
}

func testAccCheckKeycloakOidcIdentityProviderExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		_, err := getKeycloakOidcIdentityProviderFromState(s, resourceName)
		if err != nil {
			return err
		}

		return nil
	}
}

func testAccCheckKeycloakOidcIdentityProviderFetch(resourceName string, oidc *keycloak.IdentityProvider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		fetchedOidc, err := getKeycloakOidcIdentityProviderFromState(s, resourceName)
		if err != nil {
			return err
		}

		oidc.Alias = fetchedOidc.Alias
		oidc.Realm = fetchedOidc.Realm

		return nil
	}
}

func testAccCheckKeycloakOidcIdentityProviderHasCustomConfigValue(resourceName, customConfigValue string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		fetchedOidc, err := getKeycloakOidcIdentityProviderFromState(s, resourceName)
		if err != nil {
			return err
		}

		if fetchedOidc.Config.ExtraConfig["dummyConfig"].(string) != customConfigValue {
			return fmt.Errorf("expected custom oidc provider to have config with a custom key 'dummyConfig' with a value %s, but value was %s", customConfigValue, fetchedOidc.Config.ExtraConfig["dummyConfig"].(string))
		}

		return nil
	}
}

func testAccCheckKeycloakOidcIdentityProviderDefaultScopes(resourceName, value string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		fetchedOidc, err := getKeycloakOidcIdentityProviderFromState(s, resourceName)
		if err != nil {
			return err
		}

		if fetchedOidc.Config.DefaultScope != value {
			return fmt.Errorf("expected oidc provider to have value %s for key 'defaultScope', but value was %s", value, fetchedOidc.Config.DefaultScope)
		}

		return nil
	}
}

func testAccCheckKeycloakOidcIdentityProviderDestroy() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "keycloak_oidc_identity_provider" {
				continue
			}

			id := rs.Primary.ID
			realm := rs.Primary.Attributes["realm"]

			oidc, _ := keycloakClient.GetIdentityProvider(testCtx, realm, id)
			if oidc != nil {
				return fmt.Errorf("oidc config with id %s still exists", id)
			}
		}

		return nil
	}
}

func getKeycloakOidcIdentityProviderFromState(s *terraform.State, resourceName string) (*keycloak.IdentityProvider, error) {
	rs, ok := s.RootModule().Resources[resourceName]
	if !ok {
		return nil, fmt.Errorf("resource not found: %s", resourceName)
	}

	realm := rs.Primary.Attributes["realm"]
	alias := rs.Primary.Attributes["alias"]

	oidc, err := keycloakClient.GetIdentityProvider(testCtx, realm, alias)
	if err != nil {
		return nil, fmt.Errorf("error getting oidc identity provider config with alias %s: %s", alias, err)
	}

	return oidc, nil
}

func testKeycloakOidcIdentityProvider_basic(oidc string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm             = data.keycloak_realm.realm.id
	alias             = "%s"
	authorization_url = "https://example.com/auth"
	token_url         = "https://example.com/token"
	client_id         = "example_id"
	client_secret     = "example_token"

	issuer = "hello"
}
	`, testAccRealm.Realm, oidc)
}

func testKeycloakOidcIdentityProvider_extra_config(alias, configKey, configValue string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm             = data.keycloak_realm.realm.id
	provider_id       = "oidc"
	alias             = "%s"
	authorization_url = "https://example.com/auth"
	token_url         = "https://example.com/token"
	client_id         = "example_id"
	client_secret     = "example_token"
	extra_config      = {
		%s = "%s"
	}
}
	`, testAccRealm.Realm, alias, configKey, configValue)
}

func testKeycloakOidcIdentityProvider_keyDefaultScopes(alias, value string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm             = data.keycloak_realm.realm.id
	provider_id       = "oidc"
	alias             = "%s"
	authorization_url = "https://example.com/auth"
	token_url         = "https://example.com/token"
	client_id         = "example_id"
	client_secret     = "example_token"
	default_scopes    = "%s"
}
	`, testAccRealm.Realm, alias, value)
}

func testKeycloakOidcIdentityProvider_basicFromInterface(oidc *keycloak.IdentityProvider) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm              = data.keycloak_realm.realm.id
	alias              = "%s"
	enabled            = %t
	authorization_url  = "%s"
	token_url          = "%s"
	client_id          = "%s"
	client_secret      = "%s"
	gui_order          = %s
	sync_mode          = "%s"
    hide_on_login_page = %t
}
	`, testAccRealm.Realm, oidc.Alias, oidc.Enabled, oidc.Config.AuthorizationUrl, oidc.Config.TokenUrl, oidc.Config.ClientId, oidc.Config.ClientSecret, oidc.Config.GuiOrder, oidc.Config.SyncMode, oidc.HideOnLogin)
}

func testKeycloakOidcIdentityProvider_linkOrganization(oidc, organizationName string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_organization" "org" {
	realm   = data.keycloak_realm.realm.id
	name    = "%s"
	enabled = true

	domain {
		name     = "example.com"
		verified = true
 	}
}
resource "keycloak_oidc_identity_provider" "oidc" {
	realm             = data.keycloak_realm.realm.id
	alias             = "%s"
	authorization_url = "https://example.com/auth"
	token_url         = "https://example.com/token"
	client_id         = "example_id"
	client_secret     = "example_token"

	issuer = "hello"

	organization_id 				= keycloak_organization.org.id
	org_domain 						= "example.com"
	org_redirect_mode_email_matches = true
}
	`, testAccRealm.Realm, organizationName, oidc)
}

func testKeycloakOidcIdentityProvider_linkOrganizationDomain(oidc, organizationName, domainName string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_organization" "org" {
	realm = data.keycloak_realm.realm.id
	name  = "%s"

	domain {
		name = "%s"
	}
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm             = data.keycloak_realm.realm.id
	alias             = "%s"
	authorization_url = "https://example.com/auth"
	token_url         = "https://example.com/token"
	client_id         = "example_id"
	client_secret     = "example_token"

	organization_id                 = keycloak_organization.org.id
	org_domain                      = "%s"
	org_redirect_mode_email_matches = true
}
	`, testAccRealm.Realm, organizationName, domainName, oidc, domainName)
}

func testKeycloakOidcIdentityProvider_organizationDomainWithoutOrganization(oidc, organizationName, domainName string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_organization" "org" {
	realm = data.keycloak_realm.realm.id
	name  = "%s"

	domain {
		name = "%s"
	}
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm             = data.keycloak_realm.realm.id
	alias             = "%s"
	authorization_url = "https://example.com/auth"
	token_url         = "https://example.com/token"
	client_id         = "example_id"
	client_secret     = "example_token"

	org_domain = "%s"
}
	`, testAccRealm.Realm, organizationName, domainName, oidc, domainName)
}

func testKeycloakOidcIdentityProvider_unlinkedFromOrganization(oidc, organizationName, domainName string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_organization" "org" {
	realm = data.keycloak_realm.realm.id
	name  = "%s"

	domain {
		name = "%s"
	}
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm             = data.keycloak_realm.realm.id
	alias             = "%s"
	authorization_url = "https://example.com/auth"
	token_url         = "https://example.com/token"
	client_id         = "example_id"
	client_secret     = "example_token"
}
	`, testAccRealm.Realm, organizationName, domainName, oidc)
}

func testKeycloakOidcIdentityProvider_removedFromState(organizationName, domainName string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_organization" "org" {
	realm = data.keycloak_realm.realm.id
	name  = "%s"

	domain {
		name = "%s"
	}
}

removed {
	from = keycloak_oidc_identity_provider.oidc

	lifecycle {
		destroy = false
	}
}
	`, testAccRealm.Realm, organizationName, domainName)
}

func TestAccKeycloakOidcIdentityProvider_clientSecretWriteOnlyFromComputedValue(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_clientSecretWriteOnlyFromComputedValue(oidcName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOidcIdentityProviderExists("keycloak_oidc_identity_provider.oidc"),
					resource.TestCheckNoResourceAttr("keycloak_oidc_identity_provider.oidc", "client_secret"),
				),
			},
		},
	})
}

func testKeycloakOidcIdentityProvider_clientSecretWriteOnlyFromComputedValue(oidc string) string {
	// 'client_secret_wo_version' is always "version1"
	// we are making it conditional to make the value unknown during the validation
	// which is the same situation as when the value is not hardcoded, but comes from other module
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "secret_source" {
	realm_id    = data.keycloak_realm.realm.id
	client_id   = "%s-secret-source"
	access_type = "CONFIDENTIAL"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm                    = data.keycloak_realm.realm.id
	alias                    = "%s"
	authorization_url        = "https://example.com/auth"
	token_url                = "https://example.com/token"
	client_id                = "example_id"
	client_secret_wo         = keycloak_openid_client.secret_source.client_secret
	client_secret_wo_version = keycloak_openid_client.secret_source.id != "" ? "version1" : "version0"
}
	`, testAccRealm.Realm, oidc, oidc)
}

func testKeycloakOidcIdentityProvider_clientSecretWriteOnly(oidc, clientSecretWriteOnly string, clientSecretWriteOnlyVersion string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm             		 = data.keycloak_realm.realm.id
	alias             		 = "%s"
	authorization_url 		 = "https://example.com/auth"
	token_url         		 = "https://example.com/token"
	client_id         		 = "example_id"
	client_secret_wo         = "%s"
	client_secret_wo_version = "%s"

	issuer = "hello"
}
	`, testAccRealm.Realm, oidc, clientSecretWriteOnly, clientSecretWriteOnlyVersion)
}

// TestAccKeycloakOidcIdentityProvider_clientSecretWriteOnlyNotClearedOnUpdate covers the bug
// where updating any attribute without changing client_secret_wo_version would send an explicit
// empty clientSecret to Keycloak, clearing the configured secret (#1576).
func TestAccKeycloakOidcIdentityProvider_clientSecretWriteOnlyNotClearedOnUpdate(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")
	clientSecretWO := acctest.RandomWithPrefix("tf-acc")
	clientSecretWOVersion := 1

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_clientSecretWriteOnlyWithBackchannel(oidcName, clientSecretWO, clientSecretWOVersion, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOidcIdentityProviderExists("keycloak_oidc_identity_provider.oidc"),
					testAccCheckKeycloakOidcIdentityProviderClientSecretSet("keycloak_oidc_identity_provider.oidc"),
					resource.TestCheckResourceAttr("keycloak_oidc_identity_provider.oidc", "client_secret_wo_version", strconv.Itoa(clientSecretWOVersion)),
				),
			},
			{
				// change unrelated field, version unchanged — secret must not be cleared
				Config: testKeycloakOidcIdentityProvider_clientSecretWriteOnlyWithBackchannel(oidcName, clientSecretWO, clientSecretWOVersion, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOidcIdentityProviderExists("keycloak_oidc_identity_provider.oidc"),
					testAccCheckKeycloakOidcIdentityProviderClientSecretSet("keycloak_oidc_identity_provider.oidc"),
					resource.TestCheckResourceAttr("keycloak_oidc_identity_provider.oidc", "client_secret_wo_version", strconv.Itoa(clientSecretWOVersion)),
				),
			},
			{
				// no perpetual diff after update
				Config:   testKeycloakOidcIdentityProvider_clientSecretWriteOnlyWithBackchannel(oidcName, clientSecretWO, clientSecretWOVersion, true),
				PlanOnly: true,
			},
		},
	})
}

func testAccCheckKeycloakOidcIdentityProviderClientSecretSet(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		idp, err := getKeycloakOidcIdentityProviderFromState(s, resourceName)
		if err != nil {
			return err
		}
		if idp.Config.ClientSecret == "" {
			return fmt.Errorf("expected client secret to be set on identity provider %s, but it was empty", idp.Alias)
		}
		return nil
	}
}

func testKeycloakOidcIdentityProvider_noClientSecret(oidc string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm             = data.keycloak_realm.realm.id
	alias             = "%s"
	authorization_url = "https://example.com/auth"
	token_url         = "https://example.com/token"
	client_id         = "example_id"

	issuer = "hello"
}
	`, testAccRealm.Realm, oidc)
}

func testKeycloakOidcIdentityProvider_clientSecretWriteOnlyWithBackchannel(oidc, clientSecretWriteOnly string, clientSecretWriteOnlyVersion int, backchannelSupported bool) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm             		 = data.keycloak_realm.realm.id
	alias             		 = "%s"
	authorization_url 		 = "https://example.com/auth"
	token_url         		 = "https://example.com/token"
	client_id         		 = "example_id"
	client_secret_wo         = "%s"
	client_secret_wo_version = %d

	backchannel_supported = %t
}
	`, testAccRealm.Realm, oidc, clientSecretWriteOnly, clientSecretWriteOnlyVersion, backchannelSupported)
}

func testAccCheckKeycloakIdentityProviderLinkOrganization(
	resourceName string,
) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		expectedOrganization := rs.Primary.Attributes["organization_id"]
		if expectedOrganization == "" {
			return fmt.Errorf(
				"resource %s has no organization_id in state",
				resourceName,
			)
		}

		idp, err := keycloakClient.GetIdentityProviderForOrganization(
			testCtx,
			rs.Primary.Attributes["realm"],
			rs.Primary.Attributes["alias"],
			expectedOrganization,
			rs.Primary.Attributes["org_domain"],
		)
		if err != nil {
			return err
		}

		if idp.OrganizationId != expectedOrganization {
			return fmt.Errorf(
				"expected identity provider %q to be linked to organization %q, got %q",
				idp.Alias,
				expectedOrganization,
				idp.OrganizationId,
			)
		}

		return nil
	}
}

func TestAccKeycloakOidcIdentityProvider_urlsMissing(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakOidcIdentityProvider_providerIdWithoutUrls(oidcName, "oidc"),
				ExpectError: regexp.MustCompile(`"authorization_url" is required when provider_id is "oidc"`),
			},
			{
				Config:      testKeycloakOidcIdentityProvider_providerIdWithoutUrls(oidcName, "keycloak-oidc"),
				ExpectError: regexp.MustCompile(`"token_url" is required when provider_id is "keycloak-oidc"`),
			},
		},
	})
}

// A provider id other than oidc and keycloak-oidc, such as a social provider or an identity
// provider from an extension, may determine its endpoints on its own.
func TestAccKeycloakOidcIdentityProvider_providerIdWithoutUrls(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_providerIdWithUrls(oidcName, "github"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOidcIdentityProviderUrls("keycloak_oidc_identity_provider.oidc", "https://example.com/auth", "https://example.com/token"),
					resource.TestCheckResourceAttr("keycloak_oidc_identity_provider.oidc", "authorization_url", "https://example.com/auth"),
					resource.TestCheckResourceAttr("keycloak_oidc_identity_provider.oidc", "token_url", "https://example.com/token"),
				),
			},
			{
				// removing the urls removes them in Keycloak
				Config: testKeycloakOidcIdentityProvider_providerIdWithoutUrls(oidcName, "github"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOidcIdentityProviderUrls("keycloak_oidc_identity_provider.oidc", "", ""),
					resource.TestCheckResourceAttr("keycloak_oidc_identity_provider.oidc", "authorization_url", ""),
					resource.TestCheckResourceAttr("keycloak_oidc_identity_provider.oidc", "token_url", ""),
				),
			},
		},
	})
}

func TestAccKeycloakOidcIdentityProvider_providerIdWithoutUrlsCreate(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_providerIdWithoutUrls(oidcName, "github"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOidcIdentityProviderUrls("keycloak_oidc_identity_provider.oidc", "", ""),
					resource.TestCheckResourceAttr("keycloak_oidc_identity_provider.oidc", "provider_id", "github"),
				),
			},
		},
	})
}

// Keycloak reports the provider type of an existing identity provider, so an import must keep it.
func TestAccKeycloakOidcIdentityProvider_importKeepsProviderId(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")
	resourceName := "keycloak_oidc_identity_provider.oidc"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_providerIdWithoutUrls(oidcName, "github"),
			},
			{
				ResourceName: resourceName,
				ImportState:  true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("expected 1 imported state, got %d", len(states))
					}
					if got := states[0].Attributes["provider_id"]; got != "github" {
						return fmt.Errorf("expected imported provider_id %q, got %q", "github", got)
					}
					return nil
				},
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[resourceName]
					if !ok {
						return "", fmt.Errorf("resource not found: %s", resourceName)
					}
					return rs.Primary.Attributes["realm"] + "/" + rs.Primary.Attributes["alias"], nil
				},
			},
		},
	})
}

// The urls may only be known during apply, so they must not be reported as missing during plan (cf. #1604).
func TestAccKeycloakOidcIdentityProvider_urlsFromComputedValue(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_urlsFromComputedValue(oidcName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr("keycloak_oidc_identity_provider.oidc", "authorization_url", regexp.MustCompile(`^https://example\.com/.+/auth$`)),
					resource.TestMatchResourceAttr("keycloak_oidc_identity_provider.oidc", "token_url", regexp.MustCompile(`^https://example\.com/.+/token$`)),
				),
			},
		},
	})
}

func testAccCheckKeycloakOidcIdentityProviderUrls(resourceName, authorizationUrl, tokenUrl string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		idp, err := getKeycloakOidcIdentityProviderFromState(s, resourceName)
		if err != nil {
			return err
		}
		if idp.Config.AuthorizationUrl != authorizationUrl {
			return fmt.Errorf("expected authorization url %q, got %q", authorizationUrl, idp.Config.AuthorizationUrl)
		}
		if idp.Config.TokenUrl != tokenUrl {
			return fmt.Errorf("expected token url %q, got %q", tokenUrl, idp.Config.TokenUrl)
		}
		return nil
	}
}

func testKeycloakOidcIdentityProvider_providerIdWithUrls(oidc, providerId string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm             = data.keycloak_realm.realm.id
	alias             = "%s"
	provider_id       = "%s"
	authorization_url = "https://example.com/auth"
	token_url         = "https://example.com/token"
	client_id         = "example_id"
	client_secret     = "example_token"
}
	`, testAccRealm.Realm, oidc, providerId)
}

func testKeycloakOidcIdentityProvider_providerIdWithoutUrls(oidc, providerId string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm         = data.keycloak_realm.realm.id
	alias         = "%s"
	provider_id   = "%s"
	client_id     = "example_id"
	client_secret = "example_token"
}
	`, testAccRealm.Realm, oidc, providerId)
}

func testKeycloakOidcIdentityProvider_urlsFromComputedValue(oidc string) string {
	// the id of the client is unknown during plan
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "url_source" {
	realm_id    = data.keycloak_realm.realm.id
	client_id   = "%s-url-source"
	access_type = "PUBLIC"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm             = data.keycloak_realm.realm.id
	alias             = "%s"
	authorization_url = "https://example.com/${keycloak_openid_client.url_source.id}/auth"
	token_url         = "https://example.com/${keycloak_openid_client.url_source.id}/token"
	client_id         = "example_id"
	client_secret     = "example_token"
}
	`, testAccRealm.Realm, oidc, oidc)
}

func TestAccKeycloakOidcIdentityProvider_allowAdminRoleMapping(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")
	resourceName := "keycloak_oidc_identity_provider.oidc"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_allowAdminRoleMapping(oidcName, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "allow_admin_role_mapping", "true"),
					testAccCheckKeycloakOidcIdentityProviderAllowAdminRoleMapping(resourceName, true),
				),
			},
			{
				Config: testKeycloakOidcIdentityProvider_allowAdminRoleMapping(oidcName, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "allow_admin_role_mapping", "false"),
					testAccCheckKeycloakOidcIdentityProviderAllowAdminRoleMapping(resourceName, false),
				),
			},
		},
	})
}

// a mapper that grants an admin role is rejected by Keycloak 26.8+ unless the identity provider allows it
func TestAccKeycloakOidcIdentityProvider_allowAdminRoleMappingWithHardcodedRoleMapper(t *testing.T) {
	t.Parallel()

	oidcName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOidcIdentityProviderDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOidcIdentityProvider_allowAdminRoleMappingWithMapper(oidcName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOidcIdentityProviderAllowAdminRoleMapping("keycloak_oidc_identity_provider.oidc", true),
					resource.TestCheckResourceAttr("keycloak_hardcoded_role_identity_provider_mapper.admin_role", "role", "realm-management.view-users"),
				),
			},
		},
	})
}

func testAccCheckKeycloakOidcIdentityProviderAllowAdminRoleMapping(resourceName string, expected bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		fetchedOidc, err := getKeycloakOidcIdentityProviderFromState(s, resourceName)
		if err != nil {
			return err
		}

		if bool(fetchedOidc.Config.AllowAdminRoleMapping) != expected {
			return fmt.Errorf("expected oidc provider to have allowAdminRoleMapping %t, but got %t", expected, bool(fetchedOidc.Config.AllowAdminRoleMapping))
		}

		return nil
	}
}

func testKeycloakOidcIdentityProvider_allowAdminRoleMapping(alias string, allow bool) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm                    = data.keycloak_realm.realm.id
	alias                    = "%s"
	authorization_url        = "https://example.com/auth"
	token_url                = "https://example.com/token"
	client_id                = "example_id"
	client_secret            = "example_token"
	allow_admin_role_mapping = %t
}
	`, testAccRealm.Realm, alias, allow)
}

func testKeycloakOidcIdentityProvider_allowAdminRoleMappingWithMapper(alias string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_oidc_identity_provider" "oidc" {
	realm                    = data.keycloak_realm.realm.id
	alias                    = "%s"
	authorization_url        = "https://example.com/auth"
	token_url                = "https://example.com/token"
	client_id                = "example_id"
	client_secret            = "example_token"
	allow_admin_role_mapping = true
}

resource "keycloak_hardcoded_role_identity_provider_mapper" "admin_role" {
	realm                   = data.keycloak_realm.realm.id
	name                    = "admin-role"
	identity_provider_alias = keycloak_oidc_identity_provider.oidc.alias
	role                    = "realm-management.view-users"
}
	`, testAccRealm.Realm, alias)
}
