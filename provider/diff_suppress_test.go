package provider

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestSuppressDiffForMultivalueAttributeOrder(t *testing.T) {
	t.Parallel()

	suppress := suppressDiffForMultivalueAttributeOrder()

	tests := []struct {
		name     string
		key      string // "attributes.some_attribute" if empty
		old      string
		new      string
		expected bool
	}{
		{
			name:     "identical single value",
			old:      "role-1",
			new:      "role-1",
			expected: true,
		},
		{
			name:     "different single value",
			old:      "role-1",
			new:      "role-2",
			expected: false,
		},
		{
			name:     "identical order",
			old:      joinAttributeValues("role-1", "role-2", "role-3"),
			new:      joinAttributeValues("role-1", "role-2", "role-3"),
			expected: true,
		},
		{
			name:     "same values in a different order",
			old:      joinAttributeValues("role-3", "role-1", "role-2"),
			new:      joinAttributeValues("role-1", "role-2", "role-3"),
			expected: true,
		},
		{
			name:     "value added",
			old:      joinAttributeValues("role-1", "role-2"),
			new:      joinAttributeValues("role-1", "role-2", "role-3"),
			expected: false,
		},
		{
			name:     "value removed",
			old:      joinAttributeValues("role-1", "role-2", "role-3"),
			new:      joinAttributeValues("role-1", "role-3"),
			expected: false,
		},
		{
			name:     "value replaced, count unchanged",
			old:      joinAttributeValues("role-1", "role-2"),
			new:      joinAttributeValues("role-1", "role-3"),
			expected: false,
		},
		{
			name:     "duplicates are significant",
			old:      joinAttributeValues("role-1", "role-1"),
			new:      joinAttributeValues("role-1", "role-2"),
			expected: false,
		},
		{
			name:     "reordered duplicates",
			old:      joinAttributeValues("role-2", "role-1", "role-1"),
			new:      joinAttributeValues("role-1", "role-1", "role-2"),
			expected: true,
		},
		{
			name:     "attribute created",
			old:      "",
			new:      joinAttributeValues("role-1", "role-2"),
			expected: false,
		},
		{
			name:     "attribute cleared",
			old:      joinAttributeValues("role-1", "role-2"),
			new:      "",
			expected: false,
		},
		{
			name:     "both empty",
			old:      "",
			new:      "",
			expected: true,
		},
		// the DiffSuppressFunc of a TypeMap is also handed the flatmap element count
		// key ("attributes.%"), which must always keep its diff
		{
			name:     "element count changed",
			key:      "attributes.%",
			old:      "2",
			new:      "3",
			expected: false,
		},
		{
			name:     "element count of a map with a value known only after the apply",
			key:      "attributes.%",
			old:      "",
			new:      "",
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			key := test.key
			if key == "" {
				key = "attributes.some_attribute"
			}

			if actual := suppress(key, test.old, test.new, nil); actual != test.expected {
				t.Errorf("expected suppression of %s %q -> %q to be %t, but was %t", key, test.old, test.new, test.expected, actual)
			}
		})
	}
}

func joinAttributeValues(values ...string) string {
	return strings.Join(values, MULTIVALUE_ATTRIBUTE_SEPARATOR)
}

// runTestAttributeKnownAfterApply creates a resource with testAttributesKnownAfterApply, and then changes the late value.
func runTestAttributeKnownAfterApply(t *testing.T, resourceName, config string, checkDestroy resource.TestCheckFunc) {
	step := func(trigger string, action plancheck.ResourceActionType) resource.TestStep {
		return resource.TestStep{
			Config: config + fmt.Sprintf(`
resource "terraform_data" "late" {
	triggers_replace = "%s"
}
`, trigger),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(resourceName, action),
					plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("attributes")),
				},
			},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPair(resourceName, "attributes.late", "terraform_data.late", "id"),
				resource.TestCheckResourceAttr(resourceName, "attributes.known", "value"),
			),
		}
	}

	resource.Test(t, resource.TestCase{
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             checkDestroy,
		Steps: []resource.TestStep{
			step("one", plancheck.ResourceActionCreate),
			step("two", plancheck.ResourceActionUpdate),
		},
	})
}

const testAttributesKnownAfterApply = `
	attributes = {
		late  = terraform_data.late.id
		known = "value"
	}
`
