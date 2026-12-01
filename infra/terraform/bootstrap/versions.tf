terraform {
  required_version = ">= 1.15" # instalado: 1.15.8; última no registro: 1.17.2

  required_providers {
    oci = {
      source  = "oracle/oci"
      version = "~> 9.15" # última no registro em 2026-11-25: 9.15.0; o lock file trava o hash
    }
  }
}

# Autenticação via ~/.oci/config ou variáveis de ambiente; nada de credencial aqui.
provider "oci" {
  region = var.region
}
