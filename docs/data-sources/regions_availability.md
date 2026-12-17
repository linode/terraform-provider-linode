---
page_title: "Linode: linode_regions_availability"
description: |-
  Provides details about compute instance plan availability in Linode regions.
---

# linode\_regions\_availability

Provides compute instance plan availability for Linode regions.
For more information, see the [Linode APIv4 docs](https://techdocs.akamai.com/linode-api/reference/get-regions-availability).

## Example Usage

```hcl
data "linode_regions_availability" "us_east" {
  filter = [{
    name   = "region"
    values = ["us-east"]
  }]
}

output "us_east_availability" {
  value = data.linode_regions_availability.us_east.availabilities
}
```

## Argument Reference

The following arguments are supported:

**NOTE:** Nested fields are tagged as either **Block** (declared as `field { ... }`) or **Nested Attribute** (declared as `field = { ... }`). See the [Blocks vs. Nested Attributes](../guides/blocks_vs_nested_attributes.md) guide for details.

* [`filter`](#filter) - (Optional, Nested Attribute Set) A set of filters used to select the returned entries.

## Filter

Each object in the `filter` nested attribute set supports the following arguments:

  * `name` - (Required) The field to filter by. Valid values are `region`, `plan`, and `available`.
  * `values` - (Required) One or more values to match.
  * `match_by` - (Optional) The comparison method: `exact`, `substring`, `sub`, `re`, or `regex`.

## Attributes Reference

The following attributes are exported:

* `id` - The data source's unique ID.

* `availabilities` - The matching compute instance plan availability entries. Each entry contains:
  * `region` - The Region ID.
  * `plan` - The compute instance plan ID.
  * `available` - Whether the plan is available in the region.
