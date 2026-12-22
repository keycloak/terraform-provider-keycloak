package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

func resourceKeycloakAuthenticationExecutionRequirement() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceKeycloakAuthenticationExecutionRequirementCreate,
		ReadContext:   resourceKeycloakAuthenticationExecutionRequirementRead,
		DeleteContext: resourceKeycloakAuthenticationExecutionRequirementDelete,
		UpdateContext: resourceKeycloakAuthenticationExecutionRequirementUpdate,
		Importer: &schema.ResourceImporter{
			StateContext: resourceKeycloakAuthenticationExecutionRequirementImport,
		},
		CustomizeDiff: customizeDiffAuthenticationExecutionRequirement,
		Schema: map[string]*schema.Schema{
			"realm_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"parent_flow_alias": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The alias of the flow or subflow that directly contains the execution or subflow.",
			},
			"subflow_alias": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ExactlyOneOf: []string{"subflow_alias", "authenticator"},
				Description:  "The alias of the existing subflow to manage.",
			},
			"authenticator": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ExactlyOneOf: []string{"subflow_alias", "authenticator"},
				Description:  "The authenticator of the existing execution to manage.",
			},
			"requirement": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"REQUIRED", "ALTERNATIVE", "CONDITIONAL", "DISABLED"}, false),
			},
			"original_requirement": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The requirement from before Terraform managed it. Destroying the resource restores it.",
			},
		},
	}
}

// Fails the plan if the execution or subflow doesn't support the requirement. The realm, the flow or the execution may not exist yet, so a
// failed lookup is ignored. Create and update check it again.
func customizeDiffAuthenticationExecutionRequirement(ctx context.Context, diff *schema.ResourceDiff, meta interface{}) error {
	keycloakClient, ok := meta.(*keycloak.KeycloakClient)
	if !ok || keycloakClient == nil || (diff.Id() != "" && !diff.HasChange("requirement")) {
		return nil
	}
	for _, attribute := range []string{"parent_flow_alias", "subflow_alias", "authenticator", "requirement"} {
		if !diff.NewValueKnown(attribute) {
			return nil
		}
	}

	realmId := diff.Get("realm_id").(string)
	if realmInternalId := diff.Get("realm_internal_id").(string); realmId == "" && realmInternalId != "" {
		var err error
		realmId, err = keycloakClient.GetRealmNameByInternalId(ctx, realmInternalId, "")
		if err != nil {
			return skipAuthenticationExecutionRequirementCheck(ctx, err)
		}
	}
	if realmId == "" {
		return nil
	}

	execution, err := getAuthenticationExecutionInfo(ctx, keycloakClient, realmId, diff.Get("parent_flow_alias").(string), diff.Get("subflow_alias").(string), diff.Get("authenticator").(string))
	if err != nil {
		return skipAuthenticationExecutionRequirementCheck(ctx, err)
	}

	return execution.ValidateRequirement(diff.Get("requirement").(string))
}

func skipAuthenticationExecutionRequirementCheck(ctx context.Context, err error) error {
	tflog.Debug(ctx, "Not checking at plan time whether the requirement is supported", map[string]interface{}{
		"error": err.Error(),
	})

	return nil
}

func getAuthenticationExecutionInfoFromData(ctx context.Context, keycloakClient *keycloak.KeycloakClient, data *schema.ResourceData) (*keycloak.AuthenticationExecutionInfo, error) {
	return getAuthenticationExecutionInfo(ctx, keycloakClient, data.Get("realm_id").(string), data.Get("parent_flow_alias").(string), data.Get("subflow_alias").(string), data.Get("authenticator").(string))
}

func getAuthenticationExecutionInfo(ctx context.Context, keycloakClient *keycloak.KeycloakClient, realmId, parentFlowAlias, subFlowAlias, authenticator string) (*keycloak.AuthenticationExecutionInfo, error) {
	if subFlowAlias != "" {
		return keycloakClient.GetAuthenticationExecutionInfoFromSubFlowAlias(ctx, realmId, parentFlowAlias, subFlowAlias)
	}

	return keycloakClient.GetAuthenticationExecutionInfoFromAuthenticator(ctx, realmId, parentFlowAlias, authenticator)
}

func mapFromAuthenticationExecutionInfoToRequirementData(data *schema.ResourceData, execution *keycloak.AuthenticationExecutionInfo) {
	data.SetId(execution.Id)
	data.Set("realm_id", execution.RealmId)
	data.Set("parent_flow_alias", execution.ParentFlowAlias)
	if execution.AuthenticationFlow {
		data.Set("subflow_alias", execution.DisplayName)
	} else {
		data.Set("authenticator", execution.ProviderId)
	}
	data.Set("requirement", execution.Requirement)
}

func resourceKeycloakAuthenticationExecutionRequirementCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	execution, err := getAuthenticationExecutionInfoFromData(ctx, keycloakClient, data)
	if err != nil {
		return diag.FromErr(err)
	}

	requirement := data.Get("requirement").(string)
	if err := execution.ValidateRequirement(requirement); err != nil {
		return diag.FromErr(err)
	}

	err = keycloakClient.UpdateAuthenticationExecutionInfoRequirement(ctx, execution, requirement)
	if err != nil {
		return diag.FromErr(err)
	}

	data.SetId(execution.Id)
	data.Set("original_requirement", execution.Requirement)

	return resourceKeycloakAuthenticationExecutionRequirementRead(ctx, data, meta)
}

func resourceKeycloakAuthenticationExecutionRequirementRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	execution, err := keycloakClient.GetAuthenticationExecutionInfo(ctx, data.Get("realm_id").(string), data.Get("parent_flow_alias").(string), data.Id())
	if err != nil {
		return handleNotFoundError(ctx, err, data)
	}

	mapFromAuthenticationExecutionInfoToRequirementData(data, execution)

	return nil
}

func resourceKeycloakAuthenticationExecutionRequirementUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	execution, err := keycloakClient.GetAuthenticationExecutionInfo(ctx, data.Get("realm_id").(string), data.Get("parent_flow_alias").(string), data.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	requirement := data.Get("requirement").(string)
	if err := execution.ValidateRequirement(requirement); err != nil {
		return diag.FromErr(err)
	}

	err = keycloakClient.UpdateAuthenticationExecutionInfoRequirement(ctx, execution, requirement)
	if err != nil {
		return diag.FromErr(err)
	}

	return resourceKeycloakAuthenticationExecutionRequirementRead(ctx, data, meta)
}

// The execution or subflow existed before this resource did, so it stays and only gets its original requirement back.
func resourceKeycloakAuthenticationExecutionRequirementDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	execution, err := keycloakClient.GetAuthenticationExecutionInfo(ctx, data.Get("realm_id").(string), data.Get("parent_flow_alias").(string), data.Id())
	if err != nil {
		return handleNotFoundError(ctx, err, data)
	}

	return diag.FromErr(keycloakClient.UpdateAuthenticationExecutionInfoRequirement(ctx, execution, data.Get("original_requirement").(string)))
}

func resourceKeycloakAuthenticationExecutionRequirementImport(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	parts := strings.Split(d.Id(), "/")

	if len(parts) != 4 || (parts[2] != "subflow" && parts[2] != "execution") {
		return nil, fmt.Errorf("Invalid import. Supported import formats: {{realmId}}/{{parentFlowAlias}}/subflow/{{subflowAlias}}, {{realmId}}/{{parentFlowAlias}}/execution/{{authenticator}}")
	}

	d.Set("realm_id", parts[0])
	d.Set("parent_flow_alias", parts[1])
	if parts[2] == "subflow" {
		d.Set("subflow_alias", parts[3])
	} else {
		d.Set("authenticator", parts[3])
	}

	execution, err := getAuthenticationExecutionInfoFromData(ctx, keycloakClient, d)
	if err != nil {
		return nil, err
	}

	d.SetId(execution.Id)
	d.Set("original_requirement", execution.Requirement)

	diagnostics := resourceKeycloakAuthenticationExecutionRequirementRead(ctx, d, meta)
	if diagnostics.HasError() {
		return nil, errors.New(diagnostics[0].Summary)
	}

	return []*schema.ResourceData{d}, nil
}
