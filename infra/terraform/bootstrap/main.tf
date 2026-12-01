data "oci_objectstorage_namespace" "ns" {
  compartment_id = var.compartment_id
}

# Bucket exclusivo para o state (ADR 0002). Separado do bucket de backups do
# Postgres: a lifecycle rule de lá apaga por idade, o state nunca pode ser apagado.
resource "oci_objectstorage_bucket" "tfstate" {
  compartment_id = var.compartment_id
  namespace      = data.oci_objectstorage_namespace.ns.namespace
  name           = var.bucket_name

  access_type = "NoPublicAccess" # state tem segredos em texto puro
  versioning  = "Enabled"        # histórico do state para rollback

  lifecycle {
    prevent_destroy = true
  }
}
