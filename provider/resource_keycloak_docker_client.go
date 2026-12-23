package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/keycloak/terraform-provider-keycloak/keycloak"
)

func resourceKeycloakDockerClient() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceKeycloakDockerClientCreate,
		ReadContext:   resourceKeycloakDockerClientRead,
		UpdateContext: resourceKeycloakDockerClientUpdate,
		DeleteContext: resourceKeycloakDockerClientDelete,
		// This resource can be imported using {{realm}}/{{id}}.
		Importer: &schema.ResourceImporter{
			StateContext: resourceKeycloakDockerClientImport,
		},
		Schema: map[string]*schema.Schema{
			"client_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"realm_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"name": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: suppressDiffWhenNotInConfig("name"),
			},
			"description": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: suppressDiffWhenNotInConfig("description"),
			},
			"enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
		},
	}
}

func mapToDockerClientFromData(data *schema.ResourceData) *keycloak.DockerClient {
	return &keycloak.DockerClient{
		Id:          data.Id(),
		ClientId:    data.Get("client_id").(string),
		RealmId:     data.Get("realm_id").(string),
		Name:        data.Get("name").(string),
		Description: data.Get("description").(string),
		Enabled:     data.Get("enabled").(bool),
	}
}

func mapToDataFromDockerClient(data *schema.ResourceData, client *keycloak.DockerClient) {
	data.SetId(client.Id)
	data.Set("client_id", client.ClientId)
	data.Set("realm_id", client.RealmId)
	data.Set("name", client.Name)
	data.Set("description", client.Description)
	data.Set("enabled", client.Enabled)
}

func resourceKeycloakDockerClientCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	client := mapToDockerClientFromData(data)

	if err := keycloakClient.NewDockerClient(ctx, client); err != nil {
		return diag.FromErr(err)
	}

	data.SetId(client.Id)

	return resourceKeycloakDockerClientRead(ctx, data, meta)
}

func resourceKeycloakDockerClientRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	client, err := keycloakClient.GetDockerClient(ctx, data.Get("realm_id").(string), data.Id())
	if err != nil {
		return handleNotFoundError(ctx, err, data)
	}

	mapToDataFromDockerClient(data, client)

	return nil
}

func resourceKeycloakDockerClientUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	client := mapToDockerClientFromData(data)

	if err := keycloakClient.UpdateDockerClient(ctx, client); err != nil {
		return diag.FromErr(err)
	}

	return resourceKeycloakDockerClientRead(ctx, data, meta)
}

func resourceKeycloakDockerClientDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	keycloakClient := meta.(*keycloak.KeycloakClient)

	return diag.FromErr(keycloakClient.DeleteDockerClient(ctx, data.Get("realm_id").(string), data.Id()))
}

func resourceKeycloakDockerClientImport(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	parts := strings.Split(d.Id(), "/")
	if len(parts) != 2 {
		return nil, fmt.Errorf("Invalid import. Supported import formats: {{realmId}}/{{dockerClientId}}")
	}

	d.Set("realm_id", parts[0])
	d.SetId(parts[1])

	if diagnostics := resourceKeycloakDockerClientRead(ctx, d, meta); diagnostics.HasError() {
		return nil, errors.New(diagnostics[0].Summary)
	}

	return []*schema.ResourceData{d}, nil
}
