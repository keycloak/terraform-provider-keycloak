package provider

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// withComputedId declares the id attribute of a resource as computed only.
//
// Without it, the SDK reports id as optional but still rejects a configuration that sets it with
// "Invalid or unknown key". Terraform writes every optional attribute when it generates configuration for
// import blocks (terraform plan -generate-config-out), so the generated configuration would be invalid.
//
// The wrapper is applied to the whole resources map, so individual resources need no changes.
func withComputedId(resource *schema.Resource) {
	if _, ok := resource.Schema["id"]; ok {
		return
	}

	resource.Schema["id"] = &schema.Schema{
		Type:     schema.TypeString,
		Computed: true,
	}
}
