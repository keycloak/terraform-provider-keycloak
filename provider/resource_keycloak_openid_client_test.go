package provider

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/keycloak/terraform-provider-keycloak/keycloak/types"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

func TestAccKeycloakOpenidClient_basic(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_basic(clientId),
				Check:  testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
			},
			{
				ResourceName:            "keycloak_openid_client.client",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdPrefix:     testAccRealm.Realm + "/",
				ImportStateVerifyIgnore: []string{"exclude_session_state_from_auth_response", "exclude_issuer_from_auth_response"},
			},
		},
	})
}

func TestAccKeycloakOpenidClient_basic_with_consent(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_basic_with_consent(clientId),
				Check:  testAccCheckKeycloakOpenidClientExistsWithCorrectConsentSettings("keycloak_openid_client.client"),
			},
			{
				ResourceName:            "keycloak_openid_client.client",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdPrefix:     testAccRealm.Realm + "/",
				ImportStateVerifyIgnore: []string{"exclude_session_state_from_auth_response", "exclude_issuer_from_auth_response"},
			},
		},
	})
}

func TestAccKeycloakOpenidClient_createAfterManualDestroy(t *testing.T) {
	t.Parallel()
	var client = &keycloak.OpenidClient{}

	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_basic(clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
					testAccCheckKeycloakOpenidClientFetch("keycloak_openid_client.client", client, false),
				),
			},
			{
				PreConfig: func() {
					err := keycloakClient.DeleteOpenidClient(testCtx, client.RealmId, client.Id)
					if err != nil {
						t.Fatal(err)
					}
				},
				Config: testKeycloakOpenidClient_basic(clientId),
				Check:  testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_updateRealm(t *testing.T) {
	t.Parallel()

	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_updateRealmBefore(clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
					testAccCheckKeycloakOpenidClientBelongsToRealm("keycloak_openid_client.client", testAccRealm.Realm),
				),
			},
			{
				Config: testKeycloakOpenidClient_updateRealmAfter(clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
					testAccCheckKeycloakOpenidClientBelongsToRealm("keycloak_openid_client.client", testAccRealmTwo.Realm),
				),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_accessType(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_accessType(clientId, "CONFIDENTIAL"),
				Check:  testAccCheckKeycloakOpenidClientAccessType("keycloak_openid_client.client", false, false),
			},
			{
				Config: testKeycloakOpenidClient_accessType(clientId, "PUBLIC"),
				Check:  testAccCheckKeycloakOpenidClientAccessType("keycloak_openid_client.client", true, false),
			},
			{
				Config: testKeycloakOpenidClient_accessType(clientId, "BEARER-ONLY"),
				Check:  testAccCheckKeycloakOpenidClientAccessType("keycloak_openid_client.client", false, true),
			},
		},
	})
}
func TestAccKeycloakOpenidClient_clientAuthenticatorType(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_clientAuthenticatorType(clientId, "client-secret"),
				Check:  testAccCheckKeycloakOpenidClientAuthenticatorType("keycloak_openid_client.client", "client-secret"),
			},
			{
				Config: testKeycloakOpenidClient_clientAuthenticatorType(clientId, "client-jwt"),
				Check:  testAccCheckKeycloakOpenidClientAuthenticatorType("keycloak_openid_client.client", "client-jwt"),
			},
			{
				Config: testKeycloakOpenidClient_clientAuthenticatorType(clientId, "client-secret-jwt"),
				Check:  testAccCheckKeycloakOpenidClientAuthenticatorType("keycloak_openid_client.client", "client-secret-jwt"),
			},
			{
				Config: testKeycloakOpenidClient_clientAuthenticatorType(clientId, "client-x509"),
				Check:  testAccCheckKeycloakOpenidClientAuthenticatorType("keycloak_openid_client.client", "client-x509"),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_updateInPlace(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	enabled := randomBool()
	standardFlowEnabled := randomBool()
	implicitFlowEnabled := randomBool()
	directAccessGrantsEnabled := randomBool()
	serviceAccountsEnabled := randomBool()

	if !standardFlowEnabled {
		implicitFlowEnabled = !standardFlowEnabled
	}

	rootUrlBefore := "http://localhost:2222/" + acctest.RandString(20)
	openidClientBefore := &keycloak.OpenidClient{
		ClientId:                  clientId,
		Name:                      acctest.RandString(10),
		Enabled:                   enabled,
		Description:               acctest.RandString(50),
		ClientSecret:              acctest.RandString(10),
		StandardFlowEnabled:       standardFlowEnabled,
		ImplicitFlowEnabled:       implicitFlowEnabled,
		DirectAccessGrantsEnabled: directAccessGrantsEnabled,
		ServiceAccountsEnabled:    serviceAccountsEnabled,
		ValidRedirectUris:         []string{acctest.RandString(10), acctest.RandString(10), acctest.RandString(10), acctest.RandString(10)},
		WebOrigins:                []string{acctest.RandString(10), acctest.RandString(10), acctest.RandString(10)},
		AdminUrl:                  "http://localhost:2222/" + acctest.RandString(20),
		BaseUrl:                   "http://localhost:2222/" + acctest.RandString(20),
		RootUrl:                   &rootUrlBefore,
		Attributes: keycloak.OpenidClientAttributes{
			BackchannelLogoutUrl:                 "http://localhost:3333/backchannel",
			BackchannelLogoutSessionRequired:     types.KeycloakBoolQuoted(randomBool()),
			BackchannelLogoutRevokeOfflineTokens: types.KeycloakBoolQuoted(randomBool()),
			PostLogoutRedirectUris:               []string{acctest.RandString(10), acctest.RandString(10), acctest.RandString(10), acctest.RandString(10)},
		},
	}

	standardFlowEnabled, implicitFlowEnabled = implicitFlowEnabled, standardFlowEnabled

	rootUrlAfter := "http://localhost:2222/" + acctest.RandString(20)
	openidClientAfter := &keycloak.OpenidClient{
		ClientId:                  clientId,
		Name:                      acctest.RandString(10),
		Enabled:                   !enabled,
		Description:               acctest.RandString(50),
		ClientSecret:              acctest.RandString(10),
		StandardFlowEnabled:       standardFlowEnabled,
		ImplicitFlowEnabled:       implicitFlowEnabled,
		DirectAccessGrantsEnabled: !directAccessGrantsEnabled,
		ServiceAccountsEnabled:    !serviceAccountsEnabled,
		ValidRedirectUris:         []string{acctest.RandString(10), acctest.RandString(10)},
		WebOrigins:                []string{acctest.RandString(10), acctest.RandString(10), acctest.RandString(10), acctest.RandString(10), acctest.RandString(10)},
		AdminUrl:                  "http://localhost:2222/" + acctest.RandString(20),
		BaseUrl:                   "http://localhost:2222/" + acctest.RandString(20),
		RootUrl:                   &rootUrlAfter,
		Attributes: keycloak.OpenidClientAttributes{
			BackchannelLogoutUrl:                 "http://localhost:3333/backchannel",
			BackchannelLogoutSessionRequired:     types.KeycloakBoolQuoted(randomBool()),
			BackchannelLogoutRevokeOfflineTokens: types.KeycloakBoolQuoted(randomBool()),
			PostLogoutRedirectUris:               []string{acctest.RandString(10), acctest.RandString(10)},
		},
	}

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_fromInterface(openidClientBefore),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
				),
			},
			{
				Config: testKeycloakOpenidClient_fromInterface(openidClientAfter),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
				),
			},
			{
				Config: testKeycloakOpenidClient_basic(clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
				),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_backChannel(t *testing.T) {
	t.Parallel()

	clientId := acctest.RandomWithPrefix("tf-acc")
	backchannelLogoutUrl := fmt.Sprintf("https://%s.com", acctest.RandString(10))
	backchannelLogoutSessionRequired := randomBool()
	backchannelLogoutRevokeOfflineSessions := !backchannelLogoutSessionRequired

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_backchannel(clientId, backchannelLogoutUrl, backchannelLogoutSessionRequired, backchannelLogoutRevokeOfflineSessions),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
					testAccCheckKeycloakOpenidClientHasBackchannelSettings("keycloak_openid_client.client", backchannelLogoutUrl, backchannelLogoutSessionRequired, backchannelLogoutRevokeOfflineSessions),
				),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_frontChannel(t *testing.T) {
	t.Parallel()

	clientId := acctest.RandomWithPrefix("tf-acc")
	frontchannelLogoutUrl := fmt.Sprintf("https://%s.com/logout", acctest.RandString(10))
	frontchannelLogoutEnabled := true

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_frontchannel(clientId, frontchannelLogoutUrl, frontchannelLogoutEnabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
					testAccCheckKeycloakOpenidClientHasFrontchannelSettings("keycloak_openid_client.client", frontchannelLogoutUrl, frontchannelLogoutEnabled),
				),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_AccessToken_basic(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	accessTokenLifespan := "1800"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_AccessToken_basic(clientId, accessTokenLifespan),
				Check:  testAccCheckKeycloakOpenidClientExistsWithCorrectLifespan("keycloak_openid_client.client", accessTokenLifespan),
			},
			{
				ResourceName:            "keycloak_openid_client.client",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdPrefix:     testAccRealm.Realm + "/",
				ImportStateVerifyIgnore: []string{"exclude_session_state_from_auth_response", "exclude_issuer_from_auth_response"},
			},
		},
	})
}

func TestAccKeycloakOpenidClient_ClientTimeouts_basic(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	offlineSessionIdleTimeout := "180"
	offlineSessionMaxLifespan := "190"
	sessionIdleTimeout := "200"
	sessionMaxLifespan := "210"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_ClientTimeouts(clientId,
					offlineSessionIdleTimeout, offlineSessionMaxLifespan, sessionIdleTimeout, sessionMaxLifespan),
				Check: testAccCheckKeycloakOpenidClientExistsWithCorrectClientTimeouts("keycloak_openid_client.client",
					offlineSessionIdleTimeout, offlineSessionMaxLifespan, sessionIdleTimeout, sessionMaxLifespan,
				),
			},
			{
				ResourceName:            "keycloak_openid_client.client",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdPrefix:     testAccRealm.Realm + "/",
				ImportStateVerifyIgnore: []string{"exclude_session_state_from_auth_response", "exclude_issuer_from_auth_response"},
			},
		},
	})
}

func TestAccKeycloakOpenidClient_Device_basic(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	oauth2DeviceCodeLifespan := "300"
	oauth2DevicePollingInterval := "60"
	oauth2DeviceAuthorizationGrantEnabled := true

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_oauth2DeviceTimes(clientId,
					oauth2DeviceCodeLifespan, oauth2DevicePollingInterval, oauth2DeviceAuthorizationGrantEnabled,
				),
				Check: testAccCheckKeycloakOpenidClientOauth2Device("keycloak_openid_client.client",
					oauth2DeviceCodeLifespan, oauth2DevicePollingInterval, oauth2DeviceAuthorizationGrantEnabled,
				),
			},
			{
				ResourceName:            "keycloak_openid_client.client",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdPrefix:     testAccRealm.Realm + "/",
				ImportStateVerifyIgnore: []string{"exclude_session_state_from_auth_response", "exclude_issuer_from_auth_response"},
			},
		},
	})
}

func TestAccKeycloakOpenidClient_JwtAuthorizationGrant_basic(t *testing.T) {
	if ok, _ := keycloakClient.VersionIsGreaterThanOrEqualTo(testCtx, keycloak.Version_26_6); !ok {
		t.Skip()
	}
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	oauth2JwtAuthorizationGrantEnabled := true
	oauth2JwtAuthorizationGrantIdp := "example-idp"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_oauth2JwtAuthorizationGrant(clientId,
					oauth2JwtAuthorizationGrantEnabled, oauth2JwtAuthorizationGrantIdp,
				),
				Check: testAccCheckKeycloakOpenidClientOauth2JwtAuthorizationGrant("keycloak_openid_client.client",
					oauth2JwtAuthorizationGrantEnabled, oauth2JwtAuthorizationGrantIdp,
				),
			},
			{
				ResourceName:            "keycloak_openid_client.client",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdPrefix:     testAccRealm.Realm + "/",
				ImportStateVerifyIgnore: []string{"exclude_session_state_from_auth_response", "exclude_issuer_from_auth_response"},
			},
		},
	})
}

func TestAccKeycloakOpenidClient_secret(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	clientSecret := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_basic(clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
					testAccCheckKeycloakOpenidClientHasNonEmptyClientSecret("keycloak_openid_client.client"),
				),
			},
			{
				Config: testKeycloakOpenidClient_secret(clientId, clientSecret),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
					testAccCheckKeycloakOpenidClientHasClientSecret("keycloak_openid_client.client", clientSecret),
				),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_secretWriteOnly(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	clientSecretWO := acctest.RandomWithPrefix("tf-acc")
	clientSecretWOUpdated := acctest.RandomWithPrefix("tf-acc")
	clientSecretExplicit := acctest.RandomWithPrefix("tf-acc")
	clientSecretWOVersion := "someString"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				// test CREATION of the client_secret via write-only attribute
				Config: testKeycloakOpenidClient_secretWriteOnly(clientId, clientSecretWO, clientSecretWOVersion),
				Check: resource.ComposeTestCheckFunc(
					// assert openid client against the Keycloak's API response (value SHOULD be the new one)
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
					testAccCheckKeycloakOpenidClientHasClientSecret("keycloak_openid_client.client", clientSecretWO),

					// assert openid client against the Terraform state (client_secret value SHOULD NOT be stored in state)
					resource.TestCheckNoResourceAttr("keycloak_openid_client.client", "client_secret"),
					resource.TestCheckResourceAttr("keycloak_openid_client.client", "client_secret_wo_version", clientSecretWOVersion),
				),
			},
			{
				// test NO UPDATE of client_secret when the client_secret_wo_version is NOT MODIFIED
				Config: testKeycloakOpenidClient_secretWriteOnly(clientId, clientSecretWOUpdated, clientSecretWOVersion),
				Check: resource.ComposeTestCheckFunc(
					// assert openid client against the Keycloak's API response (value should be the same as before)
					testAccCheckKeycloakOpenidClientHasClientSecret("keycloak_openid_client.client", clientSecretWO),

					// assert openid client against the Terraform state (client_secret value SHOULD NOT be stored in state)
					resource.TestCheckNoResourceAttr("keycloak_openid_client.client", "client_secret"),
				),
			},
			{
				// test UPDATE of client_secret when the client_secret_wo_version is MODIFIED
				Config: testKeycloakOpenidClient_secretWriteOnly(clientId, clientSecretWOUpdated, clientSecretWOVersion+"Updated"),
				Check: resource.ComposeTestCheckFunc(
					// assert openid client against the Keycloak's API response (value SHOULD be the new one)
					testAccCheckKeycloakOpenidClientHasClientSecret("keycloak_openid_client.client", clientSecretWOUpdated),

					// assert openid client against the Terraform state (client_secret value SHOULD NOT be stored in state)
					resource.TestCheckNoResourceAttr("keycloak_openid_client.client", "client_secret"),
					resource.TestCheckResourceAttr("keycloak_openid_client.client", "client_secret_wo_version", clientSecretWOVersion+"Updated"),
				),
			},
			{
				// test UPDATE of client_secret when write-only attrs are exchanged for explicit client_secret
				Config: testKeycloakOpenidClient_secret(clientId, clientSecretExplicit),
				Check: resource.ComposeTestCheckFunc(
					// assert openid client against the Keycloak's API response (value SHOULD be the new one)
					testAccCheckKeycloakOpenidClientHasClientSecret("keycloak_openid_client.client", clientSecretExplicit),

					// assert openid client against the Terraform state (client_secret value SHOULD be stored in state)
					resource.TestCheckResourceAttr("keycloak_openid_client.client", "client_secret", clientSecretExplicit),
					resource.TestCheckResourceAttr("keycloak_openid_client.client", "client_secret_wo_version", ""),
				),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_secretWriteOnlyNotClearedAfterExplicitSwitch(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	clientSecretExplicit := acctest.RandomWithPrefix("tf-acc")
	clientSecretWO := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				// step 1: create with an explicit client_secret; value lands in Terraform state
				Config: testKeycloakOpenidClient_secret(clientId, clientSecretExplicit),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
					testAccCheckKeycloakOpenidClientHasClientSecret("keycloak_openid_client.client", clientSecretExplicit),
				),
			},
			{
				// step 2: switch to write-only; version changes 0→1 so new secret is applied;
				// the stale explicit secret remains in state (setOpenidClientData does not clear it)
				// — this is the precondition for the bug this test guards against
				Config: testKeycloakOpenidClient_secretWriteOnly(clientId, clientSecretWO, "version1"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasClientSecret("keycloak_openid_client.client", clientSecretWO),
					resource.TestCheckResourceAttr("keycloak_openid_client.client", "client_secret_wo_version", "version1"),
				),
			},
			{
				// step 3: update an unrelated field, version unchanged — stale explicit secret
				// in state must NOT overwrite the write-only secret in Keycloak
				Config: testKeycloakOpenidClient_secretWriteOnlyWithName(clientId, clientSecretWO, "version1", clientId+"-named"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasClientSecret("keycloak_openid_client.client", clientSecretWO),
				),
			},
			{
				// step 4: re-apply same config — plan must be empty (no secret drift after migration)
				Config:             testKeycloakOpenidClient_secretWriteOnlyWithName(clientId, clientSecretWO, "version1", clientId+"-named"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

// TestAccKeycloakOpenidClient_secretWriteOnlyComputedSecretNoDrift covers the case where a
// CONFIDENTIAL client was created without an explicit client_secret. Keycloak generates a
// secret automatically and the provider stores it as a computed value in state. When the user
// later switches to client_secret_wo (no explicit client_secret ever in config), that computed
// Keycloak-generated secret must not overwrite the write-only secret on subsequent applies.
func TestAccKeycloakOpenidClient_secretWriteOnlyComputedSecretNoDrift(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	clientSecretWO := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				// step 1: CONFIDENTIAL client, no explicit client_secret in config
				// Keycloak generates a secret; provider stores it as computed client_secret in state
				Config: testKeycloakOpenidClient_basic(clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
					resource.TestCheckResourceAttrSet("keycloak_openid_client.client", "client_secret"),
				),
			},
			{
				// step 2: switch to write-only; version 0→1 so new secret is applied
				// the Keycloak-generated computed secret remains in state (never cleared by provider)
				Config: testKeycloakOpenidClient_secretWriteOnly(clientId, clientSecretWO, "version1"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasClientSecret("keycloak_openid_client.client", clientSecretWO),
					resource.TestCheckResourceAttr("keycloak_openid_client.client", "client_secret_wo_version", "version1"),
				),
			},
			{
				// step 3: change extra_config only; version unchanged
				// stale computed client_secret in state must NOT overwrite the write-only secret
				Config: testKeycloakOpenidClient_secretWriteOnlyWithExtraConfig(clientId, clientSecretWO, "version1", map[string]string{"key1": "value1"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasClientSecret("keycloak_openid_client.client", clientSecretWO),
				),
			},
			{
				// step 4: re-apply same config — plan must be empty (no secret drift)
				Config:             testKeycloakOpenidClient_secretWriteOnlyWithExtraConfig(clientId, clientSecretWO, "version1", map[string]string{"key1": "value1"}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestAccKeycloakOpenidClient_computedSecretNotRevertedByUnrelatedUpdate(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	resourceName := "keycloak_openid_client.client"
	originalSecret := ""
	rotatedSecret := ""

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		// Planning without refresh keeps the pre-rotation secret in state, exactly
		// like applying a plan that was saved before the secret was rotated.
		AdditionalCLIOptions: &resource.AdditionalCLIOptions{
			Plan: resource.PlanOptions{NoRefresh: true},
		},
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_computedSecretWithDescription(clientId, "before rotation"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasNonEmptyClientSecret(resourceName),
					func(s *terraform.State) error {
						originalSecret = s.RootModule().Resources[resourceName].Primary.Attributes["client_secret"]
						return nil
					},
				),
			},
			{
				PreConfig: func() {
					client, err := keycloakClient.GetOpenidClientByClientId(testCtx, testAccRealm.Realm, clientId)
					if err != nil {
						t.Fatal(err)
					}
					secret, err := keycloakClient.RegenerateOpenIdClientSecret(testCtx, client)
					if err != nil {
						t.Fatal(err)
					}
					rotatedSecret = secret.Value
				},
				Config: testKeycloakOpenidClient_computedSecretWithDescription(clientId, "after rotation"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "description", "after rotation"),
					func(s *terraform.State) error {
						client, err := getOpenidClientFromState(s, resourceName)
						if err != nil {
							return err
						}
						if client.ClientSecret != rotatedSecret {
							return errors.New("the client secret rotated outside Terraform was overwritten by an unrelated update")
						}
						return nil
					},
					// Dependents were planned with the pre-rotation value, so the update must
					// keep it in state until the next refresh.
					func(s *terraform.State) error {
						if s.RootModule().Resources[resourceName].Primary.Attributes["client_secret"] != originalSecret {
							return errors.New("client_secret in state does not match the planned value after the update")
						}
						return nil
					},
				),
			},
			{
				RefreshState: true,
				Check: func(s *terraform.State) error {
					if s.RootModule().Resources[resourceName].Primary.Attributes["client_secret"] != rotatedSecret {
						return errors.New("client_secret in state does not match the client's current secret after refresh")
					}
					return nil
				},
			},
		},
	})
}

func TestAccKeycloakOpenidClient_redirectUrisValidation(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	accessType := randomStringInSlice([]string{"PUBLIC", "CONFIDENTIAL"})

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakOpenidClient_invalidRedirectUris(clientId, accessType, true, false),
				ExpectError: regexp.MustCompile("validation error: standard \\(authorization code\\) and implicit flows require at least one valid redirect uri"),
			},
			{
				Config:      testKeycloakOpenidClient_invalidRedirectUris(clientId, accessType, false, true),
				ExpectError: regexp.MustCompile("validation error: standard \\(authorization code\\) and implicit flows require at least one valid redirect uri"),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_publicClientCredentialsValidation(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakOpenidClient_invalidPublicClientWithClientCredentials(clientId),
				ExpectError: regexp.MustCompile("validation error: service accounts \\(client credentials flow\\) cannot be enabled on public clients"),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_bearerClientNoGrantsValidation(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakOpenidClient_bearerOnlyClientsCannotIssueTokens(clientId, true, false, false, false),
				ExpectError: regexp.MustCompile("validation error: Keycloak cannot issue tokens for bearer-only clients; no oauth2 flows can be enabled for this client"),
			},
			{
				Config:      testKeycloakOpenidClient_bearerOnlyClientsCannotIssueTokens(clientId, false, true, false, false),
				ExpectError: regexp.MustCompile("validation error: Keycloak cannot issue tokens for bearer-only clients; no oauth2 flows can be enabled for this client"),
			},
			{
				Config:      testKeycloakOpenidClient_bearerOnlyClientsCannotIssueTokens(clientId, false, false, true, false),
				ExpectError: regexp.MustCompile("validation error: Keycloak cannot issue tokens for bearer-only clients; no oauth2 flows can be enabled for this client"),
			},
			{
				Config:      testKeycloakOpenidClient_bearerOnlyClientsCannotIssueTokens(clientId, false, false, false, true),
				ExpectError: regexp.MustCompile("validation error: Keycloak cannot issue tokens for bearer-only clients; no oauth2 flows can be enabled for this client"),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_pkceCodeChallengeMethod(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakOpenidClient_pkceChallengeMethod(clientId, "invalidMethod"),
				ExpectError: regexp.MustCompile(`expected pkce_code_challenge_method to be one of \[\"" "plain" "S256"\], got invalidMethod`),
			},
			{
				Config: testKeycloakOpenidClient_omitPkceChallengeMethod(clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasPkceCodeChallengeMethod("keycloak_openid_client.client", ""),
					testAccCheckKeycloakOpenidClientHasExcludeSessionStateFromAuthResponse("keycloak_openid_client.client", false),
					testAccCheckKeycloakOpenidClientHasExcludeIssuerFromAuthResponse("keycloak_openid_client.client", false),
				),
			},
			{
				Config: testKeycloakOpenidClient_pkceChallengeMethod(clientId, "plain"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasPkceCodeChallengeMethod("keycloak_openid_client.client", "plain"),
					testAccCheckKeycloakOpenidClientHasExcludeSessionStateFromAuthResponse("keycloak_openid_client.client", false),
					testAccCheckKeycloakOpenidClientHasExcludeIssuerFromAuthResponse("keycloak_openid_client.client", false),
				),
			},
			{
				Config: testKeycloakOpenidClient_pkceChallengeMethod(clientId, "S256"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasPkceCodeChallengeMethod("keycloak_openid_client.client", "S256"),
					testAccCheckKeycloakOpenidClientHasExcludeSessionStateFromAuthResponse("keycloak_openid_client.client", false),
					testAccCheckKeycloakOpenidClientHasExcludeIssuerFromAuthResponse("keycloak_openid_client.client", false),
				),
			},
			{
				Config: testKeycloakOpenidClient_pkceChallengeMethod(clientId, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasPkceCodeChallengeMethod("keycloak_openid_client.client", ""),
					testAccCheckKeycloakOpenidClientHasExcludeSessionStateFromAuthResponse("keycloak_openid_client.client", false),
					testAccCheckKeycloakOpenidClientHasExcludeIssuerFromAuthResponse("keycloak_openid_client.client", false),
				),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_excludeSessionStateFromAuthResponse(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_omitExcludeSessionStateFromAuthResponse(clientId, "plain"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasExcludeSessionStateFromAuthResponse("keycloak_openid_client.client", false),
					testAccCheckKeycloakOpenidClientHasPkceCodeChallengeMethod("keycloak_openid_client.client", "plain"),
				),
			},
			{
				Config: testKeycloakOpenidClient_excludeSessionStateFromAuthResponse(clientId, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasExcludeSessionStateFromAuthResponse("keycloak_openid_client.client", false),
					testAccCheckKeycloakOpenidClientHasPkceCodeChallengeMethod("keycloak_openid_client.client", ""),
				),
			},
			{
				Config: testKeycloakOpenidClient_excludeSessionStateFromAuthResponse(clientId, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasExcludeSessionStateFromAuthResponse("keycloak_openid_client.client", true),
					testAccCheckKeycloakOpenidClientHasPkceCodeChallengeMethod("keycloak_openid_client.client", ""),
				),
			},
			{
				Config: testKeycloakOpenidClient_excludeSessionStateFromAuthResponse(clientId, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasExcludeSessionStateFromAuthResponse("keycloak_openid_client.client", false),
					testAccCheckKeycloakOpenidClientHasPkceCodeChallengeMethod("keycloak_openid_client.client", ""),
				),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_excludeIssuerFromAuthResponse(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_omitExcludeIssuerFromAuthResponse(clientId, "plain"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasExcludeIssuerFromAuthResponse("keycloak_openid_client.client", false),
					testAccCheckKeycloakOpenidClientHasPkceCodeChallengeMethod("keycloak_openid_client.client", "plain"),
				),
			},
			{
				Config: testKeycloakOpenidClient_excludeIssuerFromAuthResponse(clientId, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasExcludeIssuerFromAuthResponse("keycloak_openid_client.client", false),
					testAccCheckKeycloakOpenidClientHasPkceCodeChallengeMethod("keycloak_openid_client.client", ""),
				),
			},
			{
				Config: testKeycloakOpenidClient_excludeIssuerFromAuthResponse(clientId, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasExcludeIssuerFromAuthResponse("keycloak_openid_client.client", true),
					testAccCheckKeycloakOpenidClientHasPkceCodeChallengeMethod("keycloak_openid_client.client", ""),
				),
			},
			{
				Config: testKeycloakOpenidClient_excludeIssuerFromAuthResponse(clientId, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientHasExcludeIssuerFromAuthResponse("keycloak_openid_client.client", false),
					testAccCheckKeycloakOpenidClientHasPkceCodeChallengeMethod("keycloak_openid_client.client", ""),
				),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_authenticationFlowBindingOverrides(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	flowAlias := acctest.RandomWithPrefix("tf-acc-flow")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_authenticationFlowBindingOverrides(clientId, flowAlias),
				Check:  testAccCheckKeycloakOpenidClientAuthenticationFlowBindingOverrides("keycloak_openid_client.client", "keycloak_authentication_flow.another_flow"),
			},
			{
				Config: testKeycloakOpenidClient_withoutAuthenticationFlowBindingOverridesWithAlias(clientId, flowAlias),
				Check:  testAccCheckKeycloakOpenidClientAuthenticationFlowBindingOverrides("keycloak_openid_client.client", ""),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_authenticationFlowBindingOverridesWithAlias(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	flowAlias := acctest.RandomWithPrefix("tf-acc-flow")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_authenticationFlowBindingOverridesWithAlias(clientId, flowAlias),
				Check:  testAccCheckKeycloakOpenidClientAuthenticationFlowBindingOverrides("keycloak_openid_client.client", "keycloak_authentication_flow.another_flow"),
			},
			{
				Config: testKeycloakOpenidClient_withoutAuthenticationFlowBindingOverridesWithAlias(clientId, flowAlias),
				Check:  testAccCheckKeycloakOpenidClientAuthenticationFlowBindingOverrides("keycloak_openid_client.client", ""),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_authenticationFlowBindingOverridesConflict(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	flowAlias := acctest.RandomWithPrefix("tf-acc-flow")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakOpenidClient_authenticationFlowBindingOverridesConflict(clientId, flowAlias),
				ExpectError: regexp.MustCompile(`conflicts with`),
			},
			{
				Config:      testKeycloakOpenidClient_authenticationFlowBindingOverridesDirectGrantConflict(clientId, flowAlias),
				ExpectError: regexp.MustCompile(`conflicts with`),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_loginTheme(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	loginThemeKeycloak := "keycloak"
	loginThemeKeycloakV2 := "keycloak.v2"
	loginThemeRandom := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_loginTheme(clientId, loginThemeKeycloak),
				Check:  testAccCheckKeycloakOpenidClientLoginTheme("keycloak_openid_client.client", loginThemeKeycloak),
			},
			{
				Config: testKeycloakOpenidClient_loginTheme(clientId, loginThemeKeycloakV2),
				Check:  testAccCheckKeycloakOpenidClientLoginTheme("keycloak_openid_client.client", loginThemeKeycloakV2),
			},
			{
				Config:      testKeycloakOpenidClient_loginTheme(clientId, loginThemeRandom),
				ExpectError: regexp.MustCompile("validation error: theme \".+\" does not exist on the server"),
			},
			{
				Config: testKeycloakOpenidClient_loginTheme(clientId, loginThemeKeycloak),
				Check:  testAccCheckKeycloakOpenidClientLoginTheme("keycloak_openid_client.client", loginThemeKeycloak),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_import(t *testing.T) {
	t.Parallel()

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientNotDestroyed(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakOpenidClient_import("non-existing-client", true),
				ExpectError: regexp.MustCompile("Error: openid client with name non-existing-client does not exist"),
			},
			{
				Config: testKeycloakOpenidClient_import("account", true),
				Check:  testAccCheckKeycloakOpenidClientExistsWithEnabledStatus("keycloak_openid_client.client", true),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_useRefreshTokens(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_useRefreshTokens(clientId, true),
				Check:  testAccCheckKeycloakOpenidClientUseRefreshTokens("keycloak_openid_client.client", true),
			},
			{
				Config: testKeycloakOpenidClient_useRefreshTokens(clientId, false),
				Check:  testAccCheckKeycloakOpenidClientUseRefreshTokens("keycloak_openid_client.client", false),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_enableStandardTokenExchange(t *testing.T) {
	if ok, _ := keycloakClient.VersionIsGreaterThanOrEqualTo(testCtx, keycloak.Version_26_2); !ok {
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
				Config: testKeycloakOpenidClient_enableStandardTokenExchange(clientId, true),
				Check:  testAccCheckKeycloakOpenidClientEnableStandardTokenExchange("keycloak_openid_client.client", true),
			},
			{
				Config: testKeycloakOpenidClient_enableStandardTokenExchange(clientId, false),
				Check:  testAccCheckKeycloakOpenidClientEnableStandardTokenExchange("keycloak_openid_client.client", false),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_allowRefreshTokenInStandardExchange(t *testing.T) {
	if ok, _ := keycloakClient.VersionIsGreaterThanOrEqualTo(testCtx, keycloak.Version_26_2); !ok {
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
				Config: testKeycloakOpenidClient_allowRefreshTokenInStandardExchange(clientId, "SAME_SESSION"),
				Check:  testAccCheckKeycloakOpenidClientAllowRefreshTokenInStandardExchange("keycloak_openid_client.client", "SAME_SESSION"),
			},
			{
				Config: testKeycloakOpenidClient_allowRefreshTokenInStandardExchange(clientId, ""),
				Check:  testAccCheckKeycloakOpenidClientAllowRefreshTokenInStandardExchange("keycloak_openid_client.client", ""),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_useRefreshTokensClientCredentials(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_useRefreshTokensClientCredentials(clientId, true),
				Check:  testAccCheckKeycloakOpenidClientUseRefreshTokensClientCredentials("keycloak_openid_client.client", true),
			},
			{
				Config: testKeycloakOpenidClient_useRefreshTokensClientCredentials(clientId, false),
				Check:  testAccCheckKeycloakOpenidClientUseRefreshTokensClientCredentials("keycloak_openid_client.client", false),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_extraConfig(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_extraConfig(clientId, map[string]string{
					"key1": "value1",
					"key2": "value2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExtraConfig("keycloak_openid_client.client", "key1", "value1"),
					testAccCheckKeycloakOpenidClientExtraConfig("keycloak_openid_client.client", "key2", "value2"),
				),
			},
			{
				Config: testKeycloakOpenidClient_extraConfig(clientId, map[string]string{
					"key2": "value2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExtraConfig("keycloak_openid_client.client", "key2", "value2"),
					testAccCheckKeycloakOpenidClientExtraConfigMissing("keycloak_openid_client.client", "key1"),
				),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_extraConfigInvalid(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      testKeycloakOpenidClient_extraConfig(clientId, map[string]string{"login_theme": "keycloak"}),
				ExpectError: regexp.MustCompile(`extra_config key "login_theme" is not allowed`),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_oauth2DeviceAuthorizationGrantEnabled(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_oauth2DeviceAuthorizationGrantEnabled(clientId, true),
				Check:  testAccCheckKeycloakOpenidClientOauth2DeviceAuthorizationGrantEnabled("keycloak_openid_client.client", true),
			},
			{
				Config: testKeycloakOpenidClient_oauth2DeviceAuthorizationGrantEnabled(clientId, false),
				Check:  testAccCheckKeycloakOpenidClientOauth2DeviceAuthorizationGrantEnabled("keycloak_openid_client.client", false),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_oauth2JwtAuthorizationGrantEnabled(t *testing.T) {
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
				Config: testKeycloakOpenidClient_oauth2JwtAuthorizationGrantEnabled(clientId, true),
				Check:  testAccCheckKeycloakOpenidClientOauth2JwtAuthorizationGrantEnabled("keycloak_openid_client.client", true),
			},
			{
				Config: testKeycloakOpenidClient_oauth2JwtAuthorizationGrantEnabled(clientId, false),
				Check:  testAccCheckKeycloakOpenidClientOauth2JwtAuthorizationGrantEnabled("keycloak_openid_client.client", false),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_secretRegenerated(t *testing.T) {
	clientId := acctest.RandomWithPrefix("tf-acc")
	var client = &keycloak.OpenidClient{}

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckKeycloakRoleDestroy(),
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{ // Create client with client_secret_regenerate_when_changed = null
				Config: testKeycloakOpenidClient_basic(clientId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
					testAccCheckKeycloakOpenidClientFetch("keycloak_openid_client.client", client, true),
				),
			},
			{ // Set client_secret_regenerate_when_changed = "initial-value" and validate that secret wasn't regenerated
				Config: testKeycloakOpenidClient_basicWithSecretRegenerate(clientId, "initial-value"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
					resource.TestCheckResourceAttr("keycloak_openid_client.client", "client_secret_regenerate_when_changed.rotation", "initial-value"),
					testAccCheckKeycloakOpenidClientExistsWithRegeneratedSecret("keycloak_openid_client.client", client),
					testAccCheckKeycloakOpenidClientFetch("keycloak_openid_client.client", client, true),
				),
			},
			{ // Set client_secret_regenerate_when_changed = "second-value" and validate that secret was regenerated
				Config: testKeycloakOpenidClient_basicWithSecretRegenerate(clientId, "second-value"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol("keycloak_openid_client.client"),
					resource.TestCheckResourceAttr("keycloak_openid_client.client", "client_secret_regenerate_when_changed.rotation", "second-value"),
					testAccCheckKeycloakOpenidClientExistsWithRegeneratedSecret("keycloak_openid_client.client", client),
					testAccCheckKeycloakOpenidClientFetch("keycloak_openid_client.client", client, true),
				),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_descriptionCanBeCleared(t *testing.T) {
	t.Parallel()

	realmName := acctest.RandomWithPrefix("tf-acc")
	clientId := acctest.RandomWithPrefix("tf-acc")
	resourceName := "keycloak_openid_client.client"

	configWithDescription := testAccKeycloakOpenidClientWithDescription(realmName, clientId, "initial")
	configWithEmptyDescription := testAccKeycloakOpenidClientWithDescription(realmName, clientId, "")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: configWithDescription,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "client_id", clientId),
					resource.TestCheckResourceAttr(resourceName, "description", "initial"),
				),
			},
			{
				Config: configWithEmptyDescription,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "description", ""),
				),
			},
			{
				Config: configWithEmptyDescription,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "description", ""),
				),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_clearableStringFieldsCanBeCleared(t *testing.T) {
	t.Parallel()

	realmName := acctest.RandomWithPrefix("tf-acc")
	clientId := acctest.RandomWithPrefix("tf-acc")
	resourceName := "keycloak_openid_client.client"

	configWithValues := testAccKeycloakOpenidClientWithClearableFields(openidClientClearableFields{
		Realm:                 realmName,
		ClientId:              clientId,
		Name:                  "Test Client",
		RootUrl:               "https://example.com",
		AdminUrl:              "https://example.com/admin",
		BaseUrl:               "https://example.com/home",
		LoginTheme:            "keycloak",
		FrontchannelLogoutUrl: "https://example.com/front-logout",
		BackchannelLogoutUrl:  "https://example.com/back-logout",
		ConsentScreenText:     "Consent text",
	})
	configWithEmptyValues := testAccKeycloakOpenidClientWithClearableFields(openidClientClearableFields{
		Realm:    realmName,
		ClientId: clientId,
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: configWithValues,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "client_id", clientId),
					resource.TestCheckResourceAttr(resourceName, "name", "Test Client"),
					resource.TestCheckResourceAttr(resourceName, "root_url", "https://example.com"),
					resource.TestCheckResourceAttr(resourceName, "admin_url", "https://example.com/admin"),
					resource.TestCheckResourceAttr(resourceName, "base_url", "https://example.com/home"),
					resource.TestCheckResourceAttr(resourceName, "login_theme", "keycloak"),
					resource.TestCheckResourceAttr(resourceName, "frontchannel_logout_url", "https://example.com/front-logout"),
					resource.TestCheckResourceAttr(resourceName, "backchannel_logout_url", "https://example.com/back-logout"),
					resource.TestCheckResourceAttr(resourceName, "consent_screen_text", "Consent text"),
				),
			},
			{
				Config: configWithEmptyValues,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", ""),
					resource.TestCheckResourceAttr(resourceName, "root_url", ""),
					resource.TestCheckResourceAttr(resourceName, "admin_url", ""),
					resource.TestCheckResourceAttr(resourceName, "base_url", ""),
					resource.TestCheckResourceAttr(resourceName, "login_theme", ""),
					resource.TestCheckResourceAttr(resourceName, "frontchannel_logout_url", ""),
					resource.TestCheckResourceAttr(resourceName, "backchannel_logout_url", ""),
					resource.TestCheckResourceAttr(resourceName, "consent_screen_text", ""),
				),
			},
			// Apply again to ensure empty values are stable and don't produce drift
			{
				Config: configWithEmptyValues,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", ""),
					resource.TestCheckResourceAttr(resourceName, "root_url", ""),
					resource.TestCheckResourceAttr(resourceName, "admin_url", ""),
					resource.TestCheckResourceAttr(resourceName, "base_url", ""),
					resource.TestCheckResourceAttr(resourceName, "login_theme", ""),
					resource.TestCheckResourceAttr(resourceName, "frontchannel_logout_url", ""),
					resource.TestCheckResourceAttr(resourceName, "backchannel_logout_url", ""),
					resource.TestCheckResourceAttr(resourceName, "consent_screen_text", ""),
				),
			},
		},
	})
}

func TestAccKeycloakOpenidClient_authorizationImport(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_withAuthorization(clientId),
			},
			{
				ResourceName:            "keycloak_openid_client.client",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdPrefix:     testAccRealm.Realm + "/",
				ImportStateVerifyIgnore: []string{"exclude_session_state_from_auth_response", "exclude_issuer_from_auth_response"},
			},
		},
	})
}

func TestAccKeycloakOpenidClient_authorizationUpdate(t *testing.T) {
	t.Parallel()
	clientId := acctest.RandomWithPrefix("tf-acc")
	resourceName := "keycloak_openid_client.client"

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckKeycloakOpenidClientDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testKeycloakOpenidClient_withAuthorizationSettings(clientId, "ENFORCING", "UNANIMOUS", false),
				Check:  testAccCheckKeycloakOpenidClientAuthorizationSettings(resourceName, "ENFORCING", "UNANIMOUS", false),
			},
			{
				Config: testKeycloakOpenidClient_withAuthorizationSettings(clientId, "PERMISSIVE", "AFFIRMATIVE", true),
				Check:  testAccCheckKeycloakOpenidClientAuthorizationSettings(resourceName, "PERMISSIVE", "AFFIRMATIVE", true),
			},
			{
				Config:             testKeycloakOpenidClient_withAuthorizationSettings(clientId, "PERMISSIVE", "AFFIRMATIVE", true),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func testAccCheckKeycloakOpenidClientAuthorizationSettings(resourceName, policyEnforcementMode, decisionStrategy string, allowRemoteResourceManagement bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		settings := client.AuthorizationSettings
		if settings == nil {
			return fmt.Errorf("expected openid client to have authorization settings, but got none")
		}

		if settings.PolicyEnforcementMode != policyEnforcementMode {
			return fmt.Errorf("expected policy enforcement mode %s, but got %s", policyEnforcementMode, settings.PolicyEnforcementMode)
		}

		if settings.DecisionStrategy != decisionStrategy {
			return fmt.Errorf("expected decision strategy %s, but got %s", decisionStrategy, settings.DecisionStrategy)
		}

		if settings.AllowRemoteResourceManagement != allowRemoteResourceManagement {
			return fmt.Errorf("expected allow remote resource management %t, but got %t", allowRemoteResourceManagement, settings.AllowRemoteResourceManagement)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientExistsWithCorrectProtocol(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Protocol != "openid-connect" {
			return fmt.Errorf("expected openid client to have openid-connect protocol, but got %s", client.Protocol)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientExistsWithCorrectConsentSettings(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.ConsentRequired != true {
			return fmt.Errorf("expected openid client to have ConsentRequired %v, but got %v", true, client.ConsentRequired)
		}

		if client.Attributes.DisplayOnConsentScreen != true {
			return fmt.Errorf("expected openid client to have DisplayClientOnConsentScreen %v, but got %v", true, client.Attributes.DisplayOnConsentScreen)
		}

		if client.Attributes.ConsentScreenText != "some consent screen text" {
			return fmt.Errorf("expected openid client to have ConsentScreenText %v, but got %v", "some consent screen text", client.Attributes.ConsentScreenText)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientHasBackchannelSettings(resourceName, backchannelLogoutUrl string, backchannelLogoutSessionRequired, backchannelLogoutRevokeOfflineSessions bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.BackchannelLogoutUrl != backchannelLogoutUrl {
			return fmt.Errorf("expected openid client to have backchannel logout url %s, got %s", backchannelLogoutUrl, client.Attributes.BackchannelLogoutUrl)
		}

		if bool(client.Attributes.BackchannelLogoutSessionRequired) != backchannelLogoutSessionRequired {
			return fmt.Errorf("expected openid client to have backchannel session required bool %t, got %t", backchannelLogoutSessionRequired, bool(client.Attributes.BackchannelLogoutSessionRequired))
		}

		if bool(client.Attributes.BackchannelLogoutRevokeOfflineTokens) != backchannelLogoutRevokeOfflineSessions {
			return fmt.Errorf("expected openid client to have backchannel revoke offline sessions bool %t, got %t", backchannelLogoutRevokeOfflineSessions, bool(client.Attributes.BackchannelLogoutRevokeOfflineTokens))
		}

		return nil
	}
}
func testAccCheckKeycloakOpenidClientHasFrontchannelSettings(resourceName, frontChannelLogoutUrl string, frontChannelLogoutEnabled bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.FrontchannelLogoutUrl != frontChannelLogoutUrl {
			return fmt.Errorf("expected openid client to have frontchannel logout url %s, got %s", frontChannelLogoutUrl, client.Attributes.FrontchannelLogoutUrl)
		}

		if client.FrontChannelLogoutEnabled != frontChannelLogoutEnabled {
			return fmt.Errorf("expected openid client to have frontchannel enabled bool %t, got %t", frontChannelLogoutEnabled, client.FrontChannelLogoutEnabled)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientExistsWithCorrectLifespan(resourceName string, accessTokenLifespan string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.AccessTokenLifespan != accessTokenLifespan {
			return fmt.Errorf("expected openid client to have access token lifespan set to %s, but got %s", accessTokenLifespan, client.Attributes.AccessTokenLifespan)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientExistsWithCorrectClientTimeouts(resourceName string,
	offlineSessionIdleTimeout string, offlineSessionMaxLifespan string,
	sessionIdleTimeout string, sessionMaxLifespan string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.ClientOfflineSessionIdleTimeout != offlineSessionIdleTimeout {
			return fmt.Errorf("expected openid client to have client offline session idle timeout set to %s, but got %s", offlineSessionIdleTimeout, client.Attributes.ClientOfflineSessionIdleTimeout)
		}

		if client.Attributes.ClientOfflineSessionMaxLifespan != offlineSessionMaxLifespan {
			return fmt.Errorf("expected openid client to have client offline session max lifespan set to %s, but got %s", offlineSessionMaxLifespan, client.Attributes.ClientOfflineSessionMaxLifespan)
		}

		if client.Attributes.ClientSessionIdleTimeout != sessionIdleTimeout {
			return fmt.Errorf("expected openid client to have client session idle timeout set to %s, but got %s", sessionIdleTimeout, client.Attributes.ClientSessionIdleTimeout)
		}

		if client.Attributes.ClientSessionMaxLifespan != sessionMaxLifespan {
			return fmt.Errorf("expected openid client to have client session max lifespan set to %s, but got %s", sessionMaxLifespan, client.Attributes.ClientSessionMaxLifespan)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientOauth2Device(resourceName string,
	oauth2DeviceCodeLifespan string, Oauth2DevicePollingInterval string, oauth2DeviceAuthorizationGrantEnabled bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.Oauth2DeviceAuthorizationGrantEnabled != types.KeycloakBoolQuoted(oauth2DeviceAuthorizationGrantEnabled) {
			return fmt.Errorf("expected openid client to have device authorizationen granted enabled set to %t, but got %v", oauth2DeviceAuthorizationGrantEnabled, client.Attributes.Oauth2DeviceAuthorizationGrantEnabled)
		}

		if client.Attributes.Oauth2DeviceCodeLifespan != oauth2DeviceCodeLifespan {
			return fmt.Errorf("expected openid client to have device code lifespan set to %s, but got %s", oauth2DeviceCodeLifespan, client.Attributes.Oauth2DeviceCodeLifespan)
		}

		if client.Attributes.Oauth2DevicePollingInterval != Oauth2DevicePollingInterval {
			return fmt.Errorf("expected openid client to have device polling interval set to %s, but got %s", Oauth2DevicePollingInterval, client.Attributes.Oauth2DevicePollingInterval)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientOauth2JwtAuthorizationGrant(resourceName string,
	oauth2JwtAuthorizationGrantEnabled bool, oauth2JwtAuthorizationGrantIdp string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.Oauth2JwtAuthorizationGrantEnabled != types.KeycloakBoolQuoted(oauth2JwtAuthorizationGrantEnabled) {
			return fmt.Errorf("expected openid client to have JWT authorization grant enabled set to %t, but got %v", oauth2JwtAuthorizationGrantEnabled, client.Attributes.Oauth2JwtAuthorizationGrantEnabled)
		}

		if client.Attributes.Oauth2JwtAuthorizationGrantIdp != oauth2JwtAuthorizationGrantIdp {
			return fmt.Errorf("expected openid client to have JWT authorization grant IDP set to %s, but got %s", oauth2JwtAuthorizationGrantIdp, client.Attributes.Oauth2JwtAuthorizationGrantIdp)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientFetch(resourceName string, client *keycloak.OpenidClient, withSecret bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		fetchedClient, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		client.Id = fetchedClient.Id
		client.RealmId = fetchedClient.RealmId

		if withSecret {
			client.ClientSecret = fetchedClient.ClientSecret
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientAccessType(resourceName string, public, bearer bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.PublicClient != public {
			return fmt.Errorf("expected openid client to have public set to %t, but got %t", public, client.PublicClient)
		}

		if client.BearerOnly != bearer {
			return fmt.Errorf("expected openid client to have bearer set to %t, but got %t", bearer, client.BearerOnly)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientAuthenticatorType(resourceName string, authType string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.ClientAuthenticatorType != authType {
			return fmt.Errorf("expected openid client to have client_authenticator_type set to %s, but got %s", authType, client.ClientAuthenticatorType)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientBelongsToRealm(resourceName, realm string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.RealmId != realm {
			return fmt.Errorf("expected openid client %s to have realm_id of %s, but got %s", client.ClientId, realm, client.RealmId)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientHasClientSecret(resourceName, secret string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.ClientSecret != secret {
			return fmt.Errorf("expected openid client %s to have a client secret value of %s, but got %s", client.ClientId, secret, client.ClientSecret)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientHasNonEmptyClientSecret(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.ClientSecret == "" {
			return fmt.Errorf("expected openid client %s to have non empty secret value", client.ClientId)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientDestroy() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "keycloak_openid_client" {
				continue
			}

			id := rs.Primary.ID
			realm := rs.Primary.Attributes["realm_id"]

			client, _ := keycloakClient.GetOpenidClient(testCtx, realm, id)
			if client != nil {
				return fmt.Errorf("openid client %s still exists", id)
			}
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientNotDestroyed() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "keycloak_openid_client" {
				continue
			}

			id := rs.Primary.ID
			realm := rs.Primary.Attributes["realm_id"]

			client, _ := keycloakClient.GetOpenidClient(testCtx, realm, id)
			if client == nil {
				return fmt.Errorf("openid client %s dost not exists", id)
			}
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientHasPkceCodeChallengeMethod(resourceName, pkceCodeChallengeMethod string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.PkceCodeChallengeMethod != pkceCodeChallengeMethod {
			return fmt.Errorf("expected openid client %s to have pkce code challenge method value of %s, but got %s", client.ClientId, pkceCodeChallengeMethod, client.Attributes.PkceCodeChallengeMethod)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientHasExcludeSessionStateFromAuthResponse(resourceName string, excludeSessionStateFromAuthResponse types.KeycloakBoolQuoted) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.ExcludeSessionStateFromAuthResponse != excludeSessionStateFromAuthResponse {
			return fmt.Errorf("expected openid client %s to have exclude_session_state_from_auth_response value of %t, but got %t", client.ClientId, excludeSessionStateFromAuthResponse, client.Attributes.ExcludeSessionStateFromAuthResponse)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientHasExcludeIssuerFromAuthResponse(resourceName string, excludeIssuerFromAuthResponse types.KeycloakBoolQuoted) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.ExcludeIssuerFromAuthResponse != excludeIssuerFromAuthResponse {
			return fmt.Errorf("expected openid client %s to have exclude_issuer_from_auth_response value of %t, but got %t", client.ClientId, excludeIssuerFromAuthResponse, client.Attributes.ExcludeIssuerFromAuthResponse)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientAuthenticationFlowBindingOverrides(resourceName, flowResourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if flowResourceName == "" {
			if client.AuthenticationFlowBindingOverrides.BrowserId != "" {
				return fmt.Errorf("expected openid client to have browserId set to empty, but got %s", client.AuthenticationFlowBindingOverrides.BrowserId)
			}

			if client.AuthenticationFlowBindingOverrides.DirectGrantId != "" {
				return fmt.Errorf("expected openid client to have directGrantId set to empty, but got %s", client.AuthenticationFlowBindingOverrides.DirectGrantId)
			}

		} else {
			flow, err := getAuthenticationFlowFromState(s, flowResourceName)
			if err != nil {
				return err
			}

			if client.AuthenticationFlowBindingOverrides.BrowserId != flow.Id {
				return fmt.Errorf("expected openid client to have browserId set to %s, but got %s", flow.Id, client.AuthenticationFlowBindingOverrides.BrowserId)
			}

			if client.AuthenticationFlowBindingOverrides.DirectGrantId != flow.Id {
				return fmt.Errorf("expected openid client to have directGrantId set to %s, but got %s", flow.Id, client.AuthenticationFlowBindingOverrides.DirectGrantId)
			}
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientLoginTheme(resourceName string, loginTheme string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.LoginTheme != loginTheme {
			return fmt.Errorf("expected openid client to have login theme set to %s, but got %s", loginTheme, client.Attributes.LoginTheme)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientUseRefreshTokens(resourceName string, useRefreshTokens bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.UseRefreshTokens != types.KeycloakBoolQuoted(useRefreshTokens) {
			return fmt.Errorf("expected openid client to have use refresh tokens set to %t, but got %v", useRefreshTokens, client.Attributes.UseRefreshTokens)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientEnableStandardTokenExchange(resourceName string, enableStandardTokenExchange bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.StandardTokenExchangeEnabled != types.KeycloakBoolQuoted(enableStandardTokenExchange) {
			return fmt.Errorf("expected openid client to have enable standard token exchange set to %t, but got %v", enableStandardTokenExchange, client.Attributes.StandardTokenExchangeEnabled)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientAllowRefreshTokenInStandardExchange(resourceName string, AllowRefreshTokenInStandardTokenExchange string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.AllowRefreshTokenInStandardTokenExchange != AllowRefreshTokenInStandardTokenExchange {
			return fmt.Errorf("expected openid client to have enable standard token exchange set to %s, but got %v", AllowRefreshTokenInStandardTokenExchange, client.Attributes.AllowRefreshTokenInStandardTokenExchange)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientUseRefreshTokensClientCredentials(resourceName string, useRefreshTokensClientCredentials bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.UseRefreshTokensClientCredentials != types.KeycloakBoolQuoted(useRefreshTokensClientCredentials) {
			return fmt.Errorf("expected openid client to have use refresh tokens client credentials set to %t, but got %v", useRefreshTokensClientCredentials, client.Attributes.UseRefreshTokensClientCredentials)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientOauth2DeviceAuthorizationGrantEnabled(resourceName string, oauth2DeviceAuthorizationGrantEnabled bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.Oauth2DeviceAuthorizationGrantEnabled != types.KeycloakBoolQuoted(oauth2DeviceAuthorizationGrantEnabled) {
			return fmt.Errorf("expected openid client to have device authorization grant enabled set to %t, but got %v", oauth2DeviceAuthorizationGrantEnabled, client.Attributes.Oauth2DeviceAuthorizationGrantEnabled)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientOauth2JwtAuthorizationGrantEnabled(resourceName string, oauth2JwtAuthorizationGrantEnabled bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.Oauth2JwtAuthorizationGrantEnabled != types.KeycloakBoolQuoted(oauth2JwtAuthorizationGrantEnabled) {
			return fmt.Errorf("expected openid client to have JWT authorization grant enabled set to %t, but got %v", oauth2JwtAuthorizationGrantEnabled, client.Attributes.Oauth2JwtAuthorizationGrantEnabled)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientExtraConfig(resourceName string, key string, value string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Attributes.ExtraConfig[key] != value {
			return fmt.Errorf("expected openid client to have attribute %v set to %v, but got %v", key, value, client.Attributes.ExtraConfig[key])
		}

		return nil
	}
}

// check that a particular extra config key is missing
func testAccCheckKeycloakOpenidClientExtraConfigMissing(resourceName string, key string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if _, ok := client.Attributes.ExtraConfig[key]; ok {
			return fmt.Errorf("expected openid client to not have attribute %v", key)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientExistsWithEnabledStatus(resourceName string, enabled bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if client.Enabled != enabled {
			return fmt.Errorf("expected openid client to have enabled status %t, but got %t", enabled, client.Enabled)
		}

		return nil
	}
}

func testAccCheckKeycloakOpenidClientExistsWithRegeneratedSecret(resourceName string, client *keycloak.OpenidClient) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		c, err := getOpenidClientFromState(s, resourceName)
		if err != nil {
			return err
		}

		if c.ClientSecret == client.ClientSecret {
			return fmt.Errorf("expected openid client to have new secret value but got same")
		}

		return nil
	}
}

func getOpenidClientFromState(s *terraform.State, resourceName string) (*keycloak.OpenidClient, error) {
	rs, ok := s.RootModule().Resources[resourceName]
	if !ok {
		return nil, fmt.Errorf("resource not found: %s", resourceName)
	}

	id := rs.Primary.ID
	realm := rs.Primary.Attributes["realm_id"]

	client, err := keycloakClient.GetOpenidClient(testCtx, realm, id)
	if err != nil {
		return nil, fmt.Errorf("error getting openid client %s: %s", id, err)
	}

	return client, nil
}

func testKeycloakOpenidClient_basic(clientId string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
}
	`, testAccRealm.Realm, clientId)
}

func testKeycloakOpenidClient_computedSecretWithDescription(clientId, description string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
	description = "%s"
}
	`, testAccRealm.Realm, clientId, description)
}

func testKeycloakOpenidClient_withAuthorization(clientId string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id                = "%s"
	realm_id                 = data.keycloak_realm.realm.id
	access_type              = "CONFIDENTIAL"
	service_accounts_enabled = true

	authorization {
		policy_enforcement_mode         = "ENFORCING"
		decision_strategy               = "UNANIMOUS"
		allow_remote_resource_management = false
		keep_defaults                   = false
	}
}
	`, testAccRealm.Realm, clientId)
}

func testKeycloakOpenidClient_withAuthorizationSettings(clientId, policyEnforcementMode, decisionStrategy string, allowRemoteResourceManagement bool) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id                = "%s"
	realm_id                 = data.keycloak_realm.realm.id
	access_type              = "CONFIDENTIAL"
	service_accounts_enabled = true

	authorization {
		policy_enforcement_mode          = "%s"
		decision_strategy                = "%s"
		allow_remote_resource_management = %t
	}
}
	`, testAccRealm.Realm, clientId, policyEnforcementMode, decisionStrategy, allowRemoteResourceManagement)
}

func testKeycloakOpenidClient_basicWithSecretRegenerate(clientId string, regenerateValue string) string {
	return fmt.Sprintf(`
 data "keycloak_realm" "realm" {
 	realm = "%s"
 }
 resource "keycloak_openid_client" "client" {
 	client_id   = "%s"
 	realm_id    = data.keycloak_realm.realm.id
 	access_type = "CONFIDENTIAL"
 	client_secret_regenerate_when_changed = {
 		rotation = "%s"
 	}
 }
 	`, testAccRealm.Realm, clientId, regenerateValue)
}

func testKeycloakOpenidClient_basic_with_consent(clientId string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   				= "%s"
	realm_id    				= data.keycloak_realm.realm.id
	access_type 				= "CONFIDENTIAL"
	consent_required            = true
	display_on_consent_screen	= true
	consent_screen_text         = "some consent screen text"
}
	`, testAccRealm.Realm, clientId)
}

func testKeycloakOpenidClient_AccessToken_basic(clientId, accessTokenLifespan string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   		  = "%s"
	realm_id    		  = data.keycloak_realm.realm.id
	access_type 		  = "CONFIDENTIAL"
	access_token_lifespan = "%s"
}
	`, testAccRealm.Realm, clientId, accessTokenLifespan)
}

func testKeycloakOpenidClient_ClientTimeouts(clientId,
	offlineSessionIdleTimeout string, offlineSessionMaxLifespan string,
	sessionIdleTimeout string, sessionMaxLifespan string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   		  = "%s"
	realm_id    		  = data.keycloak_realm.realm.id
	access_type 		  = "CONFIDENTIAL"

	client_offline_session_idle_timeout = "%s"
	client_offline_session_max_lifespan = "%s"
	client_session_idle_timeout         = "%s"
	client_session_max_lifespan         = "%s"
}
	`, testAccRealm.Realm, clientId, offlineSessionIdleTimeout, offlineSessionMaxLifespan, sessionIdleTimeout, sessionMaxLifespan)
}

func testKeycloakOpenidClient_accessType(clientId, accessType string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "%s"
}
	`, testAccRealm.Realm, clientId, accessType)
}

func testKeycloakOpenidClient_clientAuthenticatorType(clientId, authType string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	realm_id                  = data.keycloak_realm.realm.id
	client_id                 = "%s"
	access_type               = "CONFIDENTIAL"
	client_authenticator_type = "%s"
}
	`, testAccRealm.Realm, clientId, authType)
}

func testKeycloakOpenidClient_pkceChallengeMethod(clientId, pkceChallengeMethod string) string {

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
	pkce_code_challenge_method = "%s"
}
	`, testAccRealm.Realm, clientId, pkceChallengeMethod)
}

func testKeycloakOpenidClient_excludeSessionStateFromAuthResponse(clientId string, excludeSessionStateFromAuthResponse bool) string {

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
	exclude_session_state_from_auth_response = %t
}
	`, testAccRealm.Realm, clientId, excludeSessionStateFromAuthResponse)
}

func testKeycloakOpenidClient_excludeIssuerFromAuthResponse(clientId string, excludeIssuerFromAuthResponse bool) string {

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
	exclude_issuer_from_auth_response = %t
}
	`, testAccRealm.Realm, clientId, excludeIssuerFromAuthResponse)
}

func testKeycloakOpenidClient_omitPkceChallengeMethod(clientId string) string {

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
}
	`, testAccRealm.Realm, clientId)
}

func testKeycloakOpenidClient_omitExcludeSessionStateFromAuthResponse(clientId, pkceChallengeMethod string) string {

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
    pkce_code_challenge_method = "%s"
}
	`, testAccRealm.Realm, clientId, pkceChallengeMethod)
}

func testKeycloakOpenidClient_omitExcludeIssuerFromAuthResponse(clientId, pkceChallengeMethod string) string {

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
    pkce_code_challenge_method = "%s"
}
	`, testAccRealm.Realm, clientId, pkceChallengeMethod)
}

func testKeycloakOpenidClient_updateRealmBefore(clientId string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm_1" {
	realm = "%s"
}

data "keycloak_realm" "realm_2" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm_1.id
	access_type = "BEARER-ONLY"
}
	`, testAccRealm.Realm, testAccRealmTwo.Realm, clientId)
}

func testKeycloakOpenidClient_updateRealmAfter(clientId string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm_1" {
	realm = "%s"
}

data "keycloak_realm" "realm_2" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm_2.id
	access_type = "BEARER-ONLY"
}
	`, testAccRealm.Realm, testAccRealmTwo.Realm, clientId)
}

func testKeycloakOpenidClient_fromInterface(openidClient *keycloak.OpenidClient) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id                    = "%s"
	realm_id                     = data.keycloak_realm.realm.id
	name                         = "%s"
	enabled                      = %t
	description                  = "%s"

	access_type                  = "CONFIDENTIAL"
	client_secret                = "%s"

	standard_flow_enabled        = %t
	implicit_flow_enabled        = %t
	direct_access_grants_enabled = %t
	service_accounts_enabled     = %t

	valid_redirect_uris             = %s
	valid_post_logout_redirect_uris = %s
	web_origins                     = %s
	admin_url					    = "%s"
	base_url                        = "%s"
	root_url                        = "%s"

	backchannel_logout_url                     = "%s"
	backchannel_logout_session_required        = %t
	backchannel_logout_revoke_offline_sessions = %t
}
	`, testAccRealm.Realm, openidClient.ClientId, openidClient.Name, openidClient.Enabled, openidClient.Description, openidClient.ClientSecret, openidClient.StandardFlowEnabled, openidClient.ImplicitFlowEnabled, openidClient.DirectAccessGrantsEnabled, openidClient.ServiceAccountsEnabled, arrayOfStringsForTerraformResource(openidClient.ValidRedirectUris), arrayOfStringsForTerraformResource(openidClient.Attributes.PostLogoutRedirectUris), arrayOfStringsForTerraformResource(openidClient.WebOrigins), openidClient.AdminUrl, openidClient.BaseUrl, *openidClient.RootUrl, openidClient.Attributes.BackchannelLogoutUrl, openidClient.Attributes.BackchannelLogoutSessionRequired, openidClient.Attributes.BackchannelLogoutRevokeOfflineTokens)
}

func testKeycloakOpenidClient_backchannel(clientId, backchannelLogoutUrl string, backchannelLogoutSessionRequired, backchannelLogoutRevokeOfflineSessions bool) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"

	backchannel_logout_url                     = "%s"
	backchannel_logout_session_required        = %t
	backchannel_logout_revoke_offline_sessions = %t
}
	`, testAccRealm.Realm, clientId, backchannelLogoutUrl, backchannelLogoutSessionRequired, backchannelLogoutRevokeOfflineSessions)
}

func testKeycloakOpenidClient_frontchannel(clientId, frontchannelLogoutUrl string, frontchannelLogoutEnabled bool) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"

	frontchannel_logout_url     = "%s"
	frontchannel_logout_enabled = %t
}
	`, testAccRealm.Realm, clientId, frontchannelLogoutUrl, frontchannelLogoutEnabled)
}

func testKeycloakOpenidClient_secret(clientId, clientSecret string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id     = "%s"
	realm_id      = data.keycloak_realm.realm.id
	access_type   = "CONFIDENTIAL"
	client_secret = "%s"
}
	`, testAccRealm.Realm, clientId, clientSecret)
}

func testKeycloakOpenidClient_secretWriteOnly(clientId, clientSecretWriteOnly string, clientSecretWriteOnlyVersion string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id                = "%s"
	realm_id                 = data.keycloak_realm.realm.id
	access_type              = "CONFIDENTIAL"
	client_secret_wo         = "%s"
	client_secret_wo_version = "%s"
}
	`, testAccRealm.Realm, clientId, clientSecretWriteOnly, clientSecretWriteOnlyVersion)
}

func testKeycloakOpenidClient_secretWriteOnlyWithName(clientId, clientSecretWriteOnly string, clientSecretWriteOnlyVersion string, name string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id                = "%s"
	realm_id                 = data.keycloak_realm.realm.id
	access_type              = "CONFIDENTIAL"
	name                     = "%s"
	client_secret_wo         = "%s"
	client_secret_wo_version = "%s"
}
	`, testAccRealm.Realm, clientId, name, clientSecretWriteOnly, clientSecretWriteOnlyVersion)
}

func testKeycloakOpenidClient_secretWriteOnlyWithExtraConfig(clientId, clientSecretWriteOnly string, clientSecretWriteOnlyVersion string, extraConfig map[string]string) string {
	var extraConfigBlock string
	if len(extraConfig) > 0 {
		var sb strings.Builder
		sb.WriteString("\textra_config = {\n")
		for k, v := range extraConfig {
			sb.WriteString(fmt.Sprintf("\t\t\"%s\" = \"%s\"\n", k, v))
		}
		sb.WriteString("\t}\n")
		extraConfigBlock = sb.String()
	}
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id                = "%s"
	realm_id                 = data.keycloak_realm.realm.id
	access_type              = "CONFIDENTIAL"
	client_secret_wo         = "%s"
	client_secret_wo_version = "%s"
%s}
	`, testAccRealm.Realm, clientId, clientSecretWriteOnly, clientSecretWriteOnlyVersion, extraConfigBlock)
}

func testKeycloakOpenidClient_invalidRedirectUris(clientId, accessType string, standardFlowEnabled, implicitFlowEnabled bool) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id             = "%s"
	realm_id              = data.keycloak_realm.realm.id
	access_type           = "%s"

	standard_flow_enabled = %t
	implicit_flow_enabled = %t
}
	`, testAccRealm.Realm, clientId, accessType, standardFlowEnabled, implicitFlowEnabled)
}

func testKeycloakOpenidClient_invalidPublicClientWithClientCredentials(clientId string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id                = "%s"
	realm_id                 = data.keycloak_realm.realm.id
	access_type              = "PUBLIC"

	service_accounts_enabled = true
}
	`, testAccRealm.Realm, clientId)
}

func testKeycloakOpenidClient_bearerOnlyClientsCannotIssueTokens(clientId string, standardFlowEnabled, implicitFlowEnabled, directAccessGrantsEnabled, serviceAccountsEnabled bool) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id                    = "%s"
	realm_id                     = data.keycloak_realm.realm.id
	access_type                  = "BEARER-ONLY"

	standard_flow_enabled        = %t
	implicit_flow_enabled        = %t
	direct_access_grants_enabled = %t
	service_accounts_enabled     = %t
}
	`, testAccRealm.Realm, clientId, standardFlowEnabled, implicitFlowEnabled, directAccessGrantsEnabled, serviceAccountsEnabled)
}

func testKeycloakOpenidClient_authenticationFlowBindingOverrides(clientId, flowAlias string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_authentication_flow" "another_flow" {
  alias    = "%s"
  realm_id = data.keycloak_realm.realm.id
  description = "this is another flow"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "PUBLIC"
	authentication_flow_binding_overrides {
		browser_id = "${keycloak_authentication_flow.another_flow.id}"
		direct_grant_id = "${keycloak_authentication_flow.another_flow.id}"
	}
}
	`, testAccRealm.Realm, flowAlias, clientId)
}

func testKeycloakOpenidClient_authenticationFlowBindingOverridesWithAlias(clientId, flowAlias string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_authentication_flow" "another_flow" {
  alias    = "%s"
  realm_id = data.keycloak_realm.realm.id
  description = "this is another flow"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "PUBLIC"
	authentication_flow_binding_overrides {
		browser_alias      = keycloak_authentication_flow.another_flow.alias
		direct_grant_alias = keycloak_authentication_flow.another_flow.alias
	}
}
	`, testAccRealm.Realm, flowAlias, clientId)
}

func testKeycloakOpenidClient_authenticationFlowBindingOverridesConflict(clientId, flowAlias string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_authentication_flow" "another_flow" {
  alias    = "%s"
  realm_id = data.keycloak_realm.realm.id
  description = "this is another flow"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "PUBLIC"
	authentication_flow_binding_overrides {
		browser_id         = keycloak_authentication_flow.another_flow.id
		browser_alias      = keycloak_authentication_flow.another_flow.alias
		direct_grant_id    = keycloak_authentication_flow.another_flow.id
	}
}
	`, testAccRealm.Realm, flowAlias, clientId)
}

func testKeycloakOpenidClient_authenticationFlowBindingOverridesDirectGrantConflict(clientId, flowAlias string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_authentication_flow" "another_flow" {
  alias    = "%s"
  realm_id = data.keycloak_realm.realm.id
  description = "this is another flow"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "PUBLIC"
	authentication_flow_binding_overrides {
		direct_grant_id    = keycloak_authentication_flow.another_flow.id
		direct_grant_alias = keycloak_authentication_flow.another_flow.alias
	}
}
	`, testAccRealm.Realm, flowAlias, clientId)
}

func testKeycloakOpenidClient_withoutAuthenticationFlowBindingOverridesWithAlias(clientId, flowAlias string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_authentication_flow" "another_flow" {
  alias    = "%s"
  realm_id = data.keycloak_realm.realm.id
  description = "this is another flow"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "PUBLIC"
}
	`, testAccRealm.Realm, flowAlias, clientId)
}

func testKeycloakOpenidClient_loginTheme(clientId, loginTheme string) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "PUBLIC"
	login_theme = "%s"
}
	`, testAccRealm.Realm, clientId, loginTheme)
}

func testKeycloakOpenidClient_useRefreshTokens(clientId string, useRefreshTokens bool) string {

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
	use_refresh_tokens = %t
}
	`, testAccRealm.Realm, clientId, useRefreshTokens)
}

func testKeycloakOpenidClient_enableStandardTokenExchange(clientId string, enableStandardTokenExchange bool) string {

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
	standard_token_exchange_enabled = %t
}
	`, testAccRealm.Realm, clientId, enableStandardTokenExchange)
}

func testKeycloakOpenidClient_allowRefreshTokenInStandardExchange(clientId string, allowRefreshTokenInStandardTokenExchange string) string {

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
	standard_token_exchange_enabled = true
	allow_refresh_token_in_standard_token_exchange = "%s"
}
	`, testAccRealm.Realm, clientId, allowRefreshTokenInStandardTokenExchange)
}

func testKeycloakOpenidClient_useRefreshTokensClientCredentials(clientId string, useRefreshTokensClientCredentials bool) string {

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
	use_refresh_tokens_client_credentials = %t
}
	`, testAccRealm.Realm, clientId, useRefreshTokensClientCredentials)
}

func testKeycloakOpenidClient_extraConfig(clientId string, extraConfig map[string]string) string {
	var sb strings.Builder
	sb.WriteString("{\n")
	for k, v := range extraConfig {
		sb.WriteString(fmt.Sprintf("\t\t\"%s\" = \"%s\"\n", k, v))
	}
	sb.WriteString("}")

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "CONFIDENTIAL"
	extra_config = %s
}
	`, testAccRealm.Realm, clientId, sb.String())
}

func testKeycloakOpenidClient_oauth2DeviceAuthorizationGrantEnabled(clientId string, oauth2DeviceAuthorizationGrantEnabled bool) string {

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   							  = "%s"
	realm_id    							  = data.keycloak_realm.realm.id
	access_type 							  = "CONFIDENTIAL"
	oauth2_device_authorization_grant_enabled = %t
}
	`, testAccRealm.Realm, clientId, oauth2DeviceAuthorizationGrantEnabled)
}

func testKeycloakOpenidClient_oauth2DeviceTimes(clientId, oauth2DeviceCodeLifespan, oauth2DevicePollingInterval string, oauth2DeviceAuthorizationGrantEnabled bool) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   			 					= "%s"
	realm_id    		     					= data.keycloak_realm.realm.id
	access_type 			 					= "CONFIDENTIAL"
	oauth2_device_authorization_grant_enabled 	= %t
	oauth2_device_code_lifespan 				= "%s"
	oauth2_device_polling_interval 				= "%s"
}
	`, testAccRealm.Realm, clientId, oauth2DeviceAuthorizationGrantEnabled, oauth2DeviceCodeLifespan, oauth2DevicePollingInterval)
}

func testKeycloakOpenidClient_oauth2JwtAuthorizationGrantEnabled(clientId string, oauth2JwtAuthorizationGrantEnabled bool) string {

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   							  					 = "%s"
	realm_id    							  					 = data.keycloak_realm.realm.id
	access_type 							  					 = "CONFIDENTIAL"
	oauth2_jwt_authorization_grant_enabled = %t
}
	`, testAccRealm.Realm, clientId, oauth2JwtAuthorizationGrantEnabled)
}

func testKeycloakOpenidClient_oauth2JwtAuthorizationGrant(clientId string, oauth2JwtAuthorizationGrantEnabled bool, oauth2JwtAuthorizationGrantIdp string) string {

	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   							 						 = "%s"
	realm_id    							 						 = data.keycloak_realm.realm.id
	access_type 							 						 = "CONFIDENTIAL"
	oauth2_jwt_authorization_grant_enabled = %t
	oauth2_jwt_authorization_grant_idp     = "%s"
}
	`, testAccRealm.Realm, clientId, oauth2JwtAuthorizationGrantEnabled, oauth2JwtAuthorizationGrantIdp)
}

func testKeycloakOpenidClient_import(clientId string, enabled bool) string {
	return fmt.Sprintf(`
data "keycloak_realm" "realm" {
	realm = "%s"
}

resource "keycloak_openid_client" "client" {
	client_id   = "%s"
	realm_id    = data.keycloak_realm.realm.id
	access_type = "PUBLIC"
	enabled     = %t
	import      = true
}
	`, testAccRealm.Realm, clientId, enabled)
}

func testAccKeycloakOpenidClientWithDescription(realm, clientId, description string) string {
	return fmt.Sprintf(`
resource "keycloak_realm" "test" {
  realm   = "%s"
  enabled = true
}

resource "keycloak_openid_client" "client" {
  realm_id    = keycloak_realm.test.id
  client_id   = "%s"
  access_type = "CONFIDENTIAL"

  description = "%s"
}
`, realm, clientId, description)
}

type openidClientClearableFields struct {
	Realm                 string
	ClientId              string
	Name                  string
	RootUrl               string
	AdminUrl              string
	BaseUrl               string
	LoginTheme            string
	FrontchannelLogoutUrl string
	BackchannelLogoutUrl  string
	ConsentScreenText     string
}

func testAccKeycloakOpenidClientWithClearableFields(f openidClientClearableFields) string {
	return fmt.Sprintf(`
resource "keycloak_realm" "test" {
  realm   = "%s"
  enabled = true
}

resource "keycloak_openid_client" "client" {
  realm_id              = keycloak_realm.test.id
  client_id             = "%s"
  access_type           = "CONFIDENTIAL"
  standard_flow_enabled = true
  valid_redirect_uris   = ["https://redirect.example.com/*"]

  name                    = "%s"
  root_url                = "%s"
  admin_url               = "%s"
  base_url                = "%s"
  login_theme             = "%s"
  frontchannel_logout_url = "%s"
  backchannel_logout_url  = "%s"
  consent_screen_text     = "%s"
}
`, f.Realm, f.ClientId, f.Name, f.RootUrl, f.AdminUrl, f.BaseUrl, f.LoginTheme, f.FrontchannelLogoutUrl, f.BackchannelLogoutUrl, f.ConsentScreenText)
}
