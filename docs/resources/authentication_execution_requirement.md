---
page_title: "keycloak_authentication_execution_requirement Resource"
---

# keycloak\_authentication\_execution\_requirement Resource

Allows for managing the requirement of an execution or subflow that already exists in an authentication flow.

Use this resource for the built-in flows, such as `browser` or `registration`. Keycloak lets you change the requirement of their
executions and subflows, but not add or remove any. Unlike `keycloak_authentication_execution` and `keycloak_authentication_subflow`,
this resource never creates or deletes an execution or subflow, and a built-in flow stays built-in.

~> Do not use this resource for an execution or subflow that `keycloak_authentication_execution` or `keycloak_authentication_subflow`
manages as well. The two resources would overwrite each other's requirement.

## Example Usage

This example enforces two-factor authentication with OTP in the built-in `browser` flow. Users without OTP have to set it up when they
log in.

```hcl
resource "keycloak_realm" "realm" {
  realm   = "my-realm"
  enabled = true
}

resource "keycloak_authentication_execution_requirement" "otp_form" {
  realm_id          = keycloak_realm.realm.id
  parent_flow_alias = "Browser - Conditional 2FA"
  authenticator     = "auth-otp-form"
  requirement       = "REQUIRED"
}

resource "keycloak_authentication_execution_requirement" "browser_2fa" {
  realm_id          = keycloak_realm.realm.id
  parent_flow_alias = "forms"
  subflow_alias     = "Browser - Conditional 2FA"
  requirement       = "REQUIRED"

  # If the subflow is REQUIRED while the OTP form is still ALTERNATIVE, users without OTP can't log in
  depends_on = [keycloak_authentication_execution_requirement.otp_form]
}
```

The subflow is called `Browser - Conditional 2FA` in realms created by Keycloak 26.3 or later, and `Browser - Conditional OTP` in realms
created by earlier versions. Upgrading Keycloak does not rename it.

## Argument Reference

- `realm_id` - (Required) The realm the authentication flow exists in.
- `parent_flow_alias` - (Required) The alias of the flow or subflow that directly contains the execution or subflow. For an execution in a
subflow, this is the alias of that subflow and not of the top-level flow.
- `subflow_alias` - (Optional) The alias of the subflow to manage. Exactly one of `subflow_alias` and `authenticator` must be set.
- `authenticator` - (Optional) The authenticator of the execution to manage, for example `auth-otp-form`. It must occur only once directly
in the parent flow.
- `requirement` - (Required) The requirement setting, which can be one of `REQUIRED`, `ALTERNATIVE`, `CONDITIONAL`, or `DISABLED`. Not every
execution or subflow supports all of them. For example, `auth-otp-form` does not support `CONDITIONAL`.

An unsupported requirement already fails the plan, or the apply if the execution or subflow cannot be looked up before that, for example
because the same apply creates the realm.

If the parent flow does not contain the execution or subflow, creating the resource fails.

## Attributes Reference

- `original_requirement` - The requirement the execution or subflow had when Terraform started managing it.

## Destroying the Resource

Destroying this resource leaves the execution or subflow in place and sets its requirement back to `original_requirement`.

If you rename the resource or move it to another module, use a [`moved` block](https://developer.hashicorp.com/terraform/language/modules/develop/refactoring).
Without one, Terraform destroys the old resource and creates a new one, which can leave the original requirement in effect until the next apply.

## Import

An import is not necessary to manage an existing execution or subflow, because creating the resource finds it by its name. If you do
import it, use one of these formats:

- `{{realmId}}/{{parentFlowAlias}}/subflow/{{subflowAlias}}`
- `{{realmId}}/{{parentFlowAlias}}/execution/{{authenticator}}`

`original_requirement` is then the requirement at the time of the import.

Example:

```bash
$ terraform import keycloak_authentication_execution_requirement.browser_2fa "my-realm/forms/subflow/Browser - Conditional 2FA"
$ terraform import keycloak_authentication_execution_requirement.otp_form "my-realm/Browser - Conditional 2FA/execution/auth-otp-form"
```
