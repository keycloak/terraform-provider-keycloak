package provider

import (
	"testing"
)

// Terraform generates configuration for import blocks from the attributes that can be configured, and the
// SDK rejects a configured id. So id must not be reported as optional.
func TestResources_idIsComputedOnly(t *testing.T) {
	t.Parallel()

	for name, resource := range KeycloakProvider(nil).ResourcesMap {
		id, ok := resource.CoreConfigSchema().Attributes["id"]
		if !ok {
			t.Errorf("%s: expected an id attribute", name)
			continue
		}

		if !id.Computed || id.Optional || id.Required {
			t.Errorf("%s: expected id to be computed only, got computed=%t optional=%t required=%t", name, id.Computed, id.Optional, id.Required)
		}
	}
}
