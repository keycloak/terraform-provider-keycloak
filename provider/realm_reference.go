package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

// Only resource types whose ID format explicitly includes the realm name may have their
// ID rewritten. Other composite IDs can start with a user or service-account ID.
type realmIDFormat int

const (
	opaqueID realmIDFormat = iota
	realmNameID
	realmPrefixedID
)

var resourceRealmIDFormats = map[string]realmIDFormat{
	"keycloak_authentication_bindings":                           realmNameID,
	"keycloak_default_groups":                                    realmPrefixedID,
	"keycloak_generic_client_role_mapper":                        realmPrefixedID,
	"keycloak_generic_role_mapper":                               realmPrefixedID,
	"keycloak_group_admin_permissions":                           realmPrefixedID,
	"keycloak_group_memberships":                                 realmPrefixedID,
	"keycloak_group_permissions":                                 realmPrefixedID,
	"keycloak_group_roles":                                       realmPrefixedID,
	"keycloak_identity_provider_token_exchange_scope_permission": realmPrefixedID,
	"keycloak_openid_client_admin_permissions":                   realmPrefixedID,
	"keycloak_openid_client_default_scopes":                      realmPrefixedID,
	"keycloak_openid_client_optional_scopes":                     realmPrefixedID,
	"keycloak_openid_client_permissions":                         realmPrefixedID,
	"keycloak_organization_admin_permissions":                    realmPrefixedID,
	"keycloak_organization_memberships":                          realmPrefixedID,
	"keycloak_realm_client_policy_profile":                       realmPrefixedID,
	"keycloak_realm_client_policy_profile_policy":                realmPrefixedID,
	"keycloak_realm_default_client_scopes":                       realmNameID,
	"keycloak_realm_events":                                      realmNameID,
	"keycloak_realm_localization":                                realmPrefixedID,
	"keycloak_realm_optional_client_scopes":                      realmNameID,
	"keycloak_realm_user_profile":                                realmNameID,
	"keycloak_required_action":                                   realmPrefixedID,
	"keycloak_role_admin_permissions":                            realmPrefixedID,
	"keycloak_saml_client_default_scopes":                        realmPrefixedID,
	"keycloak_user_groups":                                       realmPrefixedID,
	"keycloak_user_otp_credential":                               realmPrefixedID,
	"keycloak_user_roles":                                        realmPrefixedID,
	"keycloak_users_admin_permissions":                           realmPrefixedID,
	"keycloak_users_permissions":                                 realmNameID,
}

// Resources that live inside a realm identify it with realm_id (a few use "realm"), which is the realm's name. A
// realm can be renamed, but its internal id never changes. withRealmInternalId adds an optional
// realm_internal_id attribute (typically keycloak_realm.x.internal_id) to such resources. Keycloak's admin
// API only addresses realms by name, so the realm_internal_id is resolved to the current name before each
// create, read, update and delete. A resource that uses realm_internal_id is therefore not replaced when
// its realm is renamed.
//
// The wrapper is applied to the whole resources map, so individual resources need no changes.
func withRealmInternalId(resource *schema.Resource, format realmIDFormat) {
	addRealmInternalId(resource, true, format)
}

// withRealmInternalIdDataSource does the same for data sources. They are read at plan time, so after
// renaming a realm a data source that is still configured with the new name fails to find it
// until the rename has been applied; with realm_internal_id it resolves the realm that exists now.
func withRealmInternalIdDataSource(dataSource *schema.Resource) {
	addRealmInternalId(dataSource, false, opaqueID)
}

func addRealmInternalId(resource *schema.Resource, writable bool, format realmIDFormat) {
	realmField := ""
	for _, field := range []string{"realm_id", "realm"} {
		if s, ok := resource.Schema[field]; ok && s.Type == schema.TypeString && s.Required {
			realmField = field
			break
		}
	}
	if realmField == "" {
		return
	}

	realmId := resource.Schema[realmField]

	// the realm name becomes computed so it can be derived from realm_internal_id; it is kept in sync on every read
	exactlyOneOf := []string{realmField, "realm_internal_id"}
	realmId.Required = false
	realmId.Optional = true
	realmId.Computed = true
	// the stored realm_internal_id would otherwise win over an edited realm name, and a resource cannot move to another realm anyway
	realmId.ForceNew = writable || realmId.ForceNew
	realmId.ExactlyOneOf = exactlyOneOf

	resource.Schema["realm_internal_id"] = &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		Computed:     true,
		ForceNew:     writable,
		ExactlyOneOf: exactlyOneOf,
		Description:  "The internal id of the realm, as an alternative to realm_id. Unlike the realm name, it does not change when the realm is renamed.",
	}

	if writable {
		resource.CustomizeDiff = withRealmInternalIdDiff(realmField, resource.CustomizeDiff)
	}

	if resource.CreateContext != nil {
		resource.CreateContext = withRealmReference(realmField, resource.CreateContext, false, format)
	}
	if resource.ReadContext != nil {
		resource.ReadContext = withRealmReference(realmField, resource.ReadContext, writable, format)
	}
	if resource.UpdateContext != nil {
		resource.UpdateContext = withRealmReference(realmField, resource.UpdateContext, false, format)
	}
	if resource.DeleteContext != nil {
		deleteContext := resource.DeleteContext
		resource.DeleteContext = func(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
			if err := resolveRealmIdFromInternalId(ctx, meta.(*keycloak.KeycloakClient), data, realmField); err != nil {
				if keycloak.ErrorIs404(err) {
					return nil // the realm is gone, and so is everything in it
				}
				return diag.FromErr(err)
			}

			return deleteContext(ctx, data, meta)
		}
	}
}

func withRealmReference(realmField string, next func(context.Context, *schema.ResourceData, interface{}) diag.Diagnostics, removeIfRealmGone bool, format realmIDFormat) func(context.Context, *schema.ResourceData, interface{}) diag.Diagnostics {
	return func(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
		keycloakClient := meta.(*keycloak.KeycloakClient)
		previousName := data.Get(realmField).(string)

		if err := resolveRealmIdFromInternalId(ctx, keycloakClient, data, realmField); err != nil {
			// a resource whose realm is gone is gone too; a data source must report it
			if removeIfRealmGone {
				return handleNotFoundError(ctx, err, data)
			}
			return diag.FromErr(err)
		}

		diags := next(ctx, data, meta)
		if diags.HasError() || data.Id() == "" {
			return diags
		}

		if err := setRealmInternalId(ctx, keycloakClient, data, realmField); err != nil {
			return append(diags, diag.FromErr(err)...)
		}

		renameRealmInId(data, previousName, data.Get(realmField).(string), format)

		return diags
	}
}

// resolveRealmIdFromInternalId points realm_id at the current name of the realm that realm_internal_id refers to.
// Resources that only know realm_id are left alone.
func resolveRealmIdFromInternalId(ctx context.Context, keycloakClient *keycloak.KeycloakClient, data *schema.ResourceData, realmField string) error {
	realmInternalId := data.Get("realm_internal_id").(string)
	if realmInternalId == "" {
		return nil
	}

	// The stored name is only a hint to avoid listing the realms. It is never used without checking that it
	// still belongs to this internal id: after a rename the old name may belong to an unrelated realm.
	realmName, err := keycloakClient.GetRealmNameByInternalId(ctx, realmInternalId, data.Get(realmField).(string))
	if err != nil {
		return err
	}

	return data.Set(realmField, realmName)
}

// setRealmInternalId fills in realm_internal_id for resources that were configured with realm_id only. This is
// best effort: an account that may manage a realm's contents but not view the realm itself gets no
// realm id from Keycloak, and that must not break resources that never asked for realm_internal_id.
func setRealmInternalId(ctx context.Context, keycloakClient *keycloak.KeycloakClient, data *schema.ResourceData, realmField string) error {
	if data.Get("realm_internal_id").(string) != "" {
		return nil
	}

	realmInternalId, err := keycloakClient.GetRealmInternalId(ctx, data.Get(realmField).(string))
	if err != nil || realmInternalId == "" {
		return nil
	}

	return data.Set("realm_internal_id", realmInternalId)
}

// realmNameOrIdPrefix is for the few resources whose id starts with the realm name. The id keeps the
// name the realm had when the resource was created, so prefer realm_id, which follows a rename.
func realmNameOrIdPrefix(data *schema.ResourceData, idPrefix string) string {
	if realmId := data.Get("realm_id").(string); realmId != "" {
		return realmId
	}

	return idPrefix
}

// withRealmInternalIdDiff guards the move from realm_id to realm_internal_id on an existing resource. When the
// state has no realm_internal_id (Keycloak hides realm ids from accounts without the view-realm role), the
// configured internal id looks like a different realm and would replace the resource. If it resolves to
// the realm the resource is already in, nothing changes; if it cannot be resolved, fail instead of
// replacing something that may hold data.
func withRealmInternalIdDiff(realmField string, next schema.CustomizeDiffFunc) schema.CustomizeDiffFunc {
	return func(ctx context.Context, diff *schema.ResourceDiff, meta interface{}) error {
		if keycloakClient, ok := meta.(*keycloak.KeycloakClient); ok && keycloakClient != nil && diff.Id() != "" && diff.HasChange("realm_internal_id") {
			oldInternalId, newInternalId := diff.GetChange("realm_internal_id")
			if oldInternalId.(string) == "" && newInternalId.(string) != "" && diff.NewValueKnown("realm_internal_id") {
				realmName, err := keycloakClient.GetRealmNameByInternalId(ctx, newInternalId.(string), diff.Get(realmField).(string))
				if err != nil {
					return err
				}

				if realmName == diff.Get(realmField).(string) {
					if err := diff.Clear("realm_internal_id"); err != nil {
						return err
					}
				}
			}
		}

		if next != nil {
			return next(ctx, diff, meta)
		}

		return nil
	}
}

// renameRealmInId keeps an id like "<realm>/<something>" in line with the realm after it was renamed.
func renameRealmInId(data *schema.ResourceData, previousName string, currentName string, format realmIDFormat) {
	if previousName == "" || currentName == "" || previousName == currentName {
		return
	}

	if format == realmNameID && data.Id() == previousName {
		data.SetId(currentName)

		return
	}

	if id := data.Id(); format == realmPrefixedID && strings.HasPrefix(id, previousName+"/") {
		data.SetId(currentName + strings.TrimPrefix(id, previousName))
	}
}

// realmNameOrId is the realm of a resource that is identified by its realm: realm_id follows a rename, the id
// is only the name the realm had when the resource was created.
func realmNameOrId(data *schema.ResourceData) string {
	if realmId := data.Get("realm_id").(string); realmId != "" {
		return realmId
	}

	return data.Id()
}
