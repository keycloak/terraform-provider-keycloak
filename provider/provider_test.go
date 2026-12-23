package provider

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/meta"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/keycloak/terraform-provider-keycloak/helper"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

var testAccProtoV5ProviderFactories map[string]func() (tfprotov5.ProviderServer, error)
var testAccProvider *schema.Provider
var keycloakClient *keycloak.KeycloakClient
var testAccRealm *keycloak.Realm
var testAccRealmTwo *keycloak.Realm
var testAccRealmUserFederation *keycloak.Realm
var testAccRealmKeystore *keycloak.Realm
var testAccRealmFGAPv2 *keycloak.Realm
var testCtx context.Context

func init() {
	testCtx = context.Background()
	userAgent := fmt.Sprintf("HashiCorp Terraform/%s (+https://www.terraform.io) Terraform Plugin SDK/%s", schema.Provider{}.TerraformVersion, meta.SDKVersionString())
	var err error
	// Load environment variables from a json file if it exists
	// This is useful for running tests locally

	helper.UpdateEnvFromTestEnvIfPresent()

	initialLogin := os.Getenv("KEYCLOAK_ACCESS_TOKEN") == ""
	keycloakClient, err = keycloak.NewKeycloakClient(testCtx, os.Getenv("KEYCLOAK_URL"), "", os.Getenv("KEYCLOAK_ADMIN_URL"), os.Getenv("KEYCLOAK_CLIENT_ID"), os.Getenv("KEYCLOAK_CLIENT_SECRET"), os.Getenv("KEYCLOAK_REALM"), os.Getenv("KEYCLOAK_USER"), os.Getenv("KEYCLOAK_PASSWORD"), os.Getenv("KEYCLOAK_ACCESS_TOKEN"), "", "", os.Getenv("KEYCLOAK_JWT_TOKEN"), "", initialLogin, 120, os.Getenv("KEYCLOAK_TLS_CA_CERT"), false, os.Getenv("KEYCLOAK_TLS_CLIENT_CERT"), os.Getenv("KEYCLOAK_TLS_CLIENT_KEY"), userAgent, false, map[string]string{
		"foo": "bar",
	}, os.Getenv("KEYCLOAK_VERSION"))
	if err != nil {
		panic(err)
	}
	testAccProvider = KeycloakProvider(keycloakClient)
	testAccProtoV5ProviderFactories = protoV5ProviderFactories(testAccProvider)
}

func protoV5ProviderFactories(provider *schema.Provider) map[string]func() (tfprotov5.ProviderServer, error) {
	return map[string]func() (tfprotov5.ProviderServer, error){
		"keycloak": func() (tfprotov5.ProviderServer, error) {
			return provider.GRPCProvider(), nil
		},
	}
}

func TestMain(m *testing.M) {
	// Shard discovery only lists tests and needs no realm fixtures.
	flag.Parse()
	if flag.Lookup("test.list").Value.String() != "" {
		os.Exit(m.Run())
	}

	testAccRealm = createTestRealm(testCtx)
	testAccRealmTwo = createTestRealm(testCtx)
	testAccRealmUserFederation = createTestRealm(testCtx)
	testAccRealmFGAPv2 = createFGAPv2TestRealm(testCtx)
	testAccRealmKeystore = createRealmWithId(testCtx, "tf-acc-keystore", acctest.RandomWithPrefix("tf-acc-ks"))

	initializeFGAPv1(testCtx, testAccRealm.Realm)

	code := m.Run()

	// Clean up of tests is not fatal if it fails
	err := keycloakClient.DeleteRealm(testCtx, testAccRealm.Realm)
	if err != nil {
		log.Printf("Unable to delete realm %s: %s", testAccRealm.Realm, err)
	}

	err = keycloakClient.DeleteRealm(testCtx, testAccRealmTwo.Realm)
	if err != nil {
		log.Printf("Unable to delete realm %s: %s", testAccRealmTwo.Realm, err)
	}

	err = keycloakClient.DeleteRealm(testCtx, testAccRealmUserFederation.Realm)
	if err != nil {
		log.Printf("Unable to delete realm %s: %s", testAccRealmUserFederation.Realm, err)
	}

	err = keycloakClient.DeleteRealm(testCtx, testAccRealmFGAPv2.Realm)
	if err != nil {
		log.Printf("Unable to delete realm %s: %s", testAccRealmFGAPv2.Realm, err)
	}

	err = keycloakClient.DeleteRealm(testCtx, testAccRealmKeystore.Realm)
	if err != nil {
		log.Printf("Unable to delete realm %s: %s", testAccRealmKeystore.Realm, err)
	}

	os.Exit(code)
}

func createTestRealm(testCtx context.Context) *keycloak.Realm {
	return createRealm(testCtx, acctest.RandomWithPrefix("tf-acc"))
}

func createRealm(testCtx context.Context, name string) *keycloak.Realm {
	return createRealmWithId(testCtx, name, name)
}

func createRealmWithId(testCtx context.Context, name, id string) *keycloak.Realm {
	r := &keycloak.Realm{
		Id:      id,
		Realm:   name,
		Enabled: true,
	}

	var err error

	r.OrganizationsEnabled = true

	for range 3 { // on CI this sometimes fails and keycloak can't be reached
		err = keycloakClient.NewRealm(testCtx, r)
		if err != nil {
			log.Printf("Unable to create new realm: %s - retrying in 5s", err)
			time.Sleep(5 * time.Second) // 24.0.5 on CI seems to have issues creating a realm when locking the table
		} else {
			break
		}
	}
	if err != nil {
		log.Fatalf("Unable to create new realm: %s", err)
	}

	return r
}

// Parallel FGAP v1 tests can race when Keycloak lazily creates the shared
// realm-management resource server and its token-exchange scope. Toggling
// permissions on the built-in account client creates both and removes the
// client-specific permissions before the tests start.
func initializeFGAPv1(ctx context.Context, realm string) {
	info, err := keycloakClient.GetServerInfo(ctx)
	if err != nil {
		log.Fatalf("Unable to check FGAP v1 support: %s", err)
	}
	for _, feature := range info.Features {
		if feature.Name != "ADMIN_FINE_GRAINED_AUTHZ" || !feature.Enabled {
			continue
		}
		client, err := keycloakClient.GetOpenidClientByClientIdSkipSecret(ctx, realm, "account")
		if err != nil {
			log.Fatalf("Unable to find the account client in realm %s: %s", realm, err)
		}
		if err := keycloakClient.EnableOpenidClientPermissions(ctx, realm, client.Id); err != nil {
			log.Fatalf("Unable to initialize FGAP v1 in realm %s: %s", realm, err)
		}
		if err := keycloakClient.DisableOpenidClientPermissions(ctx, realm, client.Id); err != nil {
			log.Fatalf("Unable to reset account client permissions in realm %s: %s", realm, err)
		}
		return
	}
}

func createFGAPv2TestRealm(testCtx context.Context) *keycloak.Realm {
	r := createTestRealm(testCtx)
	if fgapv2, err := keycloakClient.FGAPv2IsEnabled(testCtx); err == nil && fgapv2 {
		adminPermissionsEnabled := true
		r.AdminPermissionsEnabled = &adminPermissionsEnabled
		if err := keycloakClient.UpdateRealm(testCtx, r); err != nil {
			log.Fatalf("Unable to enable admin permissions on FGAPv2 test realm %s: %s", r.Realm, err)
		}
	}
	return r
}

func TestProvider(t *testing.T) {
	t.Parallel()

	if err := testAccProvider.InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}
}

func testAccPreCheck(t *testing.T) {
	helper.CheckRequiredEnvironmentVariables(t)
}
