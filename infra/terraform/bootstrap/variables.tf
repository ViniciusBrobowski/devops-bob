variable "region" {
  description = "Região da OCI."
  type        = string
}

variable "compartment_id" {
  description = "OCID do compartment onde o bucket do state será criado."
  type        = string
}

variable "bucket_name" {
  description = "Nome do bucket do state do Terraform."
  type        = string
  default     = "tfstate"
}
