# Acesso ao bucket do state restrito a um grupo IAM (ADR 0003).
# A tenancy usa Identity Domains, então o grupo vive no domínio Default.

data "oci_identity_domains" "default" {
  compartment_id = var.tenancy_ocid
  display_name   = "Default"
}

locals {
  domain_url = data.oci_identity_domains.default.domains[0].url
}

# SCIM id do usuário (o campo "value" do membro é o id SCIM, não o OCID).
# [a conferir] o filtro por ocid; se o plan falhar aqui, ajustar o filtro.
data "oci_identity_domains_users" "me" {
  idcs_endpoint = local.domain_url
  user_filter   = "ocid eq \"${var.user_ocid}\""
}

resource "oci_identity_domains_group" "tf_state" {
  idcs_endpoint = local.domain_url
  display_name  = var.group_name
  schemas       = ["urn:ietf:params:scim:schemas:core:2.0:Group"]

  members {
    type  = "User"
    value = data.oci_identity_domains_users.me.users[0].id
    ocid  = var.user_ocid
  }

  # O serviço acrescenta o schema OCITags por conta própria, e o provider não
  # devolve o membro já existente: sem isso, todo plan mostraria uma diferença
  # falsa. A associação inicial do usuário é feita na criação do grupo.
  lifecycle {
    ignore_changes = [schemas, members]
  }
}

# Política na tenancy, limitada ao compartment e ao bucket do state.
# Menor privilégio: só objetos, só deste bucket.
# [a conferir] se "manage objects" é o mínimo; o backend pede OBJECT_INSPECT,
# OBJECT_CREATE, OBJECT_DELETE e OBJECT_READ.
resource "oci_identity_policy" "tf_state" {
  compartment_id = var.tenancy_ocid
  name           = "duna-tf-state-bucket"
  description    = "Grupo do Terraform acessa só os objetos do bucket do state"

  statements = [
    "Allow group '${oci_identity_domains_group.tf_state.display_name}' to manage objects in compartment ${oci_identity_compartment.duna.name} where target.bucket.name = '${var.bucket_name}'",
  ]
}
