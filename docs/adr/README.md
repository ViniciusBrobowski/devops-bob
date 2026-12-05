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

Decisões pendentes: acesso do pipeline ao Vault, divisão em repositórios
(duna-core, canais simulados, duna-gitops).
