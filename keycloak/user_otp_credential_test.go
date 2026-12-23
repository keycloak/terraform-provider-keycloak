package keycloak

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUserOtpCredentialPayload(t *testing.T) {
	payload, err := userOtpCredentialPayload(&UserOtpCredential{
		Secret:    "jbswy3dpehpk3pxp======",
		Algorithm: "HmacSHA256",
		Digits:    8,
		Period:    60,
		UserLabel: "label",
	})
	if err != nil {
		t.Fatal(err)
	}

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}

	// nothing but the credential is sent, so nothing else on the user can be overwritten
	var sent map[string]json.RawMessage
	if err := json.Unmarshal(body, &sent); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 1 || sent["credentials"] == nil {
		t.Fatalf("expected only credentials in the request, got %s", body)
	}

	// the secret is sent in upper case and without padding
	if !strings.Contains(string(body), `\"value\":\"JBSWY3DPEHPK3PXP\"`) {
		t.Fatalf("unexpected secret in %s", body)
	}
	if !strings.Contains(string(body), `\"secretEncoding\":\"BASE32\"`) {
		t.Fatalf("expected a Base32 secret encoding in %s", body)
	}
}

// The secret travels in a credentials array, which the debug log must never show.
func TestUserOtpCredentialPayloadIsRedactedInLogs(t *testing.T) {
	payload, err := userOtpCredentialPayload(&UserOtpCredential{
		Secret:    "JBSWY3DPEHPK3PXP",
		Algorithm: "HmacSHA1",
		Digits:    6,
		Period:    30,
	})
	if err != nil {
		t.Fatal(err)
	}

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}

	for _, indent := range []bool{false, true} {
		if logged := redactJSONBody(body, indent); strings.Contains(logged, "JBSWY3DPEHPK3PXP") {
			t.Fatalf("the secret is in the log: %s", logged)
		}
	}
}
