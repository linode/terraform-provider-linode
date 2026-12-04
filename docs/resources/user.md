---
page_title: "Linode: linode_user"
description: |-
  Manages a Linode User.
---

# linode\_user

Manages a Linode User.
For more information, see the [Linode APIv4 docs](https://techdocs.akamai.com/linode-api/reference/post-user).

## Example Usage

Create an unrestricted user:

```terraform
resource "linode_user" "john" {
    username = "john123"
    email = "john@acme.io"
}
```

Create a restricted user with grants:

```terraform
resource "linode_user" "fooser" {
    username = "cooluser123"
    email = "cool@acme.io"
    restricted = true

    global_grants {
        add_linodes = true
        add_images = true
    }

    linode_grant {
        id = 12345
        permissions = "read_write"
    }
}
```

## Argument Reference

The following arguments are supported:

**NOTE:** Nested fields are tagged as either **Block** (declared as `field { ... }`) or **Nested Attribute** (declared as `field = { ... }`). See the [Blocks vs. Nested Attributes](../guides/blocks_vs_nested_attributes.md) guide for details.

* `username` - (required) The username of the user.

* `email` - (required) The email address of the user.

* `restricted` - (optional) If true, this user will only have explicit permissions granted.

Grant blocks can only be configured when `restricted = true`. When switching a user to unrestricted, remove all grant blocks. When switching back to restricted, the API starts the user with no grants; configure any required grants explicitly.

* [`global_grants`](#global-grants) - (optional, Block) A structure containing the Account-level grants a User has. Referenced with an index (e.g. `global_grants.0.account_access`).

The following arguments are sets of [entity grants](#entity-grants):

Omitting all blocks for an entity grant set removes all grants of that type from the user.

* `domain_grant` - (optional, Block Set) The domains the user has permissions access to. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* `firewall_grant` - (optional, Block Set) The firewalls the user has permissions access to. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* `image_grant` - (optional, Block Set) The images the user has permissions access to. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* `linode_grant` - (optional, Block Set) The Linodes the user has permissions access to. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* `longview_grant` - (optional, Block Set) The longview the user has permissions access to. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* `nodebalancer_grant` - (optional, Block Set) The NodeBalancers the user has permissions access to. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* `stackscript_grant` - (optional, Block Set) The StackScripts the user has permissions access to. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* `volume_grant` - (optional, Block Set) The volumes the user has permissions access to. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

* `vpc_grant` - (optional, Block Set) The Virtual Private Clouds (VPCs) the user has permissions access to. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

## Attributes Reference

In addition to all the arguments above, the following attributes are exported.

* `user_type` - The type of this user.

* `tfa_enabled` - Whether the user has two-factor-authentication enabled.

* `tfa_enforced` - Whether the account policy and exemptions require this user to use two-factor authentication. Read-only; manage exemptions with [`linode_account_tfa_optional_users`](account_tfa_optional_users.md). This does not indicate whether the user has configured 2FA.

* `ssh_keys` - A list of the User's SSH keys.

## Global Grants

* `account_access` - (optional) The level of access this User has to Account-level actions, like billing information. (`read_only`, `read_write`)

* `add_domains` - (optional) If true, this User may add Domains.

* `add_databases` - (optional) If true, this User may add Databases.

* `add_firewalls` - (optional) If true, this User may add Firewalls.

* `add_images` - (optional) If true, this User may add Images.

* `add_linodes` - (optional) If true, this User may create Linodes.

* `add_longview` - (optional) If true, this User may create Longview clients and view the current plan.

* `add_nodebalancers` - (optional) If true, this User may add NodeBalancers.

* `add_stackscripts` - (optional) If true, this User may add StackScripts.

* `add_vpcs` - (optional) If true, this User may add Virtual Private Clouds (VPCs).

* `cancel_account` - (optional) If true, this User may cancel the entire Account.

* `longview_subscription` - (optional) If true, this User may manage the Account’s Longview subscription.

## Entity Grants

* `id` - (required) The ID of the entity this grant applies to.

* `permissions` - (required) The level of access this User has to this entity. (`read_only`, `read_write`)
