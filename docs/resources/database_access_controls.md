---
page_title: "Linode: linode_database_access_controls"
description: |-
  Manages the access controls for a Linode Database.
---

# linode\_database\_access_controls

Manages the access control for a Linode Database. Only one `linode_database_access_controls` resource should be defined per-database. Do not manage the same database's allow list with both this resource and the database cluster resource; choose one owner to avoid competing updates.
For more information, see the Linode APIv4 docs for [MySQL](https://techdocs.akamai.com/linode-api/reference/put-databases-mysql-instance) and [PostgreSQL](https://techdocs.akamai.com/linode-api/reference/put-databases-postgre-sql-instance).

Manage a database's allow list either through this resource or through the database resource, not both. Both resources update the same list and can overwrite each other's changes.

## Example Usage

Grant a Linode access to a database:

```hcl
resource "linode_database_access_controls" "my-access" {
  database_id = linode_database_mysql_v2.my-db.id
  database_type = "mysql"
  
  allow_list = [linode_instance.my-instance.ip_address]
}

resource "linode_instance" "my-instance" {
  label = "myinstance"
  region = "us-southeast"
  type = "g6-nanode-1"
  image = "linode/arch"
}

resource "linode_database_mysql_v2" "my-db" {
  label = "mydatabase"
  engine_id = "mysql/8"
  region = "us-southeast"
  type = "g6-nanode-1"
}
```

## Argument Reference

The following arguments are supported:

* `database_id` - (Required) The unique ID of the target database.

* `database_type` - (Required) The unique type of the target database. (`mysql`, `postgresql`, or `valkey`)

* `allow_list` - (Required) A list of IP addresses that can access the Managed Database. Each item can be a single IP address or a range in CIDR format.

### Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 20 mins) Used when creating the access controls (until the database update has finished)
* `update` - (Defaults to 20 mins) Used when updating the access controls (until the database update has finished)
* `delete` - (Defaults to 20 mins) Used when deleting the access controls (until the database update has finished)
