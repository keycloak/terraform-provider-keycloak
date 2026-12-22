package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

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

func getAuthenticationExecutionInfoFromData(ctx context.Context, keycloakClient *keycloak.KeycloakClient, data *schema.ResourceData) (*keycloak.AuthenticationExecutionInfo, error) {
	realmId := data.Get("realm_id").(string)
	parentFlowAlias := data.Get("parent_flow_alias").(string)

	if subFlowAlias, ok := data.GetOk("subflow_alias"); ok {
		return keycloakClient.GetAuthenticationExecutionInfoFromSubFlowAlias(ctx, realmId, parentFlowAlias, subFlowAlias.(string))
	}

	return keycloakClient.GetAuthenticationExecutionInfoFromAuthenticator(ctx, realmId, parentFlowAlias, data.Get("authenticator").(string))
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

	err = keycloakClient.UpdateAuthenticationExecutionInfoRequirement(ctx, execution, data.Get("requirement").(string))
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

	err = keycloakClient.UpdateAuthenticationExecutionInfoRequirement(ctx, execution, data.Get("requirement").(string))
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
