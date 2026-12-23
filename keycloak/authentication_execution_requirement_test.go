package keycloak

import (
	"strings"
	"testing"
)

func TestAuthenticationExecutionInfo_ValidateRequirement(t *testing.T) {
	cookie := AuthenticationExecutionInfo{
		RealmId:            "my-realm",
		ParentFlowAlias:    "browser",
		ProviderId:         "auth-cookie",
		RequirementChoices: []string{"REQUIRED", "ALTERNATIVE", "DISABLED"},
	}

	if err := cookie.ValidateRequirement("ALTERNATIVE"); err != nil {
		t.Errorf("a supported requirement was refused: %s", err)
	}

	err := cookie.ValidateRequirement("CONDITIONAL")
	if err == nil {
		t.Fatal("an unsupported requirement was accepted")
	}
	for _, expected := range []string{`authenticator "auth-cookie"`, `flow "browser"`, "my-realm", "CONDITIONAL", "REQUIRED, ALTERNATIVE, DISABLED"} {
		if !strings.Contains(err.Error(), expected) {
			t.Errorf("expected %q in the error: %s", expected, err)
		}
	}

	cookie.RequirementChoices = nil
	if err := cookie.ValidateRequirement("CONDITIONAL"); err != nil {
		t.Errorf("a requirement was refused although the supported ones are unknown: %s", err)
	}
}
