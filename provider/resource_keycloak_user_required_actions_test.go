package provider

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func requiredActionsRequestBody(t *testing.T, raw map[string]interface{}) string {
	t.Helper()

	data := schema.TestResourceDataRaw(t, resourceKeycloakUser().Schema, raw)
	user := mapFromDataToUser(data)

	body, err := json.Marshal(user)
	if err != nil {
		t.Fatal(err)
	}

	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	return string(decoded["requiredActions"])
}

// Keycloak ignores "requiredActions": null on a user update and only removes
// the actions when it receives an empty list, so an unset or empty
// required_actions must be sent as [].
func TestMapFromDataToUserSendsEmptyRequiredActions(t *testing.T) {
	cases := map[string]map[string]interface{}{
		"unset": {
			"realm_id": "example",
			"username": "example",
		},
		"empty": {
			"realm_id":         "example",
			"username":         "example",
			"required_actions": []interface{}{},
		},
	}

	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if got := requiredActionsRequestBody(t, raw); got != "[]" {
				t.Fatalf(`requiredActions = %s, want []`, got)
			}
		})
	}
}

func TestMapFromDataToUserSendsConfiguredRequiredActions(t *testing.T) {
	got := requiredActionsRequestBody(t, map[string]interface{}{
		"realm_id":         "example",
		"username":         "example",
		"required_actions": []interface{}{"UPDATE_PASSWORD"},
	})
	if got != `["UPDATE_PASSWORD"]` {
		t.Fatalf(`requiredActions = %s, want ["UPDATE_PASSWORD"]`, got)
	}
}
