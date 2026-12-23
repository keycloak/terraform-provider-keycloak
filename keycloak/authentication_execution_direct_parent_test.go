package keycloak

import "testing"

func TestDirectParentFlowAlias(t *testing.T) {
	// in the order and with the levels that Keycloak returns for a flow with nested subflows
	executions := []*AuthenticationExecutionInfo{
		{ProviderId: "auth-cookie", Level: 0},
		{DisplayName: "Organization", AuthenticationFlow: true, Level: 0},
		{DisplayName: "Conditional Organization", AuthenticationFlow: true, Level: 1},
		{ProviderId: "organization", Level: 2},
		{DisplayName: "forms", AuthenticationFlow: true, Level: 0},
		{ProviderId: "auth-username-password-form", Level: 1},
		{DisplayName: "Conditional 2FA", AuthenticationFlow: true, Level: 1},
		nil,
		{ProviderId: "auth-otp-form", Level: 2},
		{ProviderId: "last-in-forms", Level: 1},
		{ProviderId: "last-in-browser", Level: 0},
	}
	expected := map[int]string{
		0:  "browser",
		1:  "browser",
		2:  "Organization",
		3:  "Conditional Organization",
		4:  "browser",
		5:  "forms",
		6:  "forms",
		8:  "Conditional 2FA",
		9:  "forms",
		10: "browser",
	}

	for index, alias := range expected {
		if actual := directParentFlowAlias("browser", executions, index); actual != alias {
			t.Errorf("execution %d: expected direct parent %q, got %q", index, alias, actual)
		}
	}
}
