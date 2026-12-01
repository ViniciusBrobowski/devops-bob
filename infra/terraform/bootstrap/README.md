# bootstrap

Cria o bucket do Object Storage (OCI) que guarda o state do Terraform da pasta
`../oci`. Roda uma vez, com state **local** (nunca vai para o git; está no
`.gitignore`). Ligar versionamento no bucket.
