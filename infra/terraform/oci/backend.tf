# Backend remoto no OCI Object Storage (ADR 0002): state e lock no bucket criado
# em ../bootstrap. Configuração parcial: bucket e namespace vêm de backend.hcl
# (ignorado pelo git) com `terraform init -backend-config=backend.hcl`.
terraform {
  backend "oci" {
    key                 = "oci/terraform.tfstate"
    region              = "sa-vinhedo-1"
    auth                = "APIKey"
    config_file_profile = "DEFAULT"
  }
}
