package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestIdentityProviderImportRejectsEmptyComponents(t *testing.T) {
	for _, id := range []string{"/google", "realm/", "/"} {
		t.Run(id, func(t *testing.T) {
			data := schema.TestResourceDataRaw(t, resourceKeycloakIdentityProvider().Schema, nil)
			data.SetId(id)
			if _, err := resourceKeycloakIdentityProviderImport(context.Background(), data, nil); err == nil {
				t.Fatalf("accepted incomplete import ID %q", id)
			}
			if data.Id() != id {
				t.Fatalf("failed import changed ID to %q", data.Id())
			}
		})
	}
	data := schema.TestResourceDataRaw(t, resourceKeycloakIdentityProvider().Schema, nil)
	data.SetId("realm/google")
	if _, err := resourceKeycloakIdentityProviderImport(context.Background(), data, nil); err != nil {
		t.Fatal(err)
	}
	if data.Get("realm") != "realm" || data.Get("alias") != "google" || data.Id() != "google" {
		t.Fatal("valid import did not populate state")
	}
}
