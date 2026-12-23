package provider

import (
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

const testExecutionRequirementResource = "keycloak_authentication_execution_requirement.requirement"

func TestAccKeycloakAuthenticationExecutionRequirement_builtInSubFlow(t *testing.T) {
	t.Parallel()

	testAccKeycloakAuthenticationExecutionRequirementBuiltIn(t, "browser", "forms", "subflow_alias", testAccBrowser2FASubFlowAlias(t), "REQUIRED", "DISABLED")
}

func TestAccKeycloakAuthenticationExecutionRequirement_builtInExecution(t *testing.T) {
	t.Parallel()

	testAccKeycloakAuthenticationExecutionRequirementBuiltIn(t, "browser", testAccBrowser2FASubFlowAlias(t), "authenticator", "auth-otp-form", "DISABLED", "REQUIRED")
}

// https://github.com/keycloak/terraform-provider-keycloak/issues/1078
func TestAccKeycloakAuthenticationExecutionRequirement_builtInFormAction(t *testing.T) {
	t.Parallel()

	testAccKeycloakAuthenticationExecutionRequirementBuiltIn(t, "registration", "registration form", "authenticator", "registration-password-action", "DISABLED", "REQUIRED")
}

// Creates, imports, updates and destroys the requirement of an execution or subflow in a built-in flow of a new realm. Nothing but that
// requirement may change in the flow, and destroying the resource must leave the flow as Keycloak created it.
func testAccKeycloakAuthenticationExecutionRequirementBuiltIn(t *testing.T, topLevelFlowAlias, parentFlowAlias, nameAttribute, name, requirement, updatedRequirement string) {
	realmName := acctest.RandomWithPrefix("tf-acc")
	config := func(requirement string) string {
		return testKeycloakAuthenticationExecutionRequirement(realmName, parentFlowAlias, nameAttribute, name, requirement)
	}

	var originalExecutions keycloak.AuthenticationExecutionList
	var originalRequirement string

	checkFlow := func(requirement *string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			return testAccCheckBuiltInFlowOnlyChangedRequirement(realmName, topLevelFlowAlias, originalExecutions, nameAttribute, name, *requirement)
		}
	}
	importIdType := map[string]string{"subflow_alias": "subflow", "authenticator": "execution"}[nameAttribute]

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRealmDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakAuthenticationExecutionRequirement_realm(realmName),
				Check: func(s *terraform.State) error {
					var err error
					originalExecutions, err = keycloakClient.ListAuthenticationExecutions(testCtx, realmName, topLevelFlowAlias)
					if err != nil {
						return err
					}
					for _, execution := range originalExecutions {
						if testAccIsExecutionNamed(execution, nameAttribute, name) {
							originalRequirement = execution.Requirement
						}
					}
					if originalRequirement == "" || originalRequirement == requirement {
						return fmt.Errorf("%s %s has requirement %q, which this test can't use", nameAttribute, name, originalRequirement)
					}
					return nil
				},
			},
			{
				Config: config(requirement),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testExecutionRequirementResource, "requirement", requirement),
					resource.TestCheckResourceAttrPtr(testExecutionRequirementResource, "original_requirement", &originalRequirement),
					checkFlow(&requirement),
				),
			},
			{
				Config:   config(requirement),
				PlanOnly: true,
			},
			{
				ResourceName:      testExecutionRequirementResource,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateId:     fmt.Sprintf("%s/%s/%s/%s", realmName, parentFlowAlias, importIdType, name),
				// after an import, this is the requirement found by the import
				ImportStateVerifyIgnore: []string{"original_requirement"},
			},
			{
				Config: config(updatedRequirement),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testExecutionRequirementResource, "requirement", updatedRequirement),
					resource.TestCheckResourceAttrPtr(testExecutionRequirementResource, "original_requirement", &originalRequirement),
					checkFlow(&updatedRequirement),
				),
			},
			{
				Config: testKeycloakAuthenticationExecutionRequirement_realm(realmName),
				Check:  checkFlow(&originalRequirement),
			},
		},
	})
}

// The example of the documentation: a user without OTP can log in, must set up OTP while it is enforced, and can log in again afterwards.
func TestAccKeycloakAuthenticationExecutionRequirement_enforceOtp(t *testing.T) {
	t.Parallel()

	realmName := acctest.RandomWithPrefix("tf-acc")
	browser2FASubFlowAlias := testAccBrowser2FASubFlowAlias(t)

	loggedIn := regexp.MustCompile(`^https://example\.com/callback\?.*code=`)
	mustSetUpOtp := regexp.MustCompile(`/login-actions/required-action\?.*execution=CONFIGURE_TOTP`)

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRealmDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakAuthenticationExecutionRequirement_login(realmName),
				Check:  testAccCheckBrowserLoginRedirectsTo(realmName, loggedIn),
			},
			{
				Config: testKeycloakAuthenticationExecutionRequirement_login(realmName) + fmt.Sprintf(`
resource "keycloak_authentication_execution_requirement" "otp_form" {
	realm_id          = keycloak_realm.realm.id
	parent_flow_alias = "%[1]s"
	authenticator     = "auth-otp-form"
	requirement       = "REQUIRED"
}

resource "keycloak_authentication_execution_requirement" "browser_2fa" {
	realm_id          = keycloak_realm.realm.id
	parent_flow_alias = "forms"
	subflow_alias     = "%[1]s"
	requirement       = "REQUIRED"

	depends_on = [keycloak_authentication_execution_requirement.otp_form]
}
`, browser2FASubFlowAlias),
				Check: testAccCheckBrowserLoginRedirectsTo(realmName, mustSetUpOtp),
			},
			{
				Config: testKeycloakAuthenticationExecutionRequirement_login(realmName),
				Check:  testAccCheckBrowserLoginRedirectsTo(realmName, loggedIn),
			},
		},
	})
}

func TestAccKeycloakAuthenticationExecutionRequirement_revertsManualChange(t *testing.T) {
	t.Parallel()

	realmName := acctest.RandomWithPrefix("tf-acc")
	config := testKeycloakAuthenticationExecutionRequirement(realmName, "browser", "authenticator", "auth-spnego", "ALTERNATIVE")
	checkRequirement := func(requirement string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			execution, err := keycloakClient.GetAuthenticationExecutionInfoFromAuthenticator(testCtx, realmName, "browser", "auth-spnego")
			if err != nil {
				return err
			}
			if execution.Requirement != requirement {
				return fmt.Errorf("expected requirement %s, got %s", requirement, execution.Requirement)
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRealmDestroy(),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check:  checkRequirement("ALTERNATIVE"),
			},
			{
				PreConfig: func() {
					execution, err := keycloakClient.GetAuthenticationExecutionInfoFromAuthenticator(testCtx, realmName, "browser", "auth-spnego")
					if err != nil {
						t.Fatal(err)
					}
					if err := keycloakClient.UpdateAuthenticationExecutionInfoRequirement(testCtx, execution, "REQUIRED"); err != nil {
						t.Fatal(err)
					}
				},
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					checkRequirement("ALTERNATIVE"),
					resource.TestCheckResourceAttr(testExecutionRequirementResource, "original_requirement", "DISABLED"),
				),
			},
		},
	})
}

func TestAccKeycloakAuthenticationExecutionRequirement_executionDeleted(t *testing.T) {
	t.Parallel()

	realmName := acctest.RandomWithPrefix("tf-acc")
	config := testKeycloakAuthenticationExecutionRequirement_realm(realmName) + `
resource "keycloak_authentication_flow" "copy" {
	realm_id  = keycloak_realm.realm.id
	alias     = "browser-copied"
	copy_from = "browser"
}

resource "keycloak_authentication_execution_requirement" "requirement" {
	realm_id          = keycloak_realm.realm.id
	parent_flow_alias = keycloak_authentication_flow.copy.alias
	authenticator     = "auth-spnego"
	requirement       = "ALTERNATIVE"
}
`

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRealmDestroy(),
		Steps: []resource.TestStep{
			{
				Config: config,
			},
			{
				PreConfig: func() {
					execution, err := keycloakClient.GetAuthenticationExecutionInfoFromAuthenticator(testCtx, realmName, "browser-copied", "auth-spnego")
					if err != nil {
						t.Fatal(err)
					}
					if err := keycloakClient.DeleteAuthenticationExecution(testCtx, realmName, execution.Id); err != nil {
						t.Fatal(err)
					}
				},
				Config:      config,
				ExpectError: regexp.MustCompile(`found 0\s+executions\s+matching\s+authenticator\s+"auth-spnego"`),
			},
		},
	})
}

func TestAccKeycloakAuthenticationExecutionRequirement_errors(t *testing.T) {
	t.Parallel()

	realmName := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRealmDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakAuthenticationExecutionRequirement(realmName, "browser", "subflow_alias", "no such subflow", "REQUIRED"),
				ExpectError: regexp.MustCompile(`found 0\s+executions\s+matching\s+subflow\s+"no such\s+subflow"`),
			},
			{
				// the OTP form is in a subflow of the browser flow, not in the browser flow itself
				Config:      testKeycloakAuthenticationExecutionRequirement(realmName, "browser", "authenticator", "auth-otp-form", "REQUIRED"),
				ExpectError: regexp.MustCompile(`found 0\s+executions\s+matching\s+authenticator\s+"auth-otp-form"`),
			},
			{
				Config:      testKeycloakAuthenticationExecutionRequirement(realmName, "no such flow", "authenticator", "auth-otp-form", "REQUIRED"),
				ExpectError: regexp.MustCompile(`404 Not Found`),
			},
			{
				Config:      testKeycloakAuthenticationExecutionRequirement(realmName, "browser", "authenticator", "auth-cookie", "OPTIONAL"),
				ExpectError: regexp.MustCompile(`expected requirement to be one of`),
			},
			{
				Config: testKeycloakAuthenticationExecutionRequirement_realm(realmName) + `
resource "keycloak_authentication_execution_requirement" "requirement" {
	realm_id          = keycloak_realm.realm.id
	parent_flow_alias = "browser"
	subflow_alias     = "forms"
	authenticator     = "auth-cookie"
	requirement       = "REQUIRED"
}
`,
				ExpectError: regexp.MustCompile(`only one of`),
			},
			{
				Config: testKeycloakAuthenticationExecutionRequirement(realmName, "browser", "authenticator", "auth-cookie", "DISABLED"),
			},
			{
				ResourceName:  testExecutionRequirementResource,
				ImportState:   true,
				ImportStateId: realmName + "/browser/auth-cookie",
				ExpectError:   regexp.MustCompile(`Invalid import`),
			},
		},
	})
}

func TestAccKeycloakAuthenticationExecutionRequirement_ambiguous(t *testing.T) {
	t.Parallel()

	realmName := acctest.RandomWithPrefix("tf-acc")
	twoCookies := testKeycloakAuthenticationExecutionRequirement_realm(realmName) + `
resource "keycloak_authentication_flow" "flow" {
	realm_id = keycloak_realm.realm.id
	alias    = "two-cookies"
}

resource "keycloak_authentication_execution" "first" {
	realm_id          = keycloak_realm.realm.id
	parent_flow_alias = keycloak_authentication_flow.flow.alias
	authenticator     = "auth-cookie"
	requirement       = "ALTERNATIVE"
	priority          = 10
}

resource "keycloak_authentication_execution" "second" {
	realm_id          = keycloak_realm.realm.id
	parent_flow_alias = keycloak_authentication_flow.flow.alias
	authenticator     = "auth-cookie"
	requirement       = "DISABLED"
	priority          = 20

	depends_on = [keycloak_authentication_execution.first]
}
`

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRealmDestroy(),
		Steps: []resource.TestStep{
			{
				Config: twoCookies,
			},
			{
				Config: twoCookies + `
resource "keycloak_authentication_execution_requirement" "requirement" {
	realm_id          = keycloak_realm.realm.id
	parent_flow_alias = keycloak_authentication_flow.flow.alias
	authenticator     = "auth-cookie"
	requirement       = "REQUIRED"
}
`,
				ExpectError: regexp.MustCompile(`found 2\s+executions\s+matching\s+authenticator\s+"auth-cookie"`),
			},
			{
				// before this step applies the config, because that would undo a change
				PreConfig: func() {
					executions, err := keycloakClient.ListAuthenticationExecutions(testCtx, realmName, "two-cookies")
					if err != nil {
						t.Fatal(err)
					}
					var requirements []string
					for _, execution := range executions {
						requirements = append(requirements, execution.Requirement)
					}
					if expected := []string{"ALTERNATIVE", "DISABLED"}; !reflect.DeepEqual(requirements, expected) {
						t.Fatalf("expected the requirements to stay %v, got %v", expected, requirements)
					}
				},
				Config: twoCookies,
			},
		},
	})
}

// Keycloak itself accepts these requirements, so the provider must refuse them: in the plan if the realm exists, otherwise in the apply.
func TestAccKeycloakAuthenticationExecutionRequirement_unsupported(t *testing.T) {
	t.Parallel()

	realmName := acctest.RandomWithPrefix("tf-acc")
	valid := testKeycloakAuthenticationExecutionRequirement(realmName, "browser", "authenticator", "auth-cookie", "REQUIRED")
	unsupported := testKeycloakAuthenticationExecutionRequirement(realmName, "browser", "authenticator", "auth-cookie", "CONDITIONAL")
	expectedError := regexp.MustCompile(`does\s+not\s+support\s+the\s+requirement\s+CONDITIONAL.\s+Supported:\s+REQUIRED,\s+ALTERNATIVE,\s+DISABLED`)

	checkCookie := func(requirement string) error {
		execution, err := keycloakClient.GetAuthenticationExecutionInfoFromAuthenticator(testCtx, realmName, "browser", "auth-cookie")
		if err != nil {
			return err
		}
		if execution.Requirement != requirement {
			return fmt.Errorf("expected requirement %s, got %s", requirement, execution.Requirement)
		}
		return nil
	}

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakRealmDestroy(),
		Steps: []resource.TestStep{
			{
				// the realm doesn't exist yet, so only the apply can find out
				Config:      unsupported,
				ExpectError: expectedError,
			},
			{
				PreConfig: func() {
					// fails if the first step didn't get as far as creating the realm
					if err := checkCookie("ALTERNATIVE"); err != nil {
						t.Fatal(err)
					}
				},
				Config:      unsupported,
				PlanOnly:    true,
				ExpectError: expectedError,
			},
			{
				Config:      strings.Replace(unsupported, "realm_id          = keycloak_realm.realm.id", "realm_internal_id = keycloak_realm.realm.internal_id", 1),
				PlanOnly:    true,
				ExpectError: expectedError,
			},
			{
				// a form supports fewer requirements than other subflows
				Config:      testKeycloakAuthenticationExecutionRequirement(realmName, "registration", "subflow_alias", "registration form", "ALTERNATIVE"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`does\s+not\s+support\s+the\s+requirement\s+ALTERNATIVE.\s+Supported:\s+REQUIRED,\s+DISABLED`),
			},
			{
				Config: valid,
				Check:  func(*terraform.State) error { return checkCookie("REQUIRED") },
			},
			{
				Config:      unsupported,
				PlanOnly:    true,
				ExpectError: expectedError,
			},
			{
				Config: valid,
				Check:  func(*terraform.State) error { return checkCookie("REQUIRED") },
			},
		},
	})
}

// the 2FA subflow of the built-in browser flow, which Keycloak 26.3 renamed for new realms
func testAccBrowser2FASubFlowAlias(t *testing.T) string {
	testAccPreCheck(t)

	renamed, err := keycloakClient.VersionIsGreaterThanOrEqualTo(testCtx, keycloak.Version_26_3)
	if err != nil {
		t.Fatal(err)
	}
	if renamed {
		return "Browser - Conditional 2FA"
	}
	return "Browser - Conditional OTP"
}

func testAccIsExecutionNamed(execution *keycloak.AuthenticationExecutionInfo, nameAttribute, name string) bool {
	if nameAttribute == "subflow_alias" {
		return execution.AuthenticationFlow && execution.DisplayName == name
	}
	return !execution.AuthenticationFlow && execution.ProviderId == name
}

func testAccCheckBuiltInFlowOnlyChangedRequirement(realmName, flowAlias string, originalExecutions keycloak.AuthenticationExecutionList, nameAttribute, name, requirement string) error {
	flow, err := keycloakClient.GetAuthenticationFlowFromAlias(testCtx, realmName, flowAlias)
	if err != nil {
		return err
	}
	if !flow.BuiltIn {
		return fmt.Errorf("flow %s is no longer built-in", flowAlias)
	}

	executions, err := keycloakClient.ListAuthenticationExecutions(testCtx, realmName, flowAlias)
	if err != nil {
		return err
	}
	if len(executions) != len(originalExecutions) {
		return fmt.Errorf("flow %s has %d executions, expected %d", flowAlias, len(executions), len(originalExecutions))
	}

	for i, execution := range executions {
		expected := *originalExecutions[i]
		if testAccIsExecutionNamed(&expected, nameAttribute, name) {
			expected.Requirement = requirement
		}
		if !reflect.DeepEqual(*execution, expected) {
			return fmt.Errorf("execution %d of flow %s: expected %+v, got %+v", i, flowAlias, expected, *execution)
		}

		if execution.AuthenticationFlow {
			subFlow, err := keycloakClient.GetAuthenticationFlow(testCtx, realmName, execution.FlowId)
			if err != nil {
				return err
			}
			if !subFlow.BuiltIn {
				return fmt.Errorf("subflow %s is no longer built-in", subFlow.Alias)
			}
		}
	}

	return nil
}

// logs in through the browser flow with username and password, and checks where Keycloak sends the browser next
func testAccCheckBrowserLoginRedirectsTo(realmName string, expectedLocation *regexp.Regexp) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		// a copy with the same TLS settings, but without the cookies and redirects of the shared client
		httpClient := *keycloakClient.GetHttpClient()
		httpClient.Jar = nil
		httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

		loginPage, err := httpClient.Get(fmt.Sprintf("%s/realms/%s/protocol/openid-connect/auth?%s", os.Getenv("KEYCLOAK_URL"), realmName, url.Values{
			"client_id":     {"login"},
			"redirect_uri":  {"https://example.com/callback"},
			"response_type": {"code"},
			"scope":         {"openid"},
		}.Encode()))
		if err != nil {
			return err
		}
		defer loginPage.Body.Close()

		body, err := io.ReadAll(loginPage.Body)
		if err != nil {
			return err
		}
		formAction := regexp.MustCompile(`action="([^"]+)"`).FindSubmatch(body)
		if formAction == nil {
			return fmt.Errorf("no login form found, got status %s", loginPage.Status)
		}

		form := url.Values{"username": {"user"}, "password": {"password"}}
		request, err := http.NewRequest(http.MethodPost, html.UnescapeString(string(formAction[1])), strings.NewReader(form.Encode()))
		if err != nil {
			return err
		}
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		for _, cookie := range loginPage.Cookies() {
			request.AddCookie(cookie)
		}

		response, err := httpClient.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()

		if location := response.Header.Get("Location"); !expectedLocation.MatchString(location) {
			return fmt.Errorf("expected the login to redirect to %s, got status %s and location %q", expectedLocation, response.Status, location)
		}

		return nil
	}
}

func testKeycloakAuthenticationExecutionRequirement_login(realmName string) string {
	return testKeycloakAuthenticationExecutionRequirement_realm(realmName) + `
resource "keycloak_openid_client" "login" {
	realm_id              = keycloak_realm.realm.id
	client_id             = "login"
	access_type           = "PUBLIC"
	standard_flow_enabled = true
	valid_redirect_uris   = ["https://example.com/callback"]

	# deleting the user and the client of a session at the same time can end in a database deadlock
	depends_on = [keycloak_user.user]
}

resource "keycloak_user" "user" {
	realm_id       = keycloak_realm.realm.id
	username       = "user"
	email          = "user@example.com"
	email_verified = true
	first_name     = "First"
	last_name      = "Last"

	initial_password {
		value     = "password"
		temporary = false
	}
}
`
}

func testKeycloakAuthenticationExecutionRequirement_realm(realmName string) string {
	return fmt.Sprintf(`
resource "keycloak_realm" "realm" {
	realm = "%s"
}
`, realmName)
}

func testKeycloakAuthenticationExecutionRequirement(realmName, parentFlowAlias, nameAttribute, name, requirement string) string {
	return testKeycloakAuthenticationExecutionRequirement_realm(realmName) + fmt.Sprintf(`
resource "keycloak_authentication_execution_requirement" "requirement" {
	realm_id          = keycloak_realm.realm.id
	parent_flow_alias = "%s"
	%s = "%s"
	requirement       = "%s"
}
`, parentFlowAlias, nameAttribute, name, requirement)
}
