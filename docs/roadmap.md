# Roadmap: Duna Cloud

Objetivo duplo: hub de estoque correto **e** aprender k3s, Helm, Argo CD e cloud
security. O cluster é k3s sobre instâncias da OCI (não OKE).
Apresentação: começo de março de 2027 (PDI com prazo final em 31/03/2027).
Versões e flags: **[a conferir]** na documentação oficial antes de usar.

## Cronograma (cerca de 12 semanas a partir de 05/12/2026)

| Semana | Entrega |
|---|---|
| 1 | **Fase 0 fechada:** CI verde no GitHub, ADRs 0001 e 0002 aceitos. |
| 2 a 4 | **A (núcleo):** API Go, ledger, reserva, outbox, idempotência, teste de concorrência do último item. Dockerfile. Em paralelo: k3s de um nó na OCI via Terraform. |
| 5 a 6 | **Helm e GitOps:** `helm install` à mão de charts prontos, chart próprio do hub, Argo CD como única forma de deploy. Segredos via Vault. |
| 7 a 8 | **C (canais com defeitos):** canal lento e canal que duplica; retry com espera, limite de tentativas, fila de mensagens mortas. **Ponto de corte:** na semana 8, decidir se a B entra. |
| 9 | **B (reserva com expiração)**, se couber. |
| 10 a 11 | **Segurança do cluster e supply chain:** RBAC mínimo, NetworkPolicy default-deny, Pod Security, SBOM, cosign, verificação na admissão. |
| 12 | Ensaio da demo, relatório e apresentação. |

## Fora do prazo (extras depois da apresentação)
- Fase 4: AWS Lambda/SQS (se a conta voltar), HA do k3s, SLOs e game days de
  failover com RTO/RPO medidos.
- Fase 5: AppSec, relatório de ataque ao próprio produto e à plataforma.
- Redis/Valkey e MongoDB.

## Fase 0: Fundação (atual)
- Repositório, ADRs, Terraform básico (bootstrap do bucket e state remoto).
- Pipeline mínimo (CI), Actions fixadas por hash, verificador em `scripts/`.
- ADRs pendentes: acesso do pipeline ao Vault, compartment dedicado na OCI.
