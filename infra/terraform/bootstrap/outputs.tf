output "bucket_name" {
  value = oci_objectstorage_bucket.tfstate.name
}

output "namespace" {
  value = data.oci_objectstorage_namespace.ns.namespace
}

output "compartment_id" {
  value = oci_identity_compartment.duna.id
}
