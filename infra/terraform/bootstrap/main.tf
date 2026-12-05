data "oci_objectstorage_namespace" "ns" {
  compartment_id = var.tenancy_ocid
}

# Compartment dedicado ao projeto (ADR 0003), filho da tenancy.
# enable_delete = false (padrão): o provider não tenta apagar o compartment no destroy.
resource "oci_identity_compartment" "duna" {
  compartment_id = var.tenancy_ocid
  name           = var.compartment_name
  description    = "Duna Cloud: recursos do projeto"
}

# Bucket exclusivo para o state (ADR 0002). Separado do bucket de backups do
# Postgres: a lifecycle rule de lá apaga por idade, o state nunca pode ser apagado.
resource "oci_objectstorage_bucket" "tfstate" {
  compartment_id = oci_identity_compartment.duna.id # mover é update in-place; ver o plan
  namespace      = data.oci_objectstorage_namespace.ns.namespace
  name           = var.bucket_name

  access_type = "NoPublicAccess" # state tem segredos em texto puro
  versioning  = "Enabled"        # histórico do state para rollback

  lifecycle {
    prevent_destroy = true
  }
}
