package keycloak

import (
	"context"
	"fmt"
)

type DockerClient struct {
	Id          string `json:"id,omitempty"`
	ClientId    string `json:"clientId"`
	RealmId     string `json:"-"`
	Name        string `json:"name"`
	Protocol    string `json:"protocol"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

func (keycloakClient *KeycloakClient) NewDockerClient(ctx context.Context, client *DockerClient) error {
	client.Protocol = "docker-v2"

	_, location, err := keycloakClient.post(ctx, fmt.Sprintf("/realms/%s/clients", client.RealmId), client)
	if err != nil {
		return err
	}

	client.Id = getIdFromLocationHeader(location)

	return nil
}

func (keycloakClient *KeycloakClient) GetDockerClient(ctx context.Context, realmId, id string) (*DockerClient, error) {
	var client DockerClient

	err := keycloakClient.get(ctx, fmt.Sprintf("/realms/%s/clients/%s", realmId, id), &client, nil)
	if err != nil {
		return nil, err
	}

	if client.Protocol != "docker-v2" {
		return nil, fmt.Errorf("client %s is not a docker-v2 client (protocol %q)", id, client.Protocol)
	}

	client.RealmId = realmId

	return &client, nil
}

func (keycloakClient *KeycloakClient) UpdateDockerClient(ctx context.Context, client *DockerClient) error {
	client.Protocol = "docker-v2"

	return keycloakClient.put(ctx, fmt.Sprintf("/realms/%s/clients/%s", client.RealmId, client.Id), client)
}

func (keycloakClient *KeycloakClient) DeleteDockerClient(ctx context.Context, realmId, id string) error {
	return keycloakClient.delete(ctx, fmt.Sprintf("/realms/%s/clients/%s", realmId, id), nil)
}
