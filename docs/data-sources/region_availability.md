---
page_title: "Linode: linode_region_availability"
description: |-
  Provides details about compute instance plan availability in a Linode region.
---

# linode\_region\_availability

Provides compute instance plan availability for a specific Linode region.
For more information, see the [Linode APIv4 docs](https://techdocs.akamai.com/linode-api/reference/get-region-availability).

## Example Usage

```hcl
data "linode_region_availability" "us_east" {
  id = "us-east"
}

output "us_east_availability" {
  value = data.linode_region_availability.us_east.availabilities
}
```

## Argument Reference

* `id` - (Required) The ID of the region to select.

## Attributes Reference

The following attributes are exported:

* `availabilities` - The compute instance plan availability entries for the region. Each entry contains:
  * `region` - The Region ID.
  * `plan` - The compute instance plan ID.
  * `available` - Whether the plan is available in the region.
