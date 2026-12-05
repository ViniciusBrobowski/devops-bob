# 0002: Backend do state do Terraform no OCI Object Storage

Status: aceito.

## Contexto
O state do Terraform guarda segredos em texto puro e precisa de lock para evitar
dois `apply` simultâneos. A conta AWS está bloqueada, então S3 não é opção. A
infraestrutura principal está na OCI.

## Decisão
- State remoto no **OCI Object Storage**, backend `oci` **[a conferir flags e
  suporte a lock]**.
- **Bucket exclusivo para o state**, separado do bucket de backups do Postgres
  (ADR 0001). Os backups têm lifecycle rule que apaga por idade; o state nunca
  pode ser apagado por regra automática.
- Versionamento ligado no bucket, para rollback do state.
- O bucket do state é criado em `infra/terraform/bootstrap`, com state **local**
  que nunca vai para o git (`.gitignore`).
- O state nunca vai para o git.
- Acesso ao bucket restrito a **membros de um grupo IAM** (a implementar, com o
  compartment dedicado; detalhes em ADR próprio).

## Alternativas
- State no git: sem lock, segredos no histórico. Descartada.
- S3 (AWS): conta bloqueada e a AWS está reservada a Lambda/SQS. Descartada.
- HCP Terraform: já usei, mas o objetivo é aprender o backend na própria OCI.
- Mesmo bucket dos backups: a lifecycle rule poderia apagar o state. Descartada.

## Consequências
- O bootstrap tem um problema de "ovo e galinha": seu state fica local. Se o
  arquivo local se perder, é preciso importar o bucket (`terraform import`).
- Quem acessa o bucket lê os segredos do state: o IAM do bucket é restrito.
- Acesso do pipeline ao state (OIDC/Vault) fica para outro ADR.
