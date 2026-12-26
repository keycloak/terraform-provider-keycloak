package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

func resourceKeycloakCustomIdentityProviderMapper() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceKeycloakCustomIdentityProviderMapperCreate,
		ReadContext:   resourceKeycloakCustomIdentityProviderMapperRead,
		UpdateContext: resourceKeycloakCustomIdentityProviderMapperUpdate,
		DeleteContext: resourceKeycloakCustomIdentityProviderMapperDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceKeycloakCustomIdentityProviderMapperImport,
		},
		Schema: map[string]*schema.Schema{
			"realm": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Realm Name",
			},
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "IDP Mapper Name",
			},
			"identity_provider_alias": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "IDP Alias",
			},
			"identity_provider_mapper": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "IDP Mapper Type",
			},
			"extra_config": {
				Type:     schema.TypeMap,
				Optional: true,
			},
		},
	}
}

func getCustomIdentityProviderMapperFromData(data *schema.ResourceData) *keycloak.CustomIdentityProviderMapper {
	return &keycloak.CustomIdentityProviderMapper{
		Id:                     data.Id(),
		Realm:                  data.Get("realm").(string),
		Name:                   data.Get("name").(string),
		IdentityProviderAlias:  data.Get("identity_provider_alias").(string),
		IdentityProviderMapper: data.Get("identity_provider_mapper").(string),
		Config: &keycloak.CustomIdentityProviderMapperConfig{
			ExtraConfig: getExtraConfigFromData(data),
		},
	}
}

func setCustomIdentityProviderMapperData(data *schema.ResourceData, identityProviderMapper *keycloak.CustomIdentityProviderMapper) {
	data.SetId(identityProviderMapper.Id)
	data.Set("realm", identityProviderMapper.Realm)
	data.Set("name", identityProviderMapper.Name)
	data.Set("identity_provider_alias", identityProviderMapper.IdentityProviderAlias)
	data.Set("identity_provider_mapper", identityProviderMapper.IdentityProviderMapper)

	setExtraConfigData(data, identityProviderMapper.Config.ExtraConfig)
}

func resourceKeycloakCustomIdentityProviderMapperCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	customIdentityProvider := getCustomIdentityProviderMapperFromData(data)

	err := keycloakClient.NewCustomIdentityProviderMapper(ctx, customIdentityProvider)
	if err != nil {
		return diag.FromErr(err)
	}

	setCustomIdentityProviderMapperData(data, customIdentityProvider)

	return resourceKeycloakCustomIdentityProviderMapperRead(ctx, data, meta)
}

func resourceKeycloakCustomIdentityProviderMapperRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	realm := data.Get("realm").(string)
	alias := data.Get("identity_provider_alias").(string)
	id := data.Id()

	customIdentityProvider, err := keycloakClient.GetCustomIdentityProviderMapper(ctx, realm, alias, id)
	if err != nil {
		return handleNotFoundError(ctx, err, data)
	}

	setCustomIdentityProviderMapperData(data, customIdentityProvider)

	return nil
}

func resourceKeycloakCustomIdentityProviderMapperUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	customIdentityProvider := getCustomIdentityProviderMapperFromData(data)

	err := keycloakClient.UpdateCustomIdentityProviderMapper(ctx, customIdentityProvider)
	if err != nil {
		return diag.FromErr(err)
	}

	setCustomIdentityProviderMapperData(data, customIdentityProvider)

	return nil
}

func resourceKeycloakCustomIdentityProviderMapperDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	realm := data.Get("realm").(string)
	alias := data.Get("identity_provider_alias").(string)
	id := data.Id()

	return diag.FromErr(keycloakClient.DeleteCustomIdentityProviderMapper(ctx, realm, alias, id))
}

func resourceKeycloakCustomIdentityProviderMapperImport(ctx context.Context, data *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	imported, err := resourceKeycloakIdentityProviderMapperImport(ctx, data, meta)
	if err != nil {
		return nil, err
	}

	realm := data.Get("realm").(string)
	alias := data.Get("identity_provider_alias").(string)

	customIdentityProvider, err := keycloakClient.GetCustomIdentityProviderMapper(ctx, realm, alias, data.Id())
	if keycloak.ErrorIs404(err) {
		// read runs after the import and tells Terraform that the mapper doesn't exist
		return imported, nil
	}
	if err != nil {
		return nil, err
	}

	// extra_config holds the whole config of this mapper, and read only keeps the keys that are already in the state.
	// the state is empty during an import, so all keys have to be added here.
	extraConfig := map[string]interface{}{}
	if customIdentityProvider.Config != nil {
		for k, v := range customIdentityProvider.Config.ExtraConfig {
			if s, ok := v.(string); ok && s != "" {
				extraConfig[k] = s
			}
		}
	}

	if err = data.Set("extra_config", extraConfig); err != nil {
		return nil, err
	}

	return imported, nil
}
