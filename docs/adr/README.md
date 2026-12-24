# ADRs (Architecture Decision Records)

Cada decisão de arquitetura ou de regra automática vira um arquivo
`NNNN-titulo-curto.md` nesta pasta, com:

- **Contexto:** o problema e as restrições.
- **Decisão:** o que foi escolhido.
- **Alternativas:** o que foi considerado e por que ficou de fora.
- **Consequências:** o que ganhamos e o que passamos a pagar.

Índice:
- 0001: backup do Postgres no lab (pg_dump diário no OCI Object Storage)
- 0002: backend do state do Terraform no OCI Object Storage
- 0003: compartment dedicado e acesso por grupo IAM
- 0004: mensageria: RabbitMQ na entrega e Kafka como log de eventos
- 0005: controle de custo e limites de recurso
- 0006: GitOps com Argo CD e repositório duna-gitops
- 0007: ambientes (homolog e prod), promoção de imagem e Argo CD Image Updater
- 0008: Application raiz (app-of-apps), KEDA e autoscaling do canal

Decisões pendentes: acesso do pipeline ao Vault; divisão do hub (duna-core) e dos
canais simulados em repositórios (o duna-gitops foi decidido no 0006).
