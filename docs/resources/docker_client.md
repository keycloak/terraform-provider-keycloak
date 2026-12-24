---
page_title: "keycloak_docker_client Resource"
---

# keycloak\_docker\_client Resource

Allows for creating and managing Keycloak clients that use the Docker v2 protocol, for example a Docker registry that
authenticates against Keycloak.

~> The `docker` feature must be enabled on the Keycloak server (`--features=docker`). Without it, Keycloak rejects
clients with the `docker-v2` protocol.

## Example Usage

```hcl
resource "keycloak_realm" "realm" {
  realm   = "my-realm"
  enabled = true
}

resource "keycloak_docker_client" "docker_client" {
  realm_id  = keycloak_realm.realm.id
  client_id = "registry"
  name      = "registry"
}
```

## Argument Reference

- `realm_id` - (Required) The realm this client is attached to.
- `client_id` - (Required) The unique ID of this client.
- `name` - (Optional) The display name of this client in the GUI.
- `description` - (Optional) The description of this client in the GUI.
- `enabled` - (Optional) When false, this client will not be able to authenticate. Defaults to `true`.

## Import

Clients can be imported using the format `{{realm_id}}/{{client_id}}`, where `client_id` is the unique ID that Keycloak
assigns to the client. The ID is not displayed in the GUI, but it can be found in the URL of the client page.

Example:

```bash
$ terraform import keycloak_docker_client.docker_client my-realm/dcbb677c-d0ed-4a8d-9a7b-a6c9d6c0c2ef
```
