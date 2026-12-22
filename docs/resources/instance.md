---
page_title: "Linode: linode_instance"
description: |-
  Manages a Linode instance.
---

# linode\_instance

Provides a Linode Instance resource.  This can be used to create, modify, and delete Linodes.
For more information, see [Getting Started with Linode](https://linode.com/docs/getting-started/) and the [Linode APIv4 docs](https://techdocs.akamai.com/linode-api/reference/post-linode-instance).

The Linode Guide, [Use Terraform to Provision Linode Environments](https://www.linode.com/docs/applications/configuration-management/how-to-build-your-infrastructure-using-terraform-and-linode/), provides step-by-step guidance and additional examples.

Linode Instances can also use [provisioners](https://www.terraform.io/docs/provisioners/index.html).

## Example Usage

### Simple Linode Instance

The following example shows how one might use this resource to configure a Linode instance.

```hcl
resource "linode_instance" "web" {
  label           = "simple_instance"
  image           = "linode/ubuntu22.04"
  region          = "us-central"
  type            = "g6-standard-1"
  authorized_keys = ["ssh-rsa AAAA...Gw== user@example.local"]
  root_pass       = "this-is-not-a-safe-password"

  tags       = ["foo"]
  swap_size  = 256
  private_ip = true
}

```

### Linode Instance Without Root Password

When deploying from an image, you can use `authorized_keys` or `authorized_users` instead of `root_pass`. At least one of the three must be provided.

```hcl
resource "linode_instance" "web" {
  label           = "simple_instance"
  image           = "linode/ubuntu22.04"
  region          = "us-central"
  type            = "g6-standard-1"
  authorized_keys = ["ssh-rsa AAAA...Gw== user@example.local"]
}
```

### Linode Instance with Explicit Networking Interfaces

You can add a VPC or VLAN interface directly to a Linode instance resource.

```hcl
resource "linode_instance" "web" {
  label           = "simple_instance"
  image           = "linode/ubuntu22.04"
  region          = "us-central"
  type            = "g6-standard-1"
  authorized_keys = ["ssh-rsa AAAA...Gw== user@example.local"]
  root_pass       = "this-is-not-a-safe-password"

  interface {
    purpose = "public"
  }

  interface {
    purpose   = "vpc"
    subnet_id = 123
    ipv4 {
      vpc = "10.0.4.250"
    }
  }

  tags       = ["foo"]
  swap_size  = 256
  private_ip = true
}
```

### Linode Instance with Explicit Configs and Disks

Using explicit Instance Configs and Disks it is possible to create a more elaborate Linode instance. This can be used to provision multiple disks and volumes during Instance creation.

```hcl
data "linode_profile" "me" {}

resource "linode_instance" "web" {
  label      = "complex_instance"
  tags       = ["foo"]
  region     = "us-central"
  type       = "g6-nanode-1"
  private_ip = true
}

resource "linode_volume" "web_volume" {
  label  = "web_volume"
  size   = 20
  region = "us-central"
}

resource "linode_instance_disk" "boot_disk" {
  label     = "boot"
  linode_id = linode_instance.web.id

  size  = 3000
  image = "linode/ubuntu22.04"

  # Any of authorized_keys, authorized_users, and root_pass
  # can be used for provisioning.
  authorized_keys  = ["ssh-rsa AAAA...Gw== user@example.local"]
  authorized_users = [data.linode_profile.me.username]
  root_pass        = "terr4form-test"
}

resource "linode_instance_config" "boot_config" {
  label     = "boot_config"
  linode_id = linode_instance.web.id

  device {
    device_name = "sda"
    disk_id     = linode_instance_disk.boot_disk.id
  }

  device {
    device_name = "sdb"
    volume_id   = linode_volume.web_volume.id
  }

  root_device = "/dev/sda"
  kernel      = "linode/latest-64bit"
  booted      = true
}

```

### Linode Instance Assigned to a Placement Group

The following example shows how one might use this resource to configure a Linode instance assigned to a
Placement Group.

```hcl
resource "linode_instance" "my-instance" {
  label           = "my-instance"
  region          = "us-mia"
  type            = "g6-standard-1"

  placement_group {
    id = 12345
  }
}

```

## Argument Reference

The following arguments are supported:

**NOTE:** Nested fields are tagged as either **Block** (declared as `field { ... }`) or **Nested Attribute** (declared as `field = { ... }`). See the [Blocks vs. Nested Attributes](../guides/blocks_vs_nested_attributes.md) guide for details.

* `region` - (Required) This is the location where the Linode is deployed. Examples are `"us-east"`, `"us-west"`, `"ap-south"`, etc. See all regions [here](https://api.linode.com/v4/regions). *Changing `region` will trigger a migration of this Linode. Migration operations are typically long-running operations, so the [update timeout](#timeouts) should be adjusted accordingly.*.

* `type` - (Required) The Linode type defines the pricing, CPU, disk, and RAM specs of the instance. Examples are `"g6-nanode-1"`, `"g6-standard-2"`, `"g6-highmem-16"`, `"g6-dedicated-16"`, etc. See all types [here](https://api.linode.com/v4/linode/types).

- - -

* `label` - (Optional) The Linode's label is for display purposes only. If no label is provided for a Linode, a default will be assigned.

* `tags` - (Optional) A list of tags applied to this object. Tags are case-insensitive and are for organizational purposes only.

* `locks` - (Read-Only) A list of locks applied to this Linode.

* `maintenance_policy` - (Optional) The maintenance policy of this Linode instance. Examples are `"linode/migrate"` and `"linode/power_off_on"`. Defaults to the default maintenance policy of the account.

* `private_ip` - (Optional) If true, the created Linode will have private networking enabled, allowing use of the 192.168.128.0/17 network within the Linode's region. It can be enabled on an existing Linode but it can't be disabled.

* `shared_ipv4` - (Optional) A set of IPv4 addresses to be shared with the Instance. These IP addresses can be both private and public, but must be in the same region as the instance.

* `metadata` - (Optional, Block) Various fields related to the Linode Metadata service. Declared as `metadata { ... }` and referenced with an index (e.g. `metadata[0].user_data`).

* `metadata[0].user_data` - (Optional) The base64-encoded user-defined data exposed to this instance through the Linode Metadata service. Refer to the base64encode(...) function for information on encoding content for this field.

* `placement_group` - (Optional, Block) Fields related to the Placement Group this Linode is assigned to. Declared as `placement_group { ... }` and referenced with an index (e.g. `placement_group[0].id`).

* `placement_group[0].id` - (Optional) The ID of the Placement Group to assign this Linode to.

* `placement_group_externally_managed` - (Optional) If true, changes to the Linode's assigned Placement Group will be ignored. This is necessary when using this resource in conjunction with the [linode_placement_group_assignment](placement_group_assignment.md) resource.

* `resize_disk` - (Optional) If true, changes in Linode type will attempt to upsize or downsize implicitly created disks. This must be false if explicit disks are defined. *This is an irreversible action as Linode disks cannot be automatically downsized.*

* `alerts` - (Optional, Block) The alert thresholds for this Linode. Declared as `alerts { ... }` and referenced with an index (e.g. `alerts[0].cpu`).

* `alerts[0].cpu` - (Optional) (Update-Only) The percentage of CPU usage required to trigger an alert. If the average CPU usage over two hours exceeds this value, we'll send you an alert. If this is set to 0, the alert is disabled.

* `alerts[0].network_in` - (Optional) (Update-Only) The amount of incoming traffic, in Mbit/s, required to trigger an alert. If the average incoming traffic over two hours exceeds this value, we'll send you an alert. If this is set to 0 (zero), the alert is disabled.

* `alerts[0].network_out` - (Optional) (Update-Only) The amount of outbound traffic, in Mbit/s, required to trigger an alert. If the average outbound traffic over two hours exceeds this value, we'll send you an alert. If this is set to 0 (zero), the alert is disabled.

* `alerts[0].transfer_quota` - (Optional) (Update-Only) The percentage of network transfer that may be used before an alert is triggered. When this value is exceeded, we'll alert you. If this is set to 0 (zero), the alert is disabled.

* `alerts[0].io` - (Optional) (Update-Only) The amount of disk IO operation per second required to trigger an alert. If the average disk IO over two hours exceeds this value, we'll send you an alert. If set to 0, this alert is disabled.

* `alerts[0].system_alerts` - (Optional) A list of system alerts associated with current instance. (**Note: v4beta only and may not currently be available to all users.**)

* `alerts[0].user_alerts` - (Optional) A list of user alerts associated with current instance. (**Note: v4beta only and may not currently be available to all users.**)

* `backups_enabled` - (Optional) If this field is set to true, the created Linode will automatically be enrolled in the Linode Backup service. This will incur an additional charge. The cost for the Backup service is dependent on the Type of Linode deployed.

* `watchdog_enabled` - (Optional) The watchdog, named Lassie, is a Shutdown Watchdog that monitors your Linode and will reboot it if it powers off unexpectedly. It works by issuing a boot job when your Linode powers off without a shutdown job being responsible. To prevent a loop, Lassie will give up if there have been more than 5 boot jobs issued within 15 minutes.

* `booted` - (Optional) If true, then the instance is kept or converted into in a running state. If false, the instance will be shutdown. If unspecified, the Linode's power status will not be managed by the Provider.

* `migration_type` - (Optional) The type of migration to use when updating the type or region of a Linode. (`cold`, `warm`; default `cold`)

* `network_helper` - (Optional) Enables the Network Helper feature. The default value is determined by the network_helper setting in the account settings.

* [`interface`](#interface) - (Optional) A list of network interfaces to be assigned to the Linode on creation. If an explicit config or disk is defined, interfaces must be declared in the [`config` block](#configs).

* [`linode_interfaces`](#linode_interfaces) - (Optional) A list of new-generation Linode Interfaces (`public`, `vlan`, `vpc`, `rdma_vpc`) to attach to the Linode at creation. Requires `interface_generation = "linode"`. Conflicts with `interface`, `disk`, and `config`. **NOTE:** RDMA VPC interfaces may not currently be available to all users.

* `interface_generation` - (Optional) Specifies the interface type for the Linode. If set to `linode`, Linode interfaces must be created using a separate resource before this Linode can be booted. (`linode`, `legacy_config`; default is determined by the account `interfaces_for_new_linodes` setting)

* TODO(Linode Interfaces): Link to a usage example using the `linode_instance_interface` resource

* `firewall_id` - (Optional) The ID of the Firewall to attach to the instance upon creation. *Changing `firewall_id` forces the creation of a new Linode Instance.*

* `disk_encryption` - (Optional) The disk encryption policy for this instance. (`enabled`, `disabled`; default `enabled` in supported regions)

* `ipv4` - (Optional) A set of reserved IPv4 addresses to assign to this Linode on creation.

  * **NOTE: IP reservation is not currently available to all users.**

### Simplified Resource Arguments

Just as the Linode API provides, these fields are for the most common provisioning use case, a single data disk, a single swap disk, and a single config.  These arguments are not compatible with `disk` and `config` fields, described later.

* `backup_id` - (Optional) A Backup ID from another Linode's available backups. Your User must have read_write access to that Linode, the Backup must have a status of successful, and the Linode must be deployed to the same region as the Backup. See /linode/instances/{linodeId}/backups for a Linode's available backups. This field and the image field are mutually exclusive. *This value can not be imported.* *Changing `backup_id` forces the creation of a new Linode Instance.*

* `image` - (Optional) An Image ID to deploy the Disk from. Official Linode Images start with linode/, while your Images start with `private/`. See [images](https://api.linode.com/v4/images) for more information on the Images available for you to use. Examples are `linode/debian12`, `linode/fedora39`, `linode/ubuntu22.04`, `linode/arch`, and `private/12345`. See all images [here](https://api.linode.com/v4/linode/images) (Requires a personal access token; docs [here](https://techdocs.akamai.com/linode-api/reference/get-images)). *This value can not be imported.* *Changing `image` forces the creation of a new Linode Instance.*

* `root_pass` - (Optional with `image`) The initial password for the `root` user account. When `image` is provided, at least one of `root_pass`, `authorized_keys`, or `authorized_users` must be specified. Updating this field in-place causes Terraform to request a root password reset via the Linode API, which may require powering the Linode off and back on to apply the change. When `skip_implicit_reboots` is enabled and the instance is running, the provider may be unable to perform the required reboot and the update can fail. Plan for potential downtime when changing this value. *This value can not be imported.*

* `authorized_keys` - (Optional) A list of SSH public keys to deploy for the root user on the newly created Linode. When `image` is provided, at least one of `root_pass`, `authorized_keys`, or `authorized_users` must be specified. *This value can not be imported.* *Changing `authorized_keys` forces the creation of a new Linode Instance.*

* `authorized_users` - (Optional) A list of Linode usernames. If the usernames have associated SSH keys, the keys will be appended to the `root` user's `~/.ssh/authorized_keys` file automatically. When `image` is provided, at least one of `root_pass`, `authorized_keys`, or `authorized_users` must be specified. *This value can not be imported.* *Changing `authorized_users` forces the creation of a new Linode Instance.*

* `stackscript_id` - (Optional with `image`) The StackScript to deploy to the newly created Linode. If provided, 'image' must also be provided, and must be an Image that is compatible with this StackScript. Only valid with the top-level `image` attribute (implicit disks), not with explicit disks; set this on the disk instead. *This value can not be imported.* *Changing `stackscript_id` forces the creation of a new Linode Instance.*

* `stackscript_data` - (Optional with `image`) An object containing responses to any User Defined Fields present in the StackScript being deployed to this Linode. Only accepted if 'stackscript_id' is given. The required values depend on the StackScript being deployed. Only valid with the top-level `image` attribute (implicit disks), not with explicit disks; set this on the disk instead. *This value can not be imported.* *Changing `stackscript_data` forces the creation of a new Linode Instance.*

* `swap_size` - (Optional with `image`) When deploying from an Image, this field is optional with a Linode API default of 512mb, otherwise it is ignored. This is used to set the swap disk size for the newly-created Linode.

* `kernel` - (Optional) The kernel to deploy with when creating a Linode. Example values are `linode/latest-64bit`, `linode/grub2`, etc. See all kernels [here](https://api.linode.com/v4/linode/kernels). *This value can not be imported.* *Changing `kernel` forces the creation of a new Linode Instance.*

* `boot_size` - (Optional) The size of the boot disk in MB for the newly-created Linode. Must be at least 8192 MB. The combined `boot_size` and `swap_size` must not exceed the total disk size provided by the instance's plan. *This value can not be imported.* *Changing `boot_size` forces the creation of a new Linode Instance.*

### Disk and Config Arguments

**NOTICE:** Creating explicit disks and configs within the `linode_instance` resource is deprecated. Use the `linode_instance_disk` and `linode_instance_config` resources for all new explicit config/disk configurations.

Instances which do not explicitly declare `disk`s have default boot and swap disks created. The swap disk will be allocated with the value of the `swap_size` attribute and the boot disk will take up the remainder of disk space alotted by the instance type's specification. When the swap size is changed, the boot disk will scale as needed. When the linode's type is changed to a larger config the boot disk will scale up to fill the disk alottment, but the boot disk will _not_ scale down to a smaller type. In order to downsize an instance, you must switch to an [explicit disk configuration](#Linode-Instance-with-explicit-Configs-and-Disks).

By specifying the `disk` and `config` fields for a Linode instance, it is possible to use non-standard kernels, boot with and provision multiple disks, and modify the boot behaviors (`helpers`) of the Linode.

* `boot_config_label` - (Optional) The Label of the Instance Config that should be used to boot the Linode instance.  If there is only one `config`, the `label` of that `config` will be used as the `boot_config_label`. *This value can not be imported.*

#### Disks

**NOTICE:** Creating explicit disks within the `linode_instance` resource is deprecated. Use the `linode_instance_disk` resource for all new configurations.

* `disk` - (Optional, Block List) The disks to create for this Linode.

  * `label` - (Required) The disks label, which acts as an identifier in Terraform.  This must be unique within each Linode Instance.

  * `size` - (Required) The size of the Disk in MB.

  * `id` - (Computed) The ID of the disk in the Linode API.

  * `filesystem` - (Optional) The Disk filesystem can be one of: `"raw"`, `"swap"`, `"ext3"`, `"ext4"`, or `"initrd"` which has a max size of 32mb and can be used in the config `initrd` (not currently supported in this Terraform Provider).

  * `read_only` - (Optional) If true, this Disk is read-only.

  * `image` - (Optional) An Image ID to deploy the Disk from. Official Linode Images start with linode/, while your Images start with private/. See /images for more information on the Images available for you to use. Examples are `linode/debian12`, `linode/fedora39`, `linode/ubuntu22.04`, `linode/arch`, and `private/12345`. See all images [here](https://api.linode.com/v4/images). *Changing `image` forces the creation of a new Linode Instance.*

  * `authorized_keys` - (Optional with `image`) A list of SSH public keys to deploy for the root user on the newly created Linode. Only accepted if `image` is provided. *This value can not be imported.* *Changing `authorized_keys` forces the creation of a new Linode Instance.*

  * `authorized_users` - (Optional with `image`) A list of Linode usernames. If the usernames have associated SSH keys, the keys will be appended to the `root` user's `~/.ssh/authorized_keys` file automatically. *This value can not be imported.* *Changing `authorized_users` forces the creation of a new Linode Instance.*

  * `root_pass` - (Optional with `image`) The initial password for the `root` user account. When `image` is provided on the disk, at least one of `root_pass`, `authorized_keys`, or `authorized_users` must be specified. *This value can not be imported.*

  * `stackscript_id` - (Optional with `image`) The StackScript to deploy to the newly created Linode. If provided, 'image' must also be provided, and must be an Image that is compatible with this StackScript. *This value can not be imported.* *Changing `stackscript_id` forces the creation of a new Linode Instance.*

  * `stackscript_data` - (Optional with `image`) An object containing responses to any User Defined Fields present in the StackScript being deployed to this Linode. Only accepted if 'stackscript_id' is given. The required values depend on the StackScript being deployed.  *This value can not be imported.* *Changing `stackscript_data` forces the creation of a new Linode Instance.*

#### Configs

Configuration profiles define the VM settings and boot behavior of the Linode Instance.  Multiple configurations profiles can be provided but their `label` values must be unique.

**NOTICE:** Creating explicit configs within the `linode_instance` resource is deprecated. Use the `linode_instance_config` resource for all new configurations.

* `config` - (Optional, Block List) The configuration profiles to create for this Linode.

  * `label` - (Required) The Config's label for display purposes.  Also used by `boot_config_label`.

  * `helpers` - (Optional, Block) Helpers enabled when booting to this Linode Config. Referenced with an index (e.g. `helpers[0].distro`).

    * `updatedb_disabled` - (Optional) Disables updatedb cron job to avoid disk thrashing.

    * `distro` - (Optional) Controls the behavior of the Linode Config's Distribution Helper setting.

    * `modules_dep` - (Optional) Creates a modules dependency file for the Kernel you run.

    * `network` - (Optional) Controls the behavior of the Linode Config's Network Helper setting, used to automatically configure additional IP addresses assigned to this instance.

  * `devices` - (Optional, Block) A list of `disk` or `volume` attachments for this `config`.  If the `boot_config_label` omits a `devices` block, the Linode will not be booted. Referenced with an index (e.g. `devices[0].sda`).

    * `sda` ... `sdbl` - (Optional, Block) Device slots for attaching disks and volumes (named `sda`-`sdz`, `sdaa`-`sdaz`, `sdba`-`sdbl`). The maximum number of available devices is determined by the instance type's RAM (up to 64 devices). Each slot accepts either a Disk or Volume via `disk_label` or `volume_id`. Referenced with an index (e.g. `sda[0].disk_label`).

      * `disk_label` - (Optional) The `label` of the `disk` to map to this `device` slot.

      * `volume_id` - (Optional) The Volume ID to map to this `device` slot.

      * `disk_id` - (Computed) The Disk ID of the associated `disk_label`, if used.

    * `kernel` - (Optional) - A Kernel ID to boot a Linode with. Default is based on image choice. Examples are `linode/latest-64bit`, `linode/grub2`, `linode/direct-disk`, etc. See all kernels [here](https://api.linode.com/v4/linode/kernels). Note that this is a paginated API endpoint ([docs](https://techdocs.akamai.com/linode-api/reference/get-kernels)).

    * `run_level` - (Optional) - Defines the state of your Linode after booting. Defaults to `"default"`.

    * `virt_mode` - (Optional) - Controls the virtualization mode. Defaults to `"paravirt"`.

    * `root_device` - (Optional) - The root device to boot. The corresponding disk must be attached to a `device` slot.  Example: `"/dev/sda"`

    * `comments` - (Optional) - Arbitrary user comments about this `config`.

    * `memory_limit` - (Optional) - Defaults to the total RAM of the Linode

  * [`interface`](#interface) - (Optional, Block List) A list of network interfaces to be assigned to the Linode.

### Interface

Interface defines a network interfaces that is exposed to a Linode. See the official [Linode API documentation](https://techdocs.akamai.com/linode-api/reference/post-linode-instance) for more details.

A Linode must have a public interface in the first/eth0 position to be reachable via the public internet
upon boot without additional system configuration. If no public interface is configured, the Linode
is not directly reachable via the public internet. In this case, access can only be established via
LISH or other Linodes connected to the same VLAN.

Only one public interface per Linode can be defined.

The Linode’s default public IPv4 address is assigned to the public interface.

Each interface exports the following attributes:

* `purpose` - (Required) The type of interface. (`public`, `vlan`, `vpc`)

* `ipam_address` - (Optional) This Network Interface’s private IP address in Classless Inter-Domain Routing (CIDR) notation. (e.g. `10.0.0.1/24`) This field is only allowed for interfaces with the `vlan` purpose.

* `label` - (Optional) The name of the VLAN to join. This field is only allowed and required for interfaces with the `vlan` purpose.

* `subnet_id` - (Optional) The name of the VPC Subnet to join. This field is only allowed and required for interfaces with the `vpc` purpose.

* `primary` - (Optional) Whether the interface is the primary interface that should have the default route for this Linode. This field is only allowed for interfaces with the `public` or `vpc` purpose.

* [`ipv4`](#ipv4) - (Optional, Block) The IPv4 configuration of the VPC interface. Referenced with an index (e.g. `ipv4[0].vpc`). This field is currently only allowed for interfaces with the `vpc` purpose.

* [`ipv6`](#ipv6) - (Optional, Block) The IPv6 configuration of the VPC interface. Referenced with an index (e.g. `ipv6[0].is_public`). This field is currently only allowed for interfaces with the `vpc` purpose. NOTE: IPv6 VPCs may not yet be available to all users.

The following computed attribute is available in a VPC interface:

* `vpc_id` - The ID of VPC which this interface is attached to.

* `ip_ranges` - IPv4 CIDR VPC Subnet ranges that are routed to this Interface. IPv6 ranges are also available to select participants in the Beta program.

#### ipv4

The following arguments are available in an `ipv4` configuration block of an `interface` block:

* `vpc` - (Optional) The IP from the VPC subnet to use for this interface. A random address will be assigned if this is not specified in a VPC interface.

* `nat_1_1` - (Optional) The public IP that will be used for the one-to-one NAT purpose. If this is `any`, the public IPv4 address assigned to this Linode is used on this interface and will be 1:1 NATted with the VPC IPv4 address.

#### ipv6

**NOTICE:** NOTE: IPv6 VPCs may not yet be available to all users.

The following arguments are available in an `ipv6` configuration block of an `interface` block:

* `is_public` - (Optional) If true, connections from the interface to IPv6 addresses outside the VPC, and connections from IPv6 addresses outside the VPC to the interface will be permitted. (Default: `false`)

* [`slaac`](#ipv6slaac) - (Optional, Block List) An array of SLAAC prefixes to use for this interface.

* [`range`](#ipv6range) - (Optional, Block List) An array of IPv6 ranges to use for this interface.

#### ipv6.slaac

The following arguments are available in a `slaac` configuration block of an [`ipv6`](#ipv6) block:

* `range` - (Optional) A prefix to add to this interface, or `auto` for a new IPv6 prefix to be automatically allocated.

* `allocated_range` - (Read-Only) The value of range computed by the API. This is necessary when needing to access the range implicitly allocated using `auto`.

* `address` - (Read-Only) The SLAAC address chosen for this interface.

#### ipv6.range

The following arguments are available in a `range` configuration block of an [`ipv6`](#ipv6) block:

* `range` - (Optional) A prefix to add to this interface, or `auto` for a new IPv6 prefix to be automatically allocated.

* `allocated_range` - (Read-Only) The value of range computed by the API. This is necessary when needing to access the range implicitly allocated using `auto`.

### linode_interfaces

`linode_interfaces` is a list of new-generation Linode Interfaces to attach to the instance at creation time. Each entry may specify at most one of `public`, `vlan`, `vpc`, or `rdma_vpc`. This block is mutually exclusive with the legacy `interface` block, and requires `interface_generation = "linode"`. All values are `ForceNew`; in-place modifications of these interfaces should be made via the standalone `linode_interface` resource (which does not support creating RDMA VPC interfaces).

Each interface entry supports:

* `firewall_id` - (Optional) The ID of an enabled firewall to attach to this interface. Not allowed for VLAN interfaces.

* `default_route` - (Optional) Default route configuration for the interface.

  * `ipv4` - (Optional) Whether this interface is used for the IPv4 default route.

  * `ipv6` - (Optional) Whether this interface is used for the IPv6 default route.

* `public` - (Optional) Configuration for a Linode public interface.

  * `ipv4.addresses[].address` - (Optional) The IPv4 address (or `auto` for automatic assignment).

  * `ipv4.addresses[].primary` - (Optional) Whether this is the primary IPv4 address.

  * `ipv6.ranges[].range` - (Required when set) The IPv6 range in CIDR notation.

* `vlan` - (Optional) Configuration for a Linode VLAN interface.

  * `vlan_label` - (Required) The label of the VLAN to join.

  * `ipam_address` - (Optional) The VLAN IPAM address in CIDR notation.

* `vpc` - (Optional) Configuration for a Linode VPC interface.

  * `subnet_id` - (Required) The ID of the VPC subnet.

  * `ipv4.addresses[]` - (Optional) The list of IPv4 addresses to assign in the VPC subnet. Each address supports `address`, `primary`, and `nat_1_1_address`.

  * `ipv4.ranges[]` - (Optional) IPv4 CIDR ranges routed to the interface.

  * `ipv6` - (Optional) The IPv6 configuration for the VPC interface. If the subnet has IPv6 and you don't specify `slaac` or `ranges`, a SLAAC range is added automatically. **NOTE:** IPv6 VPCs may not currently be available to all users.

    * `is_public` - (Optional) Whether the IPv6 configuration on the interface is public. (Default `false`)

    * `slaac[].range` - (Optional) The IPv6 SLAAC prefix in CIDR notation, or `auto`. (Default `auto`)

    * `ranges[].range` - (Optional) The IPv6 range in CIDR notation, a prefix length (e.g. `/64`), or `auto`. (Default `auto`)

* `rdma_vpc` - (Optional) Configuration for a GPUDirect RDMA VPC interface. **NOTE:** RDMA VPC interfaces can only be created as part of an instance creation request. They cannot be added, removed, or recreated later via the standalone `linode_interface` resource. RDMA VPC interfaces may not currently be available to all users.

  * `subnet_id` - (Required) The ID of the RDMA VPC subnet to attach this interface to.

  * `ipv4.addresses[].address` - (Optional) The IPv4 address for the RDMA VPC interface, or `auto` (the default) to allocate one automatically from the subnet.

  * `ipv4.addresses[].primary` - (Optional) Whether this is the primary IPv4 address for the interface. Defaults to `true`. Exactly one address must be primary.

### Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when launching the instance (until it reaches the initial `running` state)
* `update` - (Defaults to 1 hour) Used when stopping and starting the instance when necessary during update - e.g. when changing instance type
* `delete` - (Defaults to 10 mins) Used when terminating the instance

## Attributes Reference

This Linode Instance resource exports the following attributes:

* `status` - The status of the instance, indicating the current readiness state. (`running`, `offline`, ...)

* `id` - The ID of the Linode.

* `ip_address` - A string containing the Linode's public IP address.

* `private_ip_address` - This Linode's Private IPv4 Address, if enabled.  The regional private IP address range, 192.168.128.0/17, is shared by all Linode Instances in a region.

* `ipv6` - This Linode's IPv6 SLAAC addresses. This address is specific to a Linode, and may not be shared.  The prefix (`/128`) is included in this attribute.

* `ipv4` - This Linode's IPv4 Addresses. Each Linode is assigned a single public IPv4 address upon creation, and may get a single private IPv4 address if needed. You may need to open a support ticket to get additional IPv4 addresses.

* `has_user_data` - Whether this Instance was created with user-data.

* `lke_cluster_id` - If applicable, the ID of the LKE cluster this instance is a part of.

* `locks` - A list of locks applied to this Linode.

* `specs` - (Read-Only Object List) Information about the resources available to this Linode. Referenced with an index (e.g. `specs[0].disk`).

* `specs[0].disk` -  The amount of storage space, in GB. this Linode has access to. A typical Linode will divide this space between a primary disk with an image deployed to it, and a swap disk, usually 512 MB. This is the default configuration created when deploying a Linode with an image through POST /linode/instances.

* `specs[0].memory` - The amount of RAM, in MB, this Linode has access to. Typically a Linode will choose to boot with all of its available RAM, but this can be configured in a Config profile.

* `specs[0].vcpus` - The number of vcpus this Linode has access to. Typically a Linode will choose to boot with all of its available vcpus, but this can be configured in a Config Profile.

* `specs[0].accelerated_devices` - The number of VPUs this Linode has access to.

* `specs[0].gpus` - The number of GPUs this Linode has access to.

* `specs[0].transfer` - The amount of network transfer this Linode is allotted each month.

* `backups` - (Read-Only Object List) Information about this Linode's backups status. Referenced with an index (e.g. `backups[0].enabled`).

  * `enabled` - If this Linode has the Backup service enabled.

  * `schedule` - (Read-Only Object List) The backup schedule. Referenced with an index (e.g. `backups[0].schedule[0].day`).

    * `day` -  The day of the week that your Linode's weekly Backup is taken. If not set manually, a day will be chosen for you. Backups are taken every day, but backups taken on this day are preferred when selecting backups to retain for a longer period.  If not set manually, then when backups are initially enabled, this may come back as "Scheduling" until the day is automatically selected.

    * `window` - The window ('W0'-'W22') in which your backups will be taken, in UTC. A backups window is a two-hour span of time in which the backup may occur. For example, 'W10' indicates that your backups should be taken between 10:00 and 12:00. If you do not choose a backup window, one will be selected for you automatically.  If not set manually, when backups are initially enabled this may come back as Scheduling until the window is automatically selected.

* `placement_group` - (Block) Information about the Placement Group this Linode is assigned to. Referenced with an index (e.g. `placement_group[0].id`).

  * `id` - The ID of the Placement Group.

  * `label` - The label of the Placement Group.

  * `placement_group_type` - The placement group type enforced by the Placement Group.

  * `placement_group_policy` - Whether the Placement Group enforces strict compliance.

## Import

Linodes Instances can be imported using the Linode `id`, e.g.

```sh
terraform import linode_instance.mylinode 1234567
```

When importing an instance, all `disk` and `config` values must be represented.

Imported disks must include their `label` value.  **Any disk that is not precisely represented may be removed resulting in data loss.**

Imported configs should include all `devices`, and must include `label`, `kernel`, and the `root_device`.  The instance must include a `boot_config_label` referring to the correct configuration profile.

The Linode Guide, [Import Existing Infrastructure to Terraform](https://www.linode.com/docs/applications/configuration-management/import-existing-infrastructure-to-terraform/), offers resource importing examples for Instances and other Linode resource types.
