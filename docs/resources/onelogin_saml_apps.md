---
layout: "onelogin"
page_title: "OneLogin: onelogin_saml_apps"
sidebar_current: "docs-onelogin-resource-saml-apps"
description: |-
  Creates a SAML Application.
---

# onelogin_saml_apps

Creates an SAML Application.

This resource allows you to create and configure an SAML Application.

## Example Usage

```hcl
resource onelogin_saml_apps example_saml_app {
  visible = false
  allow_assumed_signin = false
  connector_id = 12345
  description = "example saml app"
  name = "Example App"
  notes = "example saml app"

  parameters {
    param_key_name = "email"
    label = "Email"
    user_attribute_mappings = "email"
    include_in_saml_assertion = true
  }

  parameters {
    param_key_name = "firstname"
    label = "First Name"
    user_attribute_mappings = "firstname"
    include_in_saml_assertion = true
  }

  parameters {
    param_key_name = "lastname"
    label = "Last Name"
    user_attribute_mappings = "lastname"
    include_in_saml_assertion = true
  }

  configuration = {
    signature_algorithm = "SHA-1"
    provider_arn = "example_arn"
  }

  provisioning = {
    enabled = false
  }
}
```

## Argument Reference

The following arguments are supported:
* `name` - (Required) The app's name.

* `connector_id` - (Required) The ID for the app connector, dictates the type of app (e.g. AWS Multi-Role App).

* `description` - (Optional) App description.

* `notes` - (Optional) Notes about the app.

* `visible` - (Optional) Determine if app should be visible in OneLogin portal. Defaults to `true`.

* `allow_assumed_signin` - (Optional) Enable sign in when user has been assumed by the account owner. Defaults to `false`.

* `policy_id` - (Optional, Number) ID of the app policy enforced when users sign in to
  this app. Create one with [`onelogin_policies`](onelogin_policies.md).

  Only app policies can be assigned. A user policy is refused with
  `The associated Policy with ID <id> could not be found`, the same message the API gives
  for an ID that does not exist.

  The attribute is computed as well as optional, so a policy assigned in the OneLogin
  admin UI is left alone by a configuration that does not mention `policy_id`. The cost
  of that is that *removing* the argument does not unassign the policy — it leaves the
  last value in place. Write `policy_id = 0` to unassign. OneLogin refuses a literal `0`
  and wants `null` for this, so the provider sends the `null` on your behalf.

  ```hcl
  resource "onelogin_policies" "finance_app" {
    name                   = "Finance app step-up"
    kind                   = "app"
    force_authn            = true
    app_force_authn_offset = 60
  }

  resource "onelogin_saml_apps" "finance" {
    name         = "Finance"
    connector_id = 108419
    policy_id    = onelogin_policies.finance_app.id
  }
  ```

* `brand_id` - (Optional, Number) ID of the brand whose login page this app uses. Omit to
  fall back to the account default brand.

  Like `policy_id`, the attribute is computed as well as optional, so a brand assigned in
  the OneLogin admin UI is left alone by a configuration that does not mention
  `brand_id`, and *removing* the argument does not unassign it. Write `brand_id = 0` to
  unassign; OneLogin refuses a literal `0` and wants `null`, which the provider sends on
  your behalf.

* `role_ids` - (Optional, Set of Number) IDs of the roles whose users get this app. When
  set, the app's roles are exactly this set, written in a single create or update. Use it
  instead of one [`onelogin_app_role_attachments`](onelogin_app_role_attachments.md) per
  role when assigning several roles to the same app.

  The attribute is computed as well as optional, so roles assigned some other way are
  left alone by a configuration that does not mention `role_ids`, and *removing* the
  argument leaves the current roles in place. Write `role_ids = []` to remove every role.

  Once `role_ids` is set, it is authoritative: a role given the app anywhere else (the
  OneLogin admin UI, `onelogin_app_role_attachments`, or the `apps` argument of
  [`onelogin_roles`](onelogin_roles.md)) is drift, and the next apply takes it off. Do
  not combine `role_ids` with those on the same app.

  A role managed by `onelogin_roles` without an `apps` argument leaves this app alone. Add
  `skip_membership_refresh = ["apps"]` to that role to skip reading its apps as well.

  ```hcl
  resource "onelogin_roles" "engineering" {
    name = "Engineering"

    skip_membership_refresh = ["apps"]
  }

  resource "onelogin_roles" "support" {
    name = "Support"

    skip_membership_refresh = ["apps"]
  }

  resource "onelogin_saml_apps" "example" {
    name         = "Example"
    connector_id = 110016
    role_ids     = [onelogin_roles.engineering.id, onelogin_roles.support.id]
  }
  ```


* `bearer_token_wo` - (Optional, Sensitive, Write-only) The SCIM bearer token, for an app
  on a SCIM provisioning connector (the connector's **SCIM Bearer Token** field). Requires
  Terraform 1.11 or later; earlier versions refuse the configuration with
  `Write-only Attribute Not Allowed`.

  Terraform sends the token and never stores it, in plan or state. OneLogin does not
  return it either, so the provider cannot see the current token. It sends one on
  create, and on update only when `bearer_token_wo_version` changes. Changing the token
  without changing the version sends nothing, and a token changed in the OneLogin admin
  UI is not detected as drift.

  After `terraform import`, the version is not in state yet, so the first apply sends
  the token once.

  Do not put `bearer_token` in `configuration` instead. OneLogin accepts it there but
  never returns it, so every plan proposes it again.

  ```hcl
  variable "scim_bearer_token" {
    type      = string
    sensitive = true
    ephemeral = true
  }

  resource "onelogin_saml_apps" "scim" {
    name         = "SCIM app"
    connector_id = 45504

    bearer_token_wo         = var.scim_bearer_token
    bearer_token_wo_version = 1 # change this to send a new token

    configuration = {
      signature_algorithm = "SHA-256"
    }
  }
  ```

* `bearer_token_wo_version` - (Optional, Number) Change this to send `bearer_token_wo`
  on an update. Requires `bearer_token_wo`, and must be at least 1.

* `provisioning` - (Optional) Settings regarding the app's provisioning ability.
  * `enabled` - (Required) Indicates if provisioning is enabled for this app.


* `parameters` - (Optional) A set of parameters for this app. Define a separate `parameters` block for each parameter you want to configure.
  * `param_key_name` - (Required) Name to represent the parameter in OneLogin. This is used as the unique identifier for the parameter.

  * `safe_entitlements_enabled` - (Optional) Indicates that the parameter is used to support creating entitlements using OneLogin Mappings. Defaults to `false`.

  * `user_attribute_mappings` - (Optional) A user attribute to map values from. For custom attributes prefix the name of the attribute with `custom_attribute_`. For example, to map a custom attribute named "department", use `custom_attribute_department`.

  * `provisioned_entitlements` - (Optional) Provisioned access entitlements for the app. Defaults to `false`.

  * `skip_if_blank` - (Optional) Flag to let the SCIM provisioner know not include this value if it's blank. Defaults to `false`.

  * `user_attribute_macros` - (Optional) When `user_attribute_mappings` is set to `_macro_` this macro will be used to assign the parameter value.

  * `attributes_transformations` - (Optional) Describes how the app's attributes should be transformed.

  * `default_values` - (Optional) A list of default parameter values. A single value is sent to OneLogin as a plain string and several as an array, matching how the API stores them.

  * `include_in_saml_assertion` - (Optional) When true, this parameter will be included in a SAML assertion payload. Important for SAML attribute statements.

  * `label` - (Optional) The label for the parameter. This can only be set when creating a new parameter. It cannot be updated.

  * `values` - (Optional) A list of parameter values. A single value is sent to OneLogin as a plain string and several as an array, matching how the API stores them.


* `configuration` - (Optional) Settings on the app's Configuration tab, as a map of strings.
  Any setting the connector has can be given by its name, for example `audience`. A name
  the connector does not have fails the apply with a `400`. Settings left out are left
  alone, and changes to them in OneLogin are not reported as drift.

  `terraform import` records every setting the app has. If your configuration names fewer,
  the first plan after the import proposes removing the others. Applying it does not
  change them in OneLogin; it stops tracking them, and later plans are clean.

  * `signature_algorithm` - (Optional) Hashing algorithm to use for signing. Must be one of the following: `SHA-1` `SHA-256` `SHA-348` `SHA-512`. Left out, a new app gets OneLogin's default and an existing app keeps its current value.

  * `certificate_id` - (Optional) The ID of the certificate.

  * `provider_arn` - (Optional) The resource identifier of the provider.


## Attributes Reference

* `id` - App's unique ID in OneLogin.

* `allow_assumed_signin` - App sign in allowed when user assumed by account administrator.

* `auth_method` - The apps auth method. Refer to the [OneLogin Apps Documentation](https://developers.onelogin.com/api-docs/2/apps/app-resource) for a comprehensive list of available auth methods.

* `connector_id` - ID of the apps underlying connector. Dictates the type of app (e.g. AWS Multi-Role App).

* `description` - App description.

* `icon_url` - The url for the app's icon.

* `name` - The app's name.

* `notes` - Notes about the app.

* `tab_id` - The tab in which to display in OneLogin portal.

* `updated_at` - Timestamp for app's last update.

* `created_at` - Timestamp for app's creation.

* `bearer_token_wo_version` - The version last applied. The token itself is never in state.

* `policy_id` - The app policy assigned to the app. Settable; see the argument above.

* `brand_id` - The brand assigned to the app. Settable; see the argument above.

* `role_ids` - The roles assigned to the app, however they were assigned. Settable; see the argument above.

* `visible` - Indicates if the app is visible in the OneLogin portal.

* `parameters` - The parameters section contains parameterized attributes that have defined at the connector level as well as custom attributes that have been defined specifically for this app. Regardless of how they are defined, all parameters have the following attributes.
    * `attributes_transformations` - Describes how the app's attributes should be transformed.

    * `default_values` - The list of default parameter values.

    * `include_in_saml_assertion` - Dictates if the parameter needs to be included in a SAML assertion

    * `label` - The attribute label

    * `param_id` - The parameter ID.

    * `param_key_name` - The name of the parameter stored in OneLogin.

    * `provisioned_entitlements` -  Provisioned access entitlements for the app.

    * `safe_entitlements_enabled` - Indicates whether entitlements can be created.

    * `skip_if_blank` -  Flag to let the SCIM provisioner know not include this value if it's blank.

    * `user_attribute_macros` - When `user_attribute_mappings` is set to `_macro_` this macro will be used to assign the parameter value.

    * `user_attribute_mappings` - A user attribute to map values from. For custom attributes the name of the attribute is prefixed with `custom_attribute_`.

    * `values` - The list of parameter values.

* `provisioning` -  Settings regarding the app's provisioning ability.
    * `enabled` - Indicates if provisioning is enabled for this app.


* `configuration` - SAML settings that control the authentication e.g. signature hashing algorithm or provider
  * `signature_algorithm` - Hashing algorithm to use for signing.

  * `certificate_id` - The ID of the certificate.

  * `provider_arn` - The resource identifier of the provider.

* `sso` - The attributes included in the sso section are determined by the type of app. `sso` is read only and cannot be set in configuration; OneLogin supplies every value.
  * `metadata_url` - The URL for the sso metadata.

  * `acs_url` - The sso ACS URL.

  * `sls_url` - The sso SLS URL.

  * `issuer` - The certificate isssuer.

  * `certificate` - The SSO certificate generated by OneLogin.

    * `value` - Certificate value.

    * `id` - Certificate ID.

    * `name` - Certificate Name.

## Import

A SAML App can be imported via the OneLogin App ID.

```
$ terraform import onelogin_saml_apps.example_saml_app <app id>
```
