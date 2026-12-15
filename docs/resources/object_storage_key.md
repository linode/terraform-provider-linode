---
page_title: "Linode: linode_object_storage_key"
description: |-
  Manages a Linode Object Storage Key.
---

# linode\_object\_storage\_key

Provides a Linode Object Storage Key resource. This can be used to create, modify, and delete Linodes Object Storage Keys.
For more information, see the [Linode APIv4 docs](https://techdocs.akamai.com/linode-api/reference/post-object-storage-keys).

## Example Usage

The following example shows how one might use this resource to create an Object Storage Key.

```hcl
resource "linode_object_storage_key" "foo" {
    label = "image-access"
}

```

The following example shows a key with limited access.

```hcl
resource "linode_object_storage_key" "foobar" {
  label   = "my-key"

  bucket_access {
    bucket_name = "my-bucket-name"
    region      = "us-mia"
    permissions = "read_write"
  }
}
```

The following example shows how to grant a key the explicit access to multiple buckets.

```hcl
resource "linode_object_storage_key" "foo" {
  label = "image-access"

  bucket_access {
    bucket_name = "foobar1"
    region      = "us-mia"
    permissions = "read_write"
  }

  bucket_access {
    bucket_name = "foobar2"
    region      = "gb-lon"
    permissions = "read_write"
  }
}
```

## Argument Reference

The following arguments are supported:

**NOTE:** Nested fields are tagged as either **Block** (declared as `field { ... }`) or **Nested Attribute** (declared as `field = { ... }`). See the [Blocks vs. Nested Attributes](../guides/blocks_vs_nested_attributes.md) guide for details.

* `label` - (Required) The label given to this key. For display purposes only.

* `regions` - A set of regions where the key will grant access to create buckets.

* `key_class` - (Optional) The storage class this key works with, `E` or `IA` (Infrequent Access). When omitted, the API infers the class from the key's regions and buckets. Without Infrequent Access API access, the API ignores `key_class`. One key holds one class, so every region on the key must support that class: for a configuration mixing IA regions with other regions on one key and omitting `key_class`, the API answers with an unexpected error (HTTP 500), which the provider retries, so the apply stalls instead of failing with a clear message. Use a separate key for each class. *Changing `key_class` forces the creation of a new Object Storage Key.*

- - -

* `bucket_access` - (Optional, Block Set) Defines this key as a Limited Access Key. Limited Access Keys restrict this Object Storage key’s access to only the bucket(s) declared in this array and define their bucket-level permissions. Not providing this block will not limit this Object Storage Key. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

### bucket_access

The following arguments are supported in the bucket_access block:

* `bucket_name` - The unique label of the bucket to which the key will grant limited access.

* `region` - The region where the bucket resides.

* `permissions` - This Limited Access Key’s permissions for the selected bucket. *Changing `permissions` forces the creation of a new Object Storage Key.* (`read_write`, `read_only`)

## Attributes Reference

This resource exports the following attributes:

* `access_key` - This keypair's access key. This is not secret.

* `secret_key` - This keypair's secret key.

* `limited` - Whether or not this key is a limited access key.

* `key_class` - The storage class of this key, `E` or `IA`, as set or as inferred by the API.

* `regions_details` - (Read-Only Object Set) A set of objects containing the detailed info of the regions where this key can access. Set elements can't be referenced by index; use a `for` expression or `tolist(...)` to access them.

  * `id` - The ID of the region.

  * `s3_endpoint` - The S3-compatible hostname you can use to access the Object Storage buckets in this region.

  * `endpoint_type` - The type of `s3_endpoint` available to the user in this region. See [Endpoint types](https://techdocs.akamai.com/cloud-computing/docs/object-storage#endpoint-type) for more information.
