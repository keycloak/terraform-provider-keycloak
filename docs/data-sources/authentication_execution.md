---
page_title: "keycloak_authentication_execution Data Source"
---

# keycloak\_authentication\_execution Data Source

This data source can be used to fetch the ID of an authentication execution within Keycloak, and the alias of the flow or
subflow that contains it.

## Example Usage

```hcl
resource "keycloak_realm" "realm" {
    realm   = "my-realm"
    enabled = true
}

data "keycloak_authentication_execution" "browser_auth_cookie" {
  realm_id          = keycloak_realm.realm.id
  parent_flow_alias = "browser"
  provider_id       = "auth-cookie"
}
```

### Finding the subflow that contains an execution

The alias of a subflow can differ between realms. This example adds an execution next to the OTP form in a copy of the `browser` flow. The
subflow is called `my-browser Browser - Conditional 2FA` in realms created by Keycloak 26.3 or later, and
`my-browser Browser - Conditional OTP` in realms created by earlier versions.

```hcl
resource "keycloak_authentication_flow" "browser" {
  realm_id  = keycloak_realm.realm.id
  alias     = "my-browser"
  copy_from = "browser"
}

data "keycloak_authentication_execution" "otp_form" {
  realm_id          = keycloak_realm.realm.id
  parent_flow_alias = keycloak_authentication_flow.browser.alias
  provider_id       = "auth-otp-form"
}

resource "keycloak_authentication_execution" "passkey" {
  realm_id          = keycloak_realm.realm.id
  parent_flow_alias = data.keycloak_authentication_execution.otp_form.direct_parent_flow_alias
  authenticator     = "webauthn-authenticator-passwordless"
  requirement       = "ALTERNATIVE"
}
```

~> If the realm or flow that the data source refers to changes as well, Terraform only reads the data source during the apply. The plan then
replaces the execution, because the new value of `parent_flow_alias` is not known yet. To avoid that, add `parent_flow_alias` to
[`ignore_changes`](https://developer.hashicorp.com/terraform/language/meta-arguments/lifecycle#ignore_changes) of the execution.

## Argument Reference

- `realm_id` - (Required) The realm the authentication execution exists in.
- `parent_flow_alias` - (Required) The alias of the flow this execution is attached to, directly or in one of its subflows.
- `provider_id` - (Required) The name of the provider. This can be found by experimenting with the GUI and looking at HTTP requests within the network tab of your browser's development tools. This was previously known as the "authenticator". If the flow and its subflows contain it more than once, the first one is used. To find another one, set `parent_flow_alias` to the alias of its subflow.

## Attributes Reference

- `id` - (Computed) The unique ID of the authentication execution, which can be used as an argument to other resources supported by this provider.
- `priority` - (Computed) The authenticator priority.
- `direct_parent_flow_alias` - (Computed) The alias of the flow or subflow that directly contains the authentication execution. This is the same as `parent_flow_alias` if the execution is not in a subflow.
