package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

type authenticationFlowBindingOverridesFromAPI struct {
	BrowserId     string
	DirectGrantId string
}

func authenticationFlowBindingOverridesFromAPIEmpty(overrides authenticationFlowBindingOverridesFromAPI) bool {
	return overrides.BrowserId == "" && overrides.DirectGrantId == ""
}

func authenticationFlowBindingOverridesFromConfig(m map[string]interface{}) (browserID, browserAlias, directGrantID, directGrantAlias string) {
	if m == nil {
		return
	}
	browserID, _ = m["browser_id"].(string)
	browserAlias, _ = m["browser_alias"].(string)
	directGrantID, _ = m["direct_grant_id"].(string)
	directGrantAlias, _ = m["direct_grant_alias"].(string)
	return
}

func authenticationFlowBindingOverridesFromResourceData(data *schema.ResourceData) (browserID, browserAlias, directGrantID, directGrantAlias string, ok bool) {
	v, exists := data.GetOk("authentication_flow_binding_overrides")
	if !exists {
		return
	}
	set := v.(*schema.Set)
	if set.Len() == 0 {
		return
	}
	m := set.List()[0].(map[string]interface{})
	browserID, browserAlias, directGrantID, directGrantAlias = authenticationFlowBindingOverridesFromConfig(m)
	return browserID, browserAlias, directGrantID, directGrantAlias, true
}

func validateAuthenticationFlowBindingOverridesDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	v := d.Get("authentication_flow_binding_overrides")
	if v == nil {
		return nil
	}
	set := v.(*schema.Set)
	if set.Len() == 0 {
		return nil
	}
	m := set.List()[0].(map[string]interface{})
	browserID, browserAlias, directGrantID, directGrantAlias := authenticationFlowBindingOverridesFromConfig(m)

	if browserID != "" && browserAlias != "" {
		return fmt.Errorf("`authentication_flow_binding_overrides.browser_id` conflicts with `authentication_flow_binding_overrides.browser_alias`")
	}
	if directGrantID != "" && directGrantAlias != "" {
		return fmt.Errorf("`authentication_flow_binding_overrides.direct_grant_id` conflicts with `authentication_flow_binding_overrides.direct_grant_alias`")
	}
	return nil
}

func setAuthenticationFlowBindingOverridesState(ctx context.Context, keycloakClient *keycloak.KeycloakClient, realmID string, data *schema.ResourceData, overrides authenticationFlowBindingOverridesFromAPI) error {
	if authenticationFlowBindingOverridesFromAPIEmpty(overrides) {
		return data.Set("authentication_flow_binding_overrides", nil)
	}

	_, browserAlias, _, directGrantAlias, _ := authenticationFlowBindingOverridesFromResourceData(data)
	useBrowserAlias := browserAlias != ""
	useDirectGrantAlias := directGrantAlias != ""

	settings := make(map[string]interface{})

	if overrides.BrowserId != "" {
		if useBrowserAlias {
			flow, err := keycloakClient.GetAuthenticationFlow(ctx, realmID, overrides.BrowserId)
			if err != nil {
				return fmt.Errorf("error looking up browser authentication flow %q: %w", overrides.BrowserId, err)
			}
			settings["browser_alias"] = flow.Alias
			settings["browser_id"] = ""
		} else {
			settings["browser_id"] = overrides.BrowserId
			settings["browser_alias"] = ""
		}
	} else {
		settings["browser_id"] = ""
		settings["browser_alias"] = ""
	}

	if overrides.DirectGrantId != "" {
		if useDirectGrantAlias {
			flow, err := keycloakClient.GetAuthenticationFlow(ctx, realmID, overrides.DirectGrantId)
			if err != nil {
				return fmt.Errorf("error looking up direct grant authentication flow %q: %w", overrides.DirectGrantId, err)
			}
			settings["direct_grant_alias"] = flow.Alias
			settings["direct_grant_id"] = ""
		} else {
			settings["direct_grant_id"] = overrides.DirectGrantId
			settings["direct_grant_alias"] = ""
		}
	} else {
		settings["direct_grant_id"] = ""
		settings["direct_grant_alias"] = ""
	}

	return data.Set("authentication_flow_binding_overrides", []interface{}{settings})
}
