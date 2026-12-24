package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

func resourceKeycloakAuthenticationBindings() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceKeycloakAuthenticationBindingsCreate,
		ReadContext:   resourceKeycloakAuthenticationBindingsRead,
		DeleteContext: resourceKeycloakAuthenticationBindingsDelete,
		UpdateContext: resourceKeycloakAuthenticationBindingsUpdate,
		Importer: &schema.ResourceImporter{
			StateContext: resourceKeycloakAuthenticationBindingsImport,
		},
		Schema: map[string]*schema.Schema{
			"realm_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"browser_flow": {
				Type:        schema.TypeString,
				Description: "Which flow should be used for BrowserFlow",
				Optional:    true,
				Computed:    true,
			},
			"registration_flow": {
				Type:        schema.TypeString,
				Description: "Which flow should be used for RegistrationFlow",
				Optional:    true,
				Computed:    true,
			},
			"direct_grant_flow": {
				Type:        schema.TypeString,
				Description: "Which flow should be used for DirectGrantFlow",
				Optional:    true,
				Computed:    true,
			},
			"reset_credentials_flow": {
				Type:        schema.TypeString,
				Description: "Which flow should be used for ResetCredentialsFlow",
				Optional:    true,
				Computed:    true,
			},
			"client_authentication_flow": {
				Type:        schema.TypeString,
				Description: "Which flow should be used for ClientAuthenticationFlow",
				Optional:    true,
				Computed:    true,
			},
			"docker_authentication_flow": {
				Type:        schema.TypeString,
				Description: "Which flow should be used for DockerAuthenticationFlow",
				Optional:    true,
				Computed:    true,
			},
			"first_broker_login_flow": {
				Type:        schema.TypeString,
				Description: "Which flow should be used for FirstBrokerLoginFlow",
				Optional:    true,
				Computed:    true,
			},
		},
	}
}

func setAuthenticationBindingsData(data *schema.ResourceData, realm *keycloak.Realm, keycloakVersion *version.Version) {
	data.SetId(realm.Realm)
	data.Set("browser_flow", realm.BrowserFlow)
	data.Set("registration_flow", realm.RegistrationFlow)
	data.Set("direct_grant_flow", realm.DirectGrantFlow)
	data.Set("reset_credentials_flow", realm.ResetCredentialsFlow)
	data.Set("client_authentication_flow", realm.ClientAuthenticationFlow)
	data.Set("docker_authentication_flow", realm.DockerAuthenticationFlow)
	data.Set("first_broker_login_flow", realm.FirstBrokerLoginFlow)
}

func resetAuthenticationBindingsForRealm(realm *keycloak.Realm, keycloakVersion *version.Version) {
	realm.BrowserFlow = stringPointer("browser")
	realm.RegistrationFlow = stringPointer("registration")
	realm.DirectGrantFlow = stringPointer("direct grant")
	realm.ResetCredentialsFlow = stringPointer("reset credentials")
	realm.ClientAuthenticationFlow = stringPointer("clients")
	realm.DockerAuthenticationFlow = stringPointer("docker auth")
	realm.FirstBrokerLoginFlow = stringPointer("first broker login")
}

// The flow bindings are fields of the realm, and Keycloak can only replace a realm as a whole. The
// bindings therefore take the same lock as keycloak_realm before they read the realm, and send back
// everything they read, including its attributes.
func lockAuthenticationBindingsRealm(ctx context.Context, keycloakClient *keycloak.KeycloakClient, data *schema.ResourceData, realmName string) (func(), error) {
	// realm_internal_id is added to the schema when the provider is built; it is empty until the first read
	realmInternalId, _ := data.Get("realm_internal_id").(string)

	return lockRealmUpdate(ctx, keycloakClient, realmInternalId, realmName)
}

func resourceKeycloakAuthenticationBindingsCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)
	keycloakVersion, err := keycloakClient.Version(ctx)
	if err != nil {
		return diag.FromErr(err)
	}

	unlock, err := lockAuthenticationBindingsRealm(ctx, keycloakClient, data, data.Get("realm_id").(string))
	if err != nil {
		return diag.FromErr(err)
	}
	defer unlock()

	realm, err := getRealmForUpdate(ctx, keycloakClient, data.Get("realm_id").(string))
	if err != nil {
		return diag.FromErr(err)
	}

	setRealmFlowBindings(data, realm, keycloakVersion)

	err = keycloakClient.ValidateRealm(ctx, realm)
	if err != nil {
		return diag.FromErr(err)
	}

	err = keycloakClient.UpdateRealm(ctx, realm)
	if err != nil {
		return diag.FromErr(err)
	}

	realm, err = keycloakClient.GetRealm(ctx, realm.Realm)
	if err != nil {
		return diag.FromErr(err)
	}

	setAuthenticationBindingsData(data, realm, keycloakVersion)

	return resourceKeycloakAuthenticationBindingsRead(ctx, data, meta)
}

func resourceKeycloakAuthenticationBindingsRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)
	keycloakVersion, err := keycloakClient.Version(ctx)
	if err != nil {
		return diag.FromErr(err)
	}

	realm, err := keycloakClient.GetRealm(ctx, realmNameOrId(data))
	if err != nil {
		return handleNotFoundError(ctx, err, data)
	}

	setAuthenticationBindingsData(data, realm, keycloakVersion)

	return nil
}

func resourceKeycloakAuthenticationBindingsDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)
	keycloakVersion, err := keycloakClient.Version(ctx)
	if err != nil {
		return diag.FromErr(err)
	}

	unlock, err := lockAuthenticationBindingsRealm(ctx, keycloakClient, data, realmNameOrId(data))
	if err != nil {
		return diag.FromErr(err)
	}
	defer unlock()

	realm, err := getRealmForUpdate(ctx, keycloakClient, realmNameOrId(data))
	if err != nil {
		return diag.FromErr(err)
	}

	resetAuthenticationBindingsForRealm(realm, keycloakVersion)

	err = keycloakClient.UpdateRealm(ctx, realm)
	if err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceKeycloakAuthenticationBindingsUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)
	keycloakVersion, err := keycloakClient.Version(ctx)
	if err != nil {
		return diag.FromErr(err)
	}

	unlock, err := lockAuthenticationBindingsRealm(ctx, keycloakClient, data, realmNameOrId(data))
	if err != nil {
		return diag.FromErr(err)
	}
	defer unlock()

	realm, err := getRealmForUpdate(ctx, keycloakClient, realmNameOrId(data))
	if err != nil {
		return diag.FromErr(err)
	}

	setRealmFlowBindings(data, realm, keycloakVersion)

	err = keycloakClient.ValidateRealm(ctx, realm)
	if err != nil {
		return diag.FromErr(err)
	}

	err = keycloakClient.UpdateRealm(ctx, realm)
	if err != nil {
		return diag.FromErr(err)
	}

	setAuthenticationBindingsData(data, realm, keycloakVersion)

	return resourceKeycloakAuthenticationBindingsRead(ctx, data, meta)
}

func resourceKeycloakAuthenticationBindingsImport(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	realmId := d.Id()
	if realmId == "" || strings.Contains(realmId, "/") {
		return nil, fmt.Errorf("Invalid import. Supported import format: {{realmId}}.")
	}

	if _, err := keycloakClient.GetRealm(ctx, realmId); err != nil {
		return nil, err
	}

	d.Set("realm_id", realmId)
	d.SetId(realmId)

	return []*schema.ResourceData{d}, nil
}
