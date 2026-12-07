---
page_title: "Linode: linode_instance_types"
description: |-
  Provides information about Linode Instance types that match a set of filters.
---

# Data Source: linode\_instance_types

Provides information about Linode Instance types that match a set of filters.
For more information, see the [Linode APIv4 docs](https://techdocs.akamai.com/linode-api/reference/get-linode-types).

## Example Usage

Get information about all Linode Instance types with a certain number of VCPUs:

```hcl
data "linode_instance_types" "specific-types" {
  filter {
    name = "vcpus"
    values = [2]
  }
}

output "type_ids" {
  value = data.linode_instance_types.specific-types.types.*.id
}
```

Get information about all Linode Instance types:

```hcl
data "linode_instance_types" "all-types" {}

output "type_ids" {
  value = data.linode_instance_types.all-types.types.*.id
}
```

Check whether a type is available in a region before creating an instance:

```hcl
variable "region" {
  type = string
}

variable "instance_type" {
  type = string
}

data "linode_instance_types" "available" {
  region = var.region
}

resource "linode_instance" "example" {
  label  = "example"
  region = var.region
  type   = var.instance_type

  lifecycle {
    precondition {
      condition     = contains([for t in data.linode_instance_types.available.types : t.id], var.instance_type)
      error_message = "The selected instance type is not available in the selected region."
    }
  }
}
```

The precondition can be evaluated during planning when the region and type are
known then. Otherwise, Terraform may defer the data source read and the check
until apply. Availability can change after the check and does not guarantee
that the account can create the instance.

## Argument Reference

The following arguments are supported:

**NOTE:** Nested fields are tagged as either **Block** (declared as `field { ... }`) or **Nested Attribute** (declared as `field = { ... }`). See the [Blocks vs. Nested Attributes](../guides/blocks_vs_nested_attributes.md) guide for details.

* [`filter`](#filter) - (Optional, Block Set) A set of filters used to select Linode Instance types that meet certain requirements.

* `order_by` - (Optional) The attribute to order the results by. See the [Filterable Fields section](#filterable-fields) for a list of valid fields.

* `order` - (Optional) The order in which results should be returned. (`asc`, `desc`; default `desc`)

* `region` - (Optional) The region ID. Only types reported as available in this region are returned. This can be combined with the other filters.

### Filter

* `name` - (Required) The name of the field to filter by. See the [Filterable Fields section](#filterable-fields) for a complete list of filterable fields.

* `values` - (Required) A list of values for the filter to allow. These values should all be in string form.

* `match_by` - (Optional) The method to match the field by. (`exact`, `regex`, `substring`; default `exact`)

## Attributes Reference

Each Linode Instance type will be stored in the `types` attribute and will export the following attributes:

* `types` - (Nested Attribute List) The Linode Instance types returned by this data source.

* `id` - The ID representing the Linode Type.

* `label` - The Linode Type's label is for display purposes only.

* `class` - The class of the Linode Type. See all classes [here](https://techdocs.akamai.com/linode-api/reference/get-linode-types).

* `disk` - The Disk size, in MB, of the Linode Type.

* `price` - (Read-Only Object List) The base cost for this Linode Type. Referenced with an index (e.g. `price[0].hourly`).

* `price[0].hourly` -  Cost (in US dollars) per hour.

* `price[0].monthly` - Cost (in US dollars) per month.

* `addons` - (Read-Only Object List) Add-on information for this Linode Type. Referenced with an index (e.g. `addons[0].backups`).

* `addons[0].backups` - (Read-Only Object List) Backup add-on pricing for this Linode Type. Referenced with an index (e.g. `addons[0].backups[0].price`).

* `addons[0].backups[0].price` - (Read-Only Object List) Backup add-on costs for this Linode Type. Referenced with an index (e.g. `addons[0].backups[0].price[0].hourly`).

* `addons[0].backups[0].price[0].hourly` - The cost (in US dollars) per hour to add Backups service.

* `addons[0].backups[0].price[0].monthly` - The cost (in US dollars) per month to add Backups service.

* `region_prices` - (Read-Only Object List) Region-specific pricing for this Linode Type. Referenced with an index (e.g. `region_prices[0].id`).

* `region_prices.*.id` - The name of the Linode Region this entry corresponds to.

* `region_prices.*.hourly` - The hourly price of this plan for the given region.

* `region_prices.*.monthly` - The monthly price of this plan for the given region.

* `network_out` - The Mbits outbound bandwidth allocation.

* `memory` - The amount of RAM included in this Linode Type.

* `transfer` - The monthly outbound transfer amount, in MB.

* `vcpus` - The number of VCPU cores this Linode Type offers.

* `accelerated_devices` - The number of VPUs this Linode Type offers.

## Filterable Fields

* `class`

* `disk`

* `gpus`

* `label`

* `memory`

* `network_out`

* `transfer`

* `vcpus`
