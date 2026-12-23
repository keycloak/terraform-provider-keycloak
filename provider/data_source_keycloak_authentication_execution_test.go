package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

func TestAccKeycloakDataSourceAuthenticationExecution_basic(t *testing.T) {
	t.Parallel()

	parentFlowAlias := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakAuthenticationExecutionConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testDataSourceKeycloakAuthenticationExecution_basic(parentFlowAlias, nil),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakAuthenticationExecutionExists("keycloak_authentication_execution.execution"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "id", "data.keycloak_authentication_execution.execution", "id"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "realm_id", "data.keycloak_authentication_execution.execution", "realm_id"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "parent_flow_alias", "data.keycloak_authentication_execution.execution", "parent_flow_alias"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "authenticator", "data.keycloak_authentication_execution.execution", "provider_id"),
					testAccCheckDataKeycloakAuthenticationExecution("data.keycloak_authentication_execution.execution"),
				),
			},
		},
	})
}

func TestAccKeycloakDataSourceAuthenticationExecution_errorNoExecutions(t *testing.T) {
	t.Parallel()
	parentFlowAlias := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakAuthenticationExecutionConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config:      testDataSourceKeycloakAuthenticationExecution_errorNoExecutions(parentFlowAlias),
				ExpectError: regexp.MustCompile("no authentication executions found for parent flow alias .*"),
			},
		},
	})
}

func TestAccKeycloakDataSourceAuthenticationExecution_errorWrongProviderId(t *testing.T) {
	t.Parallel()
	parentFlowAlias := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakAuthenticationExecutionConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config:      testDataSourceKeycloakAuthenticationExecution_errorWrongProviderId(parentFlowAlias, acctest.RandString(10)),
				ExpectError: regexp.MustCompile("no authentication execution under parent flow alias .* with provider id .* found"),
			},
		},
	})
}

func TestAccKeycloakDataSourceAuthenticationExecution_basicWithPriority(t *testing.T) {
	t.Parallel()

	parentFlowAlias := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakAuthenticationExecutionConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testDataSourceKeycloakAuthenticationExecution_basic(parentFlowAlias, nil),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakAuthenticationExecutionExists("keycloak_authentication_execution.execution"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "id", "data.keycloak_authentication_execution.execution", "id"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "realm_id", "data.keycloak_authentication_execution.execution", "realm_id"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "priority", "data.keycloak_authentication_execution.execution", "priority"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "parent_flow_alias", "data.keycloak_authentication_execution.execution", "parent_flow_alias"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "authenticator", "data.keycloak_authentication_execution.execution", "provider_id"),
					testAccCheckDataKeycloakAuthenticationExecution("data.keycloak_authentication_execution.execution"),
				),
			},
			{
				Config: testDataSourceKeycloakAuthenticationExecution_basic(parentFlowAlias, intPointer(10)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakAuthenticationExecutionExists("keycloak_authentication_execution.execution"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "id", "data.keycloak_authentication_execution.execution", "id"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "realm_id", "data.keycloak_authentication_execution.execution", "realm_id"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "priority", "data.keycloak_authentication_execution.execution", "priority"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "parent_flow_alias", "data.keycloak_authentication_execution.execution", "parent_flow_alias"),
					resource.TestCheckResourceAttrPair("keycloak_authentication_execution.execution", "authenticator", "data.keycloak_authentication_execution.execution", "provider_id"),
					testAccCheckDataKeycloakAuthenticationExecution("data.keycloak_authentication_execution.execution"),
				),
			},
		},
	})
}

func TestAccKeycloakDataSourceAuthenticationExecution_directParentFlowAlias(t *testing.T) {
	t.Parallel()

	parentFlowAlias := acctest.RandomWithPrefix("tf-acc")
	subFlowAlias := acctest.RandomWithPrefix("tf-acc")
	otpSubFlow := testAccBuiltInOtpSubFlow(t)

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakAuthenticationFlowDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testDataSourceKeycloakAuthenticationExecution_directParentFlowAlias(parentFlowAlias, subFlowAlias),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.keycloak_authentication_execution.direct", "direct_parent_flow_alias", parentFlowAlias),
					resource.TestCheckResourceAttr("data.keycloak_authentication_execution.nested", "direct_parent_flow_alias", subFlowAlias),
					resource.TestCheckResourceAttr("data.keycloak_authentication_execution.nested", "parent_flow_alias", parentFlowAlias),
					resource.TestCheckResourceAttr("data.keycloak_authentication_execution.browser_otp", "direct_parent_flow_alias", "Browser - "+otpSubFlow),
					resource.TestCheckResourceAttr("data.keycloak_authentication_execution.first_broker_login_otp", "direct_parent_flow_alias", "First broker login - "+otpSubFlow),
				),
			},
		},
	})
}

// adds an execution to a subflow of a copied flow, without knowing the alias of the subflow
func TestAccKeycloakDataSourceAuthenticationExecution_directParentFlowAliasInCopiedFlow(t *testing.T) {
	t.Parallel()

	flowAlias := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakAuthenticationFlowDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testDataSourceKeycloakAuthenticationExecution_directParentFlowAliasInCopiedFlow(flowAlias),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.keycloak_authentication_execution.otp_form", "direct_parent_flow_alias", flowAlias+" Browser - "+testAccBuiltInOtpSubFlow(t)),
					// the added execution is found in the same subflow
					resource.TestCheckResourceAttrPair("data.keycloak_authentication_execution.passkey", "id", "keycloak_authentication_execution.passkey", "id"),
					resource.TestCheckResourceAttrPair("data.keycloak_authentication_execution.passkey", "direct_parent_flow_alias", "data.keycloak_authentication_execution.otp_form", "direct_parent_flow_alias"),
				),
			},
		},
	})
}

// the end of the alias of the built-in subflows with the OTP form, which Keycloak 26.3 renamed for new realms
func testAccBuiltInOtpSubFlow(t *testing.T) string {
	testAccPreCheck(t)

	renamed, err := keycloakClient.VersionIsGreaterThanOrEqualTo(testCtx, keycloak.Version_26_3)
	if err != nil {
		t.Fatal(err)
	}
	if renamed {
		return "Conditional 2FA"
	}
	return "Conditional OTP"
}

func testAccCheckDataKeycloakAuthenticationExecution(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		id := rs.Primary.ID
		realmID := rs.Primary.Attributes["realm_id"]
		parentFlowAlias := rs.Primary.Attributes["parent_flow_alias"]
		providerID := rs.Primary.Attributes["provider_id"]

		authenticationExecutionInfo, err := keycloakClient.GetAuthenticationExecutionInfoFromProviderId(testCtx, realmID, parentFlowAlias, providerID)
		if err != nil {
			return err
		}

		if authenticationExecutionInfo.Id != id {
			return fmt.Errorf("expected authenticationExecutionInfo with ID %s but got %s", id, authenticationExecutionInfo.Id)
		}

		return nil
	}
}

func testDataSourceKeycloakAuthenticationExecution_basic(parentFlowAlias string, priority *int) string {
	priorityAttr := ""
	if priority != nil {
		priorityAttr = fmt.Sprintf(`priority = %d`, *priority)
	}

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_authentication_flow" "flow" {
	realm_id = data.keycloak_realm.realm.id
	alias    = "%s"
}

resource "keycloak_authentication_execution" "execution" {
	realm_id          = data.keycloak_realm.realm.id
	parent_flow_alias = keycloak_authentication_flow.flow.alias
	authenticator     = "identity-provider-redirector"
	requirement       = "REQUIRED"
    %s
}

data "keycloak_authentication_execution" "execution" {
	realm_id 			= data.keycloak_realm.realm.id
	parent_flow_alias   = keycloak_authentication_flow.flow.alias
	provider_id     	= "identity-provider-redirector"

	depends_on = [
		keycloak_authentication_execution.execution,
	]
}
	`, testAccRealm.Realm, parentFlowAlias, priorityAttr)
}

func testDataSourceKeycloakAuthenticationExecution_errorNoExecutions(parentFlowAlias string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_authentication_flow" "flow" {
	realm_id = data.keycloak_realm.realm.id
	alias    = "%s"
}

data "keycloak_authentication_execution" "execution" {
	realm_id 			= data.keycloak_realm.realm.id
	parent_flow_alias   = keycloak_authentication_flow.flow.alias
	provider_id     	= "foo"

	depends_on = [
		keycloak_authentication_flow.flow,
	]
}
	`, testAccRealm.Realm, parentFlowAlias)
}

func testDataSourceKeycloakAuthenticationExecution_errorWrongProviderId(parentFlowAlias, providerId string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_authentication_flow" "flow" {
	realm_id = data.keycloak_realm.realm.id
	alias    = "%s"
}

resource "keycloak_authentication_execution" "execution" {
	realm_id          = data.keycloak_realm.realm.id
	parent_flow_alias = keycloak_authentication_flow.flow.alias
	authenticator     = "identity-provider-redirector"
	requirement       = "REQUIRED"
}

data "keycloak_authentication_execution" "execution" {
	realm_id 			= data.keycloak_realm.realm.id
	parent_flow_alias   = keycloak_authentication_flow.flow.alias
	provider_id     	= "%s"

	depends_on = [
		keycloak_authentication_execution.execution,
	]
}
	`, testAccRealm.Id, parentFlowAlias, providerId)
}

func testDataSourceKeycloakAuthenticationExecution_directParentFlowAlias(parentFlowAlias, subFlowAlias string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_authentication_flow" "flow" {
	realm_id = data.keycloak_realm.realm.id
	alias    = "%s"
}

resource "keycloak_authentication_execution" "direct" {
	realm_id          = data.keycloak_realm.realm.id
	parent_flow_alias = keycloak_authentication_flow.flow.alias
	authenticator     = "auth-cookie"
	requirement       = "ALTERNATIVE"
}

resource "keycloak_authentication_subflow" "subflow" {
	realm_id          = data.keycloak_realm.realm.id
	parent_flow_alias = keycloak_authentication_flow.flow.alias
	alias             = "%s"
	requirement       = "ALTERNATIVE"
}

resource "keycloak_authentication_execution" "nested" {
	realm_id          = data.keycloak_realm.realm.id
	parent_flow_alias = keycloak_authentication_subflow.subflow.alias
	authenticator     = "auth-username-password-form"
	requirement       = "REQUIRED"
}

data "keycloak_authentication_execution" "direct" {
	realm_id          = data.keycloak_realm.realm.id
	parent_flow_alias = keycloak_authentication_flow.flow.alias
	provider_id       = keycloak_authentication_execution.direct.authenticator
}

data "keycloak_authentication_execution" "nested" {
	realm_id          = data.keycloak_realm.realm.id
	parent_flow_alias = keycloak_authentication_flow.flow.alias
	provider_id       = keycloak_authentication_execution.nested.authenticator
}

data "keycloak_authentication_execution" "browser_otp" {
	realm_id          = data.keycloak_realm.realm.id
	parent_flow_alias = "browser"
	provider_id       = "auth-otp-form"
}

data "keycloak_authentication_execution" "first_broker_login_otp" {
	realm_id          = data.keycloak_realm.realm.id
	parent_flow_alias = "first broker login"
	provider_id       = "auth-otp-form"
}
	`, testAccRealm.Realm, parentFlowAlias, subFlowAlias)
}

func testDataSourceKeycloakAuthenticationExecution_directParentFlowAliasInCopiedFlow(flowAlias string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_authentication_flow" "browser" {
	realm_id  = data.keycloak_realm.realm.id
	alias     = "%s"
	copy_from = "browser"
}

data "keycloak_authentication_execution" "otp_form" {
	realm_id          = data.keycloak_realm.realm.id
	parent_flow_alias = keycloak_authentication_flow.browser.alias
	provider_id       = "auth-otp-form"
}

resource "keycloak_authentication_execution" "passkey" {
	realm_id          = data.keycloak_realm.realm.id
	parent_flow_alias = data.keycloak_authentication_execution.otp_form.direct_parent_flow_alias
	authenticator     = "webauthn-authenticator-passwordless"
	requirement       = "ALTERNATIVE"
}

data "keycloak_authentication_execution" "passkey" {
	realm_id          = data.keycloak_realm.realm.id
	parent_flow_alias = keycloak_authentication_flow.browser.alias
	provider_id       = keycloak_authentication_execution.passkey.authenticator
}
	`, testAccRealm.Realm, flowAlias)
}
