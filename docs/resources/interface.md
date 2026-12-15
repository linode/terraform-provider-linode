---
page_title: "Linode: linode_interface"
description: |-
  Manages a Linode interface configuration.
---

# linode\_interface

Provides a Linode Interface resource that can be used to create, modify, and delete network interfaces for Linode instances. Interfaces allow you to configure public, VLAN, and VPC networking for your Linode instances.

This resource is specifically for Linode interfaces. If you are interested in deploying a Linode instance with a legacy config interface, please refer to the `linode_instance_config` resource documentation for details.

This resource is designed to work with explicitly defined disk and config resources for the Linode instance. See the [Complete Example with Linode](#complete-example-with-linode) section below for details.

For more information, see the [Linode APIv4 docs](https://techdocs.akamai.com/linode-api/reference/post-linode-instance-interface).

## Example Usage

### Public Interface Example

The following example shows how to create a public interface with specific IPv4 and IPv6 configurations.

```hcl
resource "linode_interface" "public" {
  linode_id = linode_instance.my-instance.id

  public = {
    ipv4 = {
      addresses = [
        {
          address = "auto",
          primary = true,
        }
      ]
    }
    ipv6 = {
      ranges = [
        {
          range = "/64"
        }
      ]
    }
  }
}
```

### IPv6-Only Public Interface Example

The following example shows how to create an IPv6-only public interface. Note that you must explicitly set `addresses = []` to prevent the automatic creation of an IPv4 address.

```hcl
resource "linode_interface" "ipv6_only" {
  linode_id = linode_instance.my-instance.id

  public = {
    ipv4 = {
      addresses = []  # Empty list prevents auto-creation of IPv4 address
    }
    ipv6 = {
      ranges = [
        {
          range = "/64"
        }
      ]
    }
  }
}
```

### VPC Interface Example

The following example shows how to create a VPC interface with custom IPv4 configuration and 1:1 NAT.

```hcl
resource "linode_interface" "vpc" {
  linode_id   = linode_instance.my-instance.id

  vpc = {
    subnet_id = 240213
    ipv4 = {
      addresses = [
        {
          address = "auto"
        }
      ]
      ranges = [
        {
          range = "/32"
        }
      ]
    }
  }
}
```

### VPC (IPv6) Interface Example

The following example shows how to create a public VPC interface with a custom IPv6 configuration.

```hcl
resource "linode_interface" "vpc" {
  linode_id   = linode_instance.my-instance.id

  vpc = {
    subnet_id = 12345
    
    ipv6 = {
      is_public = true
      
      slaac = [
        {
          range = "auto"
        }
      ]
      
      ranges = [
        {
          range = "auto"
        }
      ]
    }
  }
}
```

### VLAN Interface Example

The following example shows how to create a VLAN interface.

```hcl
resource "linode_interface" "vlan" {
  linode_id = linode_instance.web.id

  vlan = {
    vlan_label   = "web-vlan"
    ipam_address = "192.168.200.5/24"
  }
}
```

### Complete Example with Linode

```hcl
resource "linode_instance" "my-instance" {
  label                = "my-instance"
  region               = "us-mia"
  type                 = "g6-standard-1"
  interface_generation = "linode"
}

resource "linode_instance_config" "my-config" {

  # This is necessary to ensure the interface is created
  # before the config is booted with the Linode instance
  depends_on = [linode_interface.public]

  linode_id = linode_instance.my-instance.id
  label     = "my-config"

  device {
    device_name = "sda"
    disk_id     = linode_instance_disk.boot.id
  }

  booted = true
}

resource "linode_instance_disk" "boot" {
  label     = "boot"
  linode_id = linode_instance.my-instance.id
  size      = linode_instance.my-instance.specs[0].disk

  image     = "linode/debian12"
  root_pass = "this-is-NOT-a-safe-password"
}

resource "linode_interface" "public" {
  linode_id = linode_instance.my-instance.id
  public = {
    ipv4 = {
      addresses = [
        {
          address = "auto",
          primary = true,
        }
      ]
    }
    ipv6 = {
      ranges = [
        {
          range = "/64"
        }
      ]
    }
  }
}
```

## Argument Reference

The following arguments are supported:

**NOTE:** Nested fields are tagged as either **Block** (declared as `field { ... }`) or **Nested Attribute** (declared as `field = { ... }`). See the [Blocks vs. Nested Attributes](../guides/blocks_vs_nested_attributes.md) guide for details.

* `linode_id` - (Required) The ID of the Linode to assign this interface to.

* `firewall_id` - (Optional) The ID of an enabled firewall to secure a VPC or public interface. Not allowed for VLAN interfaces.

* `default_route` - (Optional, Nested Attribute) Indicates if the interface serves as the default route when multiple interfaces are eligible for this role. Referenced directly (e.g. `default_route.ipv4`).

  * `ipv4` - (Optional) If set to true, the interface is used for the IPv4 default route.

  * `ipv6` - (Optional) If set to true, the interface is used for the IPv6 default route.

* `public` - (Optional, Nested Attribute) Nested attributes object for a Linode public interface. At most one of `public`, `vlan`, `vpc`, or `rdma_vpc` may be specified. Referenced directly (e.g. `public.ipv4`).

  * `ipv4` - (Optional, Nested Attribute) IPv4 addresses for this interface. Referenced directly (e.g. `public.ipv4.addresses`).

    * `addresses` - (Optional, Nested Attribute List) IPv4 addresses configured for this Linode interface. Each object in this list supports:

      * `address` - (Optional) The IPv4 address. Defaults to "auto" for automatic assignment.

      * `primary` - (Optional) Whether this address is the primary address for the interface.

  * `ipv6` - (Optional, Nested Attribute) IPv6 addresses for this interface. Referenced directly (e.g. `public.ipv6.ranges`).

    * `ranges` - (Optional, Nested Attribute List) Configured IPv6 range in CIDR notation (2600:0db8::1/64) or prefix-only (/64). Each object in this list supports:

      * `range` - (Required) The IPv6 range.

* `vlan` - (Optional, Nested Attribute) Nested attributes object for a Linode VLAN interface. At most one of `public`, `vlan`, `vpc`, or `rdma_vpc` may be specified. Referenced directly (e.g. `vlan.ipam_address`).

  * `ipam_address` - (Optional) The VLAN interface's private IPv4 address in CIDR notation.

  * `vlan_label` - (Required) The VLAN's unique label. Must be between 1 and 64 characters.

* `vpc` - (Optional, Nested Attribute) Nested attributes object for a Linode VPC interface. At most one of `public`, `vlan`, `vpc`, or `rdma_vpc` may be specified. Referenced directly (e.g. `vpc.subnet_id`).

  * `subnet_id` - (Required) The VPC subnet identifier for this interface.

  * `ipv4` - (Optional, Nested Attribute) IPv4 configuration for the VPC interface. Referenced directly (e.g. `vpc.ipv4.addresses`).

    * `addresses` - (Optional, Nested Attribute List) Specifies the IPv4 addresses to use in the VPC subnet. Each object in this list supports:

      * `address` - (Optional) The IPv4 address. Defaults to "auto" for automatic assignment.

      * `primary` - (Optional) Whether this address is the primary address for the interface.

      * `nat_1_1_address` - (Optional) The 1:1 NAT IPv4 address used to associate a public IPv4 address with the interface's VPC subnet IPv4 address.

    * `ranges` - (Optional, Nested Attribute List) IPv4 ranges in CIDR notation (1.2.3.4/24) or prefix-only format (/24). Each object in this list supports:

      * `range` - (Required) The IPv4 range.

  * `ipv6` - (Optional, Nested Attribute) IPv6 assigned through `slaac` and `ranges`. If you create a VPC interface in a subnet with IPv6 and don’t specify `slaac` or `ranges`, a SLAAC range is added automatically. **NOTE: IPv6 VPCs may not currently be available to all users.** Referenced directly (e.g. `vpc.ipv6.is_public`).

    * `is_public` - (Optional) Indicates whether the IPv6 configuration profile interface is public. (Default `false`)

    * `slaac` - (Optional, Nested Attribute List) Defines IPv6 SLAAC address ranges. An address is automatically generated from the assigned /64 prefix using the Linode’s MAC address, just like on public IPv6 interfaces. Router advertisements (RA) are sent to the Linode, so standard SLAAC configuration works without any changes.

      * `range` - (Optional) The IPv6 network range in CIDR notation.

    * `ranges` - (Optional, Nested Attribute List) Defines additional IPv6 network ranges.

      * `range` - (Optional) The IPv6 network range in CIDR notation.

* `rdma_vpc` - (Optional, Nested Attribute) Nested attributes object for a Linode RDMA VPC interface. At most one of `public`, `vlan`, `vpc`, or `rdma_vpc` may be specified. **NOTE: RDMA VPC interfaces cannot be created or deleted via this resource; they can only be created as part of a GPUDirect RDMA Linode and may only be updated/read here. RDMA VPC interfaces may not currently be available to all users.** Referenced directly (e.g. `rdma_vpc.subnet_id`).

  * `subnet_id` - (Required) The ID of the RDMA VPC subnet this interface is attached to.

  * `ipv4` - (Optional) IPv4 configuration for the RDMA VPC interface.

    * `addresses` - (Optional) The list of IPv4 addresses for the RDMA VPC interface. Must contain exactly one element.

      * `address` - (Optional) The IPv4 address. Defaults to `auto` for automatic assignment from the subnet.

      * `primary` - (Optional) Whether this is the primary IPv4 address for the interface. Exactly one address must be primary.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The unique ID for this interface.

* `public` - (Nested Attribute) When a public interface is configured, the following computed attributes are available. Referenced directly (e.g. `public.ipv4`).

  * `ipv4` - (Nested Attribute) IPv4 configuration for the public interface. Referenced directly (e.g. `public.ipv4.assigned_addresses`).

    * `assigned_addresses` - (Computed, Nested Attribute Set) The IPv4 addresses exclusively assigned to this Linode interface. Each object in this set supports: Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

      * `address` - The assigned IPv4 address.

      * `primary` - Whether this address is the primary address for the interface.

    * `shared` - (Computed, Nested Attribute Set) The IPv4 addresses assigned to this Linode interface that are also shared with another Linode. Each object in this set supports: Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

      * `address` - The shared IPv4 address.

      * `linode_id` - The ID of the Linode that this address is shared with.

  * `ipv6` - (Nested Attribute) IPv6 configuration for the public interface. Referenced directly (e.g. `public.ipv6.assigned_ranges`).

    * `assigned_ranges` - (Computed, Nested Attribute Set) The IPv6 ranges exclusively assigned to this Linode interface. Each object in this set supports: Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

      * `range` - The assigned IPv6 range.

      * `route_target` - The public IPv6 address that the range is routed to.

    * `shared` - (Computed, Nested Attribute Set) The IPv6 ranges assigned to this Linode interface that are also shared with another Linode. Each object in this set supports: Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

      * `range` - The shared IPv6 range.

      * `route_target` - The public IPv6 address that the range is routed to.

    * `slaac` - (Computed, Nested Attribute Set) The public SLAAC and subnet prefix settings for this public interface. Each object in this set supports: Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

      * `address` - The SLAAC IPv6 address.

      * `prefix` - The subnet prefix length.

* `vpc` - (Nested Attribute) When a VPC interface is configured, the following computed attributes are available. Referenced directly (e.g. `vpc.subnet_id`).

  * `ipv4` - (Nested Attribute) IPv4 configuration for the VPC interface. Referenced directly (e.g. `vpc.ipv4.assigned_addresses`).

    * `assigned_addresses` - (Computed, Nested Attribute Set) The IPv4 addresses assigned for use in the VPC subnet, calculated from the `addresses` input. Each object in this set supports: Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

      * `address` - The assigned IPv4 address.

      * `primary` - Whether this address is the primary address for the interface.

      * `nat_1_1_address` - The assigned 1:1 NAT IPv4 address used to associate a public IPv4 address with the interface's VPC subnet IPv4 address.

    * `assigned_ranges` - (Computed, Nested Attribute Set) The IPv4 ranges assigned for use in the VPC subnet, calculated from the `ranges` input. Each object in this set supports: Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

      * `range` - The assigned IPv4 range.

    * `natgateway` - (Computed, Nested Attribute) The NAT gateway serving this VPC interface's IPv4 configuration. Read-only; NAT gateways are assigned through the VPC subnet. Null if none is assigned. Referenced directly (e.g. `vpc.ipv4.natgateway.id`).

      * `id` - The ID of the NAT gateway.

      * `label` - The label of the NAT gateway.

      * `addresses` - The public IPv4 addresses of the NAT gateway used by this interface.

      * `portset_assignments` - The number of portsets currently assigned to the NAT gateway.

      * `portset_capacity` - The maximum number of portsets the NAT gateway can assign.

      * `portsets` - (Nested Attribute List) The portsets assigned to the NAT gateway.

        * `address` - The public IP address of the portset.

        * `ports` - (Nested Attribute List) The port ranges assigned to the portset.

          * `start` - The first port in the range.

          * `end` - The last port in the range.

  * `ipv6` - (Nested Attribute) IPv6 assigned through `slaac` and `ranges`. **NOTE: IPv6 VPCs may not currently be available to all users.** Referenced directly (e.g. `vpc.ipv6.assigned_slaac`).

    * `assigned_slaac` - (Nested Attribute Set) Assigned IPv6 SLAAC address ranges to use in the VPC subnet, calculated from `slaac` input. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

      * `range` - The IPv6 network range in CIDR notation.

    * `assigned_ranges` - (Nested Attribute Set) Assigned additional IPv6 ranges to use in the VPC subnet, calculated from `ranges` input. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

      * `range` - The IPv6 network range in CIDR notation.

## Import

Interfaces can be imported using a Linode ID followed by an Interface ID, separated by a comma, e.g.

```sh
terraform import linode_interface.example 12345,67890
```

## Notes

* Each Linode instance can have up to 3 network interfaces.
* VLAN interfaces cannot be updated after creation and require recreation.
* VPC subnet IDs cannot be changed after interface creation.
* Firewall IDs are only supported for public and VPC interfaces, not for VLAN interfaces.
* When configuring multiple interfaces, use the `default_route` setting to specify which interface should handle default routing.
