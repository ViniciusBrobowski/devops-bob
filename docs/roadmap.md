# Roadmap

Objetivo duplo: hub de estoque correto sob failover **e** aprender k3s, Helm,
Argo CD e cloud security. O cluster é k3s sobre instâncias da OCI (não OKE).
Versões e flags: **[a conferir]** na documentação oficial antes de usar.

## Fase 0: Fundação (atual)
- Repositório, ADRs, Terraform básico (bootstrap do bucket e state remoto).
- Pipeline mínimo, Actions fixadas por hash, verificador em `scripts/`.
- ADRs pendentes: backend do state (OCI Object Storage), acesso do pipeline
  ao Vault.

## Fase 1: Núcleo e cluster
- Go: API, ledger, reserva, outbox, um canal simulado. Teste de concorrência
  do último item (obrigatório).
- Terraform: VCN, instâncias e k3s de um nó na OCI.
- Segurança: hardening do nó, security lists, IAM/compartments da OCI.

## Fase 2: Helm e GitOps
- `helm install` à mão de charts prontos (Prometheus, Vault).
- Chart próprio do hub (values, templates, lint).
- Argo CD como única forma de deploy; segredos via Vault.

## Fase 3: Segurança do cluster e supply chain
- RBAC mínimo, NetworkPolicy default-deny, Pod Security.
- SBOM, cosign, verificação de assinatura na admissão, gates no pipeline.

## Fase 4: Borda, HA e game days
- AWS Lambda/SQS na borda (se a conta for reativada).
- k3s com HA, SLOs, game days com hipótese, runbook, RTO/RPO e I1 a I5.

## Fase 5: AppSec
- Relatório de ataque ao próprio produto e à plataforma.

## Opcionais
- Redis/Valkey (idempotência e rate limit) e MongoDB (payloads e auditoria),
  só se sobrar tempo.
