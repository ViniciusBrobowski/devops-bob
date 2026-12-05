variable "region" {
  description = "Região da OCI."
  type        = string
}

variable "tenancy_ocid" {
  description = "OCID da tenancy (compartment raiz). Pai do compartment do projeto."
  type        = string
}

variable "user_ocid" {
  description = "OCID do usuário que entra no grupo do Terraform."
  type        = string
}

variable "compartment_name" {
  description = "Nome do compartment dedicado ao projeto."
  type        = string
  default     = "DunaCloud"
}

variable "bucket_name" {
  description = "Nome do bucket do state do Terraform."
  type        = string
  default     = "tfstate"
}

variable "group_name" {
  description = "Nome do grupo IAM com acesso ao bucket do state."
  type        = string
  default     = "duna-tf-state"
}
