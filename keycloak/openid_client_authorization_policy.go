package keycloak

import (
	"context"
	"fmt"
)

type OpenidClientAuthorizationPolicy struct {
	Id               string   `json:"id,omitempty"`
	RealmId          string   `json:"-"`
	ResourceServerId string   `json:"-"`
	Name             string   `json:"name"`
	Owner            string   `json:"owner"`
	DecisionStrategy string   `json:"decisionStrategy"`
	Logic            string   `json:"logic"`
	Policies         []string `json:"policies"`
	Resources        []string `json:"resources"`
	Scopes           []string `json:"scopes"`
	Type             string   `json:"type"`
}

func (keycloakClient *KeycloakClient) GetClientAuthorizationPolicyByName(ctx context.Context, realmId, resourceServerId, name string) (*OpenidClientAuthorizationPolicy, error) {
	var policy *OpenidClientAuthorizationPolicy
	params := map[string]string{"name": name}
	if err := keycloakClient.getOptional(ctx, fmt.Sprintf("/realms/%s/clients/%s/authz/resource-server/policy/search", realmId, resourceServerId), &policy, params); err != nil {
		return nil, err
	}
	if policy == nil || policy.Name != name {
		return nil, fmt.Errorf("unable to find client authorization policy with name %s", name)
	}
	policy.RealmId = realmId
	policy.ResourceServerId = resourceServerId
	return policy, nil
}
