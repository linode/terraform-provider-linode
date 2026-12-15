---
page_title: "Linode: linode_users"
description: |-
  Lists Users on your Account. Users may access all or part of your Account based on their restricted status and grants. An unrestricted User may access everything on the account, whereas restricted User may only access entities or perform actions they’ve been given specific grants to.
---

# linode\_users

Provides information about Linode users that match a set of filters.
For more information, see the [Linode APIv4 docs](https://techdocs.akamai.com/linode-api/reference/get-users).

```hcl
data "linode_users" "filtered-users" {
  filter {
    name = "username"
    values = ["test-user"]
  }
}

output "users" {
  value = data.linode_users.filtered-users.users
}
```

## Argument Reference

The following arguments are supported:

**NOTE:** Nested fields are tagged as either **Block** (declared as `field { ... }`) or **Nested Attribute** (declared as `field = { ... }`). See the [Blocks vs. Nested Attributes](../guides/blocks_vs_nested_attributes.md) guide for details.

* [`filter`](#filter) - (Optional, Block Set) A set of filters used to select Linode users that meet certain requirements.

* `order_by` - (Optional) The attribute to order the results by. See the [Filterable Fields section](#filterable-fields) for a list of valid fields.

* `order` - (Optional) The order in which results should be returned. (`asc`, `desc`; default `desc`)

### Filter

* `name` - (Required) The name of the field to filter by. See the [Filterable Fields section](#filterable-fields) for a complete list of filterable fields.

* `values` - (Required) A list of values for the filter to allow. These values should all be in string form.

* `match_by` - (Optional) The method to match the field by. (`exact`, `regex`, `substring`; default `exact`)

## Attributes Reference

Each Linode user will be stored in the `users` attribute and will export the following attributes:

* `users` - (Nested Attribute List) The returned list of Users. Referenced by index (e.g. `users[0].username`).

* `username` - This User's username. This is used for logging in, and may also be displayed alongside actions the User performs (for example, in Events or public StackScripts).

* `ssh_keys` - A list of SSH Key labels added by this User. These are the keys that will be deployed if this User is included in the authorized_users field of a create Linode, rebuild Linode, or create Disk request.

* `email` - The email address for this User, for account management communications, and may be used for other communications as configured.

* `restricted` - If true, this User must be granted access to perform actions or access entities on this Account.

* `user_type` - The type of this user.

* [`global_grants`](#global-grants) - (Read-Only Object List) The Account-level grants a User has. Referenced with an index (e.g. `global_grants[0].account_access`).

* [`database_grant`](#grant) - (Read-Only Object Set) The grants this User has pertaining to Databases on this Account. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* [`domain_grant`](#grant) - (Read-Only Object Set) The grants this User has pertaining to Domains on this Account. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* [`firewall_grant`](#grant) - (Read-Only Object Set) The grants this User has pertaining to Firewalls on this Account. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* [`image_grant`](#grant) - (Read-Only Object Set) The grants this User has pertaining to Images on this Account. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* [`linode_grant`](#grant) - (Read-Only Object Set) The grants this User has pertaining to Linodes on this Account. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* [`longview_grant`](#grant) - (Read-Only Object Set) The grants this User has pertaining to Longview Clients on this Account. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* [`nodebalancer_grant`](#grant) - (Read-Only Object Set) The grants this User has pertaining to NodeBalancers on this Account. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* [`stackscript_grant`](#grant) - (Read-Only Object Set) The grants this User has pertaining to StackScripts on this Account. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* [`volume_grant`](#grant) - (Read-Only Object Set) The grants this User has pertaining to Volumes on this Account. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* [`vpc_grant`](#grant) - (Read-Only Object Set) The grants this User has pertaining to Virtual Private Clouds (VPCs) on this Account. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* `id` - The unique identifier for this DataSource.

* `password_created` - The date and time when this User’s current password was created. User passwords are first created during the Account sign-up process, and updated using the Reset Password webpage. null if this User has not created a password yet.

* `tfa_enabled` - A boolean value indicating if the User has Two Factor Authentication (TFA) enabled.

* `tfa_enforced` - Whether the account policy and exemptions require this user to use two-factor authentication, independently of whether it is enabled.

* `verified_phone_number` - The phone number verified for this User Profile with the Phone Number Verify command. null if this User Profile has no verified phone number.

### Global Grants

* `account_access` - The level of access this User has to Account-level actions, like billing information. A restricted User will never be able to manage users. (`read_only`, `read_write`)

* `add_databases` - If true, this User may add Managed Databases.

* `add_domains` - If true, this User may add Domains.

* `add_firewalls` - If true, this User may add Firewalls.

* `add_images` - If true, this User may add Images.

* `add_linodes` - If true, this User may create Linodes.

* `add_longview` - If true, this User may create Longview clients and view the current plan.

* `add_nodebalancers` - If true, this User may add NodeBalancers.

* `add_stackscritps` - If true, this User may add StackScripts.

* `add_volumes` - If true, this User may add Volumes.

* `add_vpcs` - If true, this User may add Virtual Private Clouds (VPCs).

* `cancel_account` - If true, this User may cancel the entire Account.

* `longview_subscription` - If true, this User may manage the Account’s Longview subscription.

### Grant

* `id` - The ID of entity this grant applies to.

* `label` - The current label of the entity this grant applies to, for display purposes.

* `permissions` - The level of access this User has to this entity. If null, this User has no access.

## Filterable Fields

* `username`

* `email`

* `restricted`

* `user_type`

* `password_created`

* `tfa_enabled`

* `tfa_enforced`

* `verified_phone_number`
