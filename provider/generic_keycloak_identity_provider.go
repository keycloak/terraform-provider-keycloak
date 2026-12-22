package provider

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
	"github.com/keycloak/terraform-provider-keycloak/keycloak/types"
)

var syncModes = []string{
	"IMPORT",
	"FORCE",
	"LEGACY",
}

type identityProviderDataGetterFunc func(data *schema.ResourceData, keycloakVersion *version.Version) (*keycloak.IdentityProvider, error)
type identityProviderDataSetterFunc func(data *schema.ResourceData, identityProvider *keycloak.IdentityProvider, keycloakVersion *version.Version) error

func resourceKeycloakIdentityProvider() *schema.Resource {
	return &schema.Resource{
		DeleteContext: resourceKeycloakIdentityProviderDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceKeycloakIdentityProviderImport,
		},
		Schema: map[string]*schema.Schema{
			"alias": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The alias uniquely identifies an identity provider and it is also used to build the redirect uri.",
			},
			"realm": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Realm Name",
			},
			"internal_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Internal Identity Provider Id",
			},
			"display_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "",
				Description: "Friendly name for Identity Providers.",
			},
			"enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Enable/disable this identity provider.",
			},
			"store_token": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Enable/disable if tokens must be stored after authenticating users.",
			},
			"add_read_token_role_on_create": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				ForceNew:    true,
				Description: "Enable/disable if new users can read any stored tokens. This assigns the broker.read-token role.",
			},
			"authenticate_by_default": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Enable/disable authenticate users by default.",
			},
			"link_only": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "If true, users cannot log in through this provider.  They can only link to this provider.  This is useful if you don't want to allow login from the provider, but want to integrate with a provider",
			},
			"trust_email": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "If enabled then email provided by this provider is not verified even if verification is enabled for the realm.",
			},
			"first_broker_login_flow_alias": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "first broker login",
				Description: "Alias of authentication flow, which is triggered after first login with this identity provider. Term 'First Login' means that there is not yet existing Keycloak account linked with the authenticated identity provider account.",
			},
			"post_broker_login_flow_alias": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "",
				Description: "Alias of authentication flow, which is triggered after each login with this identity provider. Useful if you want additional verification of each user authenticated with this identity provider (for example OTP). Leave this empty if you don't want any additional authenticators to be triggered after login with this identity provider. Also note, that authenticator implementations must assume that user is already set in ClientSession as identity provider already set it.",
			},
			"organization_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "ID of organization with which this identity is linked.",
			},
			// all schema values below this point will be configuration values that are shared among all identity providers
			"extra_config": {
				Type:             schema.TypeMap,
				Optional:         true,
				ValidateDiagFunc: validateExtraConfig(reflect.ValueOf(&keycloak.IdentityProviderConfig{}).Elem()),
			},
			"gui_order": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "",
				Description: "GUI Order",
			},
			"sync_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "LEGACY",
				ValidateFunc: validation.StringInSlice(syncModes, false),
				Description:  "Sync Mode",
			},
			"org_redirect_mode_email_matches": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"org_domain": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"allow_admin_role_mapping": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Allow identity provider mappers to grant administrative roles, either directly or through group membership. Requires Keycloak 26.8 or later, and the manage-realm permission to enable.",
			},
		},
	}
}

func getIdentityProviderFromData(data *schema.ResourceData, keycloakVersion *version.Version) (*keycloak.IdentityProvider, *keycloak.IdentityProviderConfig) {
	// some identity provider config is shared among all identity providers, so this default config will be used as a base to merge extra config into
	defaultIdentityProviderConfig := &keycloak.IdentityProviderConfig{
		GuiOrder:                    data.Get("gui_order").(string),
		SyncMode:                    data.Get("sync_mode").(string),
		OrgDomain:                   data.Get("org_domain").(string),
		AllowAdminRoleMapping:       types.KeycloakBoolQuoted(data.Get("allow_admin_role_mapping").(bool)),
		OrgRedirectModeEmailMatches: types.KeycloakBoolQuoted(data.Get("org_redirect_mode_email_matches").(bool)),
		ExtraConfig:                 getExtraConfigFromData(data),
	}

	identityProvider := &keycloak.IdentityProvider{
		Realm:                     data.Get("realm").(string),
		Alias:                     data.Get("alias").(string),
		DisplayName:               data.Get("display_name").(string),
		Enabled:                   data.Get("enabled").(bool),
		StoreToken:                data.Get("store_token").(bool),
		AddReadTokenRoleOnCreate:  data.Get("add_read_token_role_on_create").(bool),
		AuthenticateByDefault:     data.Get("authenticate_by_default").(bool),
		LinkOnly:                  data.Get("link_only").(bool),
		TrustEmail:                data.Get("trust_email").(bool),
		FirstBrokerLoginFlowAlias: data.Get("first_broker_login_flow_alias").(string),
		PostBrokerLoginFlowAlias:  data.Get("post_broker_login_flow_alias").(string),
		OrganizationId:            data.Get("organization_id").(string),
		InternalId:                data.Get("internal_id").(string),
		HideOnLogin:               data.Get("hide_on_login_page").(bool),
	}

	return identityProvider, defaultIdentityProviderConfig
}

func setIdentityProviderData(data *schema.ResourceData, identityProvider *keycloak.IdentityProvider, keycloakVersion *version.Version) {
	data.SetId(identityProvider.Alias)

	data.Set("internal_id", identityProvider.InternalId)
	data.Set("realm", identityProvider.Realm)
	data.Set("alias", identityProvider.Alias)
	data.Set("display_name", identityProvider.DisplayName)
	data.Set("enabled", identityProvider.Enabled)
	data.Set("store_token", identityProvider.StoreToken)
	data.Set("add_read_token_role_on_create", identityProvider.AddReadTokenRoleOnCreate)
	data.Set("authenticate_by_default", identityProvider.AuthenticateByDefault)
	data.Set("link_only", identityProvider.LinkOnly)
	data.Set("trust_email", identityProvider.TrustEmail)
	data.Set("first_broker_login_flow_alias", identityProvider.FirstBrokerLoginFlowAlias)
	data.Set("post_broker_login_flow_alias", identityProvider.PostBrokerLoginFlowAlias)
	data.Set("organization_id", identityProvider.OrganizationId)
	data.Set("hide_on_login_page", identityProvider.HideOnLogin)

	// identity provider config
	data.Set("gui_order", identityProvider.Config.GuiOrder)
	data.Set("sync_mode", identityProvider.Config.SyncMode)
	data.Set("org_domain", identityProvider.Config.OrgDomain)
	data.Set("allow_admin_role_mapping", identityProvider.Config.AllowAdminRoleMapping)
	data.Set("org_redirect_mode_email_matches", identityProvider.Config.OrgRedirectModeEmailMatches)
	setExtraConfigData(data, identityProvider.Config.ExtraConfig)
}

func resourceKeycloakIdentityProviderDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	realm := data.Get("realm").(string)
	alias := data.Get("alias").(string)

	return diag.FromErr(keycloakClient.DeleteIdentityProvider(ctx, realm, alias))
}

func resourceKeycloakIdentityProviderImport(_ context.Context, d *schema.ResourceData, _ interface{}) ([]*schema.ResourceData, error) {
	parts := strings.Split(d.Id(), "/")

	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return nil, fmt.Errorf("Invalid import. Supported import formats: {{realm}}/{{identityProviderAlias}}")
	}

	d.Set("realm", parts[0])
	d.Set("alias", parts[1])
	d.SetId(parts[1])

	return []*schema.ResourceData{d}, nil
}

func resourceKeycloakIdentityProviderCreate(getIdentityProviderFromData identityProviderDataGetterFunc, setDataFromIdentityProvider identityProviderDataSetterFunc) func(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	return func(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
		keycloakClient := meta.(*keycloak.KeycloakClient)
		keycloakVersion, err := keycloakClient.Version(ctx)
		if err != nil {
			return diag.FromErr(err)
		}

		identityProvider, err := getIdentityProviderFromData(data, keycloakVersion)
		if err != nil {
			return diag.FromErr(err)
		}

		if keycloakVersion.GreaterThanOrEqual(keycloak.Version_26_8.AsVersion()) {
			if err := keycloakClient.ValidateLegacyIdentityProviderOrganization(ctx, identityProvider); err != nil {
				return diag.FromErr(err)
			}
			if err := keycloakClient.NewIdentityProvider(ctx, identityProvider); err != nil {
				return diag.FromErr(err)
			}
			// Record the IdP immediately so Terraform can recover or destroy it if
			// one of the subsequent association/routing requests fails.
			data.SetId(identityProvider.Alias)
			// Persist provider-specific defaults (such as Facebook's alias) before
			// Read or cleanup uses the resource attributes to address the IdP.
			if err := setDataFromIdentityProvider(data, identityProvider, keycloakVersion); err != nil {
				return diag.FromErr(err)
			}
			if err := keycloakClient.ReconcileLegacyIdentityProviderOrganization(ctx, identityProvider, ""); err != nil {
				return diag.FromErr(err)
			}
			return resourceKeycloakIdentityProviderRead(setDataFromIdentityProvider)(ctx, data, meta)
		}

		organization_id := identityProvider.OrganizationId
		identityProvider.OrganizationId = ""

		if err = keycloakClient.NewIdentityProvider(ctx, identityProvider); err != nil {
			return diag.FromErr(err)
		}
		if err = setDataFromIdentityProvider(data, identityProvider, keycloakVersion); err != nil {
			return diag.FromErr(err)
		}

		if organization_id != "" {
			identityProvider.OrganizationId = organization_id
			if err = setDataFromIdentityProvider(data, identityProvider, keycloakVersion); err != nil {
				return diag.FromErr(err)
			}

			err = keycloakClient.LinkIdentityProviderWithOrganization(ctx, identityProvider.Realm, identityProvider.Alias, identityProvider.OrganizationId)
			if err != nil {
				return diag.FromErr(err)
			}

			if err = keycloakClient.UpdateIdentityProvider(ctx, identityProvider); err != nil {
				return diag.FromErr(err)
			}
		}

		return resourceKeycloakIdentityProviderRead(setDataFromIdentityProvider)(ctx, data, meta)
	}
}

func resourceKeycloakIdentityProviderRead(setDataFromIdentityProvider identityProviderDataSetterFunc) func(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	return func(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
		keycloakClient := meta.(*keycloak.KeycloakClient)
		keycloakVersion, err := keycloakClient.Version(ctx)
		if err != nil {
			return diag.FromErr(err)
		}
		realm := data.Get("realm").(string)
		alias := data.Get("alias").(string)
		identityProvider, err := keycloakClient.GetIdentityProviderForOrganization(ctx, realm, alias,
			data.Get("organization_id").(string), data.Get("org_domain").(string))
		if err != nil {
			return handleNotFoundError(ctx, err, data)
		}

		return diag.FromErr(setDataFromIdentityProvider(data, identityProvider, keycloakVersion))
	}
}

func resourceKeycloakIdentityProviderUpdate(getIdentityProviderFromData identityProviderDataGetterFunc, setDataFromIdentityProvider identityProviderDataSetterFunc) func(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	return func(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
		keycloakClient := meta.(*keycloak.KeycloakClient)
		keycloakVersion, err := keycloakClient.Version(ctx)
		if err != nil {
			return diag.FromErr(err)
		}
		identityProvider, err := getIdentityProviderFromData(data, keycloakVersion)
		if err != nil {
			return diag.FromErr(err)
		}

		if keycloakVersion.GreaterThanOrEqual(keycloak.Version_26_8.AsVersion()) {
			oldOrganization, _ := data.GetChange("organization_id")
			oldDomain, _ := data.GetChange("org_domain")

			// Each failure keeps in state the old organization, if the update did not remove its link.
			failed := func(err error) diag.Diagnostics {
				diags := diag.FromErr(err)
				if setErr := keepIdentityProviderOrganizationAfterFailedUpdate(ctx, keycloakClient, data, identityProvider, oldOrganization.(string)); setErr != nil {
					diags = append(diags, diag.FromErr(setErr)...)
				}
				return diags
			}

			current, err := keycloakClient.GetIdentityProviderForOrganization(ctx, identityProvider.Realm, identityProvider.Alias,
				oldOrganization.(string), oldDomain.(string))
			if err != nil {
				return failed(err)
			}
			if err := keycloakClient.ValidateLegacyIdentityProviderOrganization(ctx, identityProvider); err != nil {
				return failed(err)
			}
			// Preserve the existing secret when a write-only secret is unchanged.
			if identityProvider.Config != nil && current.Config != nil &&
				identityProvider.Config.ClientSecret == "" && current.Config.ClientSecret != "" {
				identityProvider.Config.ClientSecret = current.Config.ClientSecret
			}
			if err := keycloakClient.UpdateIdentityProvider(ctx, identityProvider); err != nil {
				return failed(err)
			}
			if err := keycloakClient.ReconcileLegacyIdentityProviderOrganization(ctx, identityProvider, oldOrganization.(string)); err != nil {
				return failed(err)
			}
			return resourceKeycloakIdentityProviderRead(setDataFromIdentityProvider)(ctx, data, meta)
		}

		currentIdentityProvider, err := keycloakClient.GetIdentityProvider(ctx, identityProvider.Realm, identityProvider.Alias)
		if err != nil {
			return diag.FromErr(err)
		}

		if currentIdentityProvider.OrganizationId != "" && data.HasChange("organization_id") {
			err = keycloakClient.UnlinkIdentityProviderFromOrganization(ctx, identityProvider.Realm, identityProvider.Alias, currentIdentityProvider.OrganizationId)
		}
		if err != nil {
			return diag.FromErr(err)
		}

		if identityProvider.OrganizationId != "" && data.HasChange("organization_id") {
			err = keycloakClient.LinkIdentityProviderWithOrganization(ctx, identityProvider.Realm, identityProvider.Alias, identityProvider.OrganizationId)
		}
		if err != nil {
			return diag.FromErr(err)
		}

		// Keycloak clears clientSecret when it is absent from the PUT body.
		// Preserve the existing value (returned by Keycloak as "**********") so
		// updates that don't rotate the write-only secret don't accidentally wipe it.
		if identityProvider.Config != nil && currentIdentityProvider.Config != nil &&
			identityProvider.Config.ClientSecret == "" && currentIdentityProvider.Config.ClientSecret != "" {
			identityProvider.Config.ClientSecret = currentIdentityProvider.Config.ClientSecret
		}

		err = keycloakClient.UpdateIdentityProvider(ctx, identityProvider)
		if err != nil {
			return diag.FromErr(err)
		}

		return diag.FromErr(setDataFromIdentityProvider(data, identityProvider, keycloakVersion))
	}
}

// keepIdentityProviderOrganizationAfterFailedUpdate keeps the old organization_id in state when an update
// that changes it fails and the old link is still there. The SDK otherwise saves the planned value, and on
// Keycloak 26.8 or later a refresh reads only the link in state, so the old link would never be removed.
func keepIdentityProviderOrganizationAfterFailedUpdate(ctx context.Context, keycloakClient *keycloak.KeycloakClient, data *schema.ResourceData, identityProvider *keycloak.IdentityProvider, oldOrganizationId string) error {
	if oldOrganizationId == "" || oldOrganizationId == identityProvider.OrganizationId {
		return nil
	}

	// When this read fails too, the old organization_id stays: a refresh removes it if it is not linked.
	link, err := keycloakClient.GetOrganizationIdentityProvider(ctx, identityProvider.Realm, oldOrganizationId, identityProvider.Alias)
	if err == nil && link == nil {
		return nil
	}

	return data.Set("organization_id", oldOrganizationId)
}
