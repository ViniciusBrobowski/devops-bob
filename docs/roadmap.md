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

## Observabilidade e AIOps (candidatos)
Surgiu dos testes de carga e de autoscaling do canal (KEDA por fila, pré-aquecimento por cron,
rajadas): o gargalo só apareceu porque a mão rodou `kubectl`, `rabbitmqctl` e `redis-cli`, e o
histórico se perdeu. **Entra no prazo só se sobrar tempo depois do hub no cluster; o resto é
extra para depois da apresentação.** Antes de instalar qualquer peça, um ADR curto (consumo de
CPU e memória no nó, e que dados vão para um LLM).

**Pré-requisito de quase tudo abaixo (pequeno, vale fazer primeiro):** Prometheus e Grafana
como Application no Argo CD (projeto próprio e retenção curta), `/metrics` no canal (avisos
processados, falhas, retries, tempo de processamento), métricas do RabbitMQ e do Redis
(exporter), do KEDA e do HPA.

| Candidato | O que faz | Observação |
|---|---|---|
| Detecção em tempo de execução | Falco (regras) para comportamento anômalo de pods; auditoria do Kubernetes | Casa com a semana 10 e 11 (segurança do cluster) |
| Pergunte ao cluster (ChatOps) | Responde "por que o canal ficou lento às 00:30?" a partir do Prometheus e do `kubectl`, **somente leitura** | K8sGPT cobre uma parte; **[a conferir]** |
| Rascunho de post-mortem | Junta a linha do tempo (eventos do HPA, mudanças no Git, métricas) e escreve um post-mortem sem culpa | O teste de carga do canal serviria de primeiro caso |
| Redução de ruído de alertas | Agrupa e correlaciona alertas do Alertmanager antes de acordar alguém | Depende do Alertmanager |
| Dimensionamento de recursos | Sugere requests e limits a partir do uso real | Os valores atuais do canal e do KEDA foram estimativas; importa no limite de 2 OCPUs da OCI |
| Resumo de falha de CI | Lê o log do job que falhou e diz a causa em uma frase | Barato; não depende da observabilidade |
| Verificação pós-deploy | Depois do Image Updater trocar a tag, confere métricas e erros e diz se a versão é saudável; com Argo Rollouts, rollback automático por análise | Argo Rollouts ainda não está no projeto; **[a conferir]** |

**Princípios:** a IA fica fora do caminho do estoque (saldo e ledger continuam determinísticos e
auditáveis); começa em somente leitura, com um humano decidindo; só números agregados e
anonimizados vão a um LLM externo (nunca logs brutos, Secrets nem topologia; conferir a
política do DB1 para dados de infraestrutura).

Outras ideias já levantadas, ainda sem lugar no cronograma: triagem da fila de mortas,
reconciliação hub x canal, pré-aquecimento preditivo e triagem dos achados do Trivy e do Semgrep.

## Fase 0: Fundação (atual)
- Repositório, ADRs, Terraform básico (bootstrap do bucket e state remoto).
- Pipeline mínimo (CI), Actions fixadas por hash, verificador em `scripts/`.
- ADRs pendentes: acesso do pipeline ao Vault, compartment dedicado na OCI.
