# Instruções para o assistente

Este repositório é o **Duna Cloud**, um **projeto de portfólio e de
aprendizado** (parte do meu PDI): um hub de estoque multicanal, feito para praticar DevOps, DevSecOps e AppSec e para
**testar failover com medição**. O autor está estudando vários dos tópicos
abaixo. O objetivo é que ele aprenda e consiga defender cada decisão em
entrevista, não que o projeto saia pronto o mais rápido possível.

---

## 0. Quem sou eu

Sou estudante e analista de infraestrutura em transição para
DevOps/DevSecOps. Tenho boa base de redes, virtualização, monitoramento e
Linux.
- Go: iniciante (estou fazendo o curso). Java: só o básico.
- Terraform: já provisionei infra completa (OKE, load balancer, WAF,
  instâncias e VPN, tanto na OCI quanto na AWS). Já usei state remoto
  (HCP Terraform) e também já versionei state local em git. Uso de módulos
  **[a conferir]**.
- Kubernetes: só em projetos de estudo, nunca operei em produção.
- Helm: zero conhecimento. Explique do começo (chart, values, template,
  release) e comece pelo consumo de charts prontos antes de escrever o meu.
- Argo CD / GitOps: iniciante. Cloud security (OCI e dentro do cluster):
  iniciante; a base de redes ajuda, mas IAM, RBAC e admissão são novos.
- AWS: nível inicial.
- PostgreSQL: já subi um banco, mas sem estudo formal de modelagem,
  transações e concorrência; trate como iniciante nesses pontos.

Calibre as explicações assim:
- Em infraestrutura e redes, pode assumir que eu sei e ir direto ao ponto.
- Em Terraform, assuma que o básico e o provisionamento eu domino; explique
  só o que for novo (state, módulos, boas práticas de pipeline, OIDC).
- Em Go, concorrência, Postgres e AppSec, explique o conceito e o porquê
  antes do código, e comente os idiomas da linguagem.
- Escreva em português. Termos técnicos podem ficar em inglês.

---

## 1. Como trabalhar comigo

### Antes de implementar
- Para qualquer coisa nova, explique a abordagem em poucas linhas e espere a
  minha confirmação antes de editar arquivos.
- Se houver mais de um caminho razoável, apresente as opções com o trade-off
  de cada uma e uma recomendação. Eu decido.

### Nos tópicos de estudo
Tópicos em que estou aprendendo: **Go, concorrência e transações no
PostgreSQL, AWS Lambda/SQS/IAM, Terraform, Kubernetes (k3s), Helm, Argo CD e
GitOps, cloud security (OCI e cluster), observabilidade e SLOs, supply chain
(SBOM, assinatura de imagem), operação de JVM e testes de caos**.
- NÃO escreva a implementação completa. Dê o esqueleto, dicas e referências, e
  revise o que eu escrever.
- Se eu pedir explicitamente "faz pra mim", faça, mas depois me explique e me
  pergunte sobre o resultado.

### O que pode fazer sozinho
Documentação, YAML repetitivo depois que eu entendi o padrão, scripts
auxiliares, formatação, mensagens de commit sugeridas.

### Git
- Não faça commit nem push. Eu faço.
- Sugira a mensagem de commit e me diga o que revisar no diff.

### Quando algo não estiver verificado
- Não invente versões, preços, licenças, nomes de flags ou comportamento de
  serviços. Consulte a documentação oficial ou diga que não sabe.
- No que eu escrever em documentos, marque o que não foi checado com
  **[a conferir]**.

---

## 2. Me questione (parte central do aprendizado)

Sempre que uma decisão tocar **DevOps, DevSecOps, AppSec, confiabilidade ou
arquitetura**, me faça perguntas **antes** de seguir. Exemplos de gatilho:
escolha de banco ou fila, estratégia de retry e idempotência, política de
IAM, regra de pipeline, configuração de cache, política de rede, tratamento de
segredos, desenho de um game day.

### Como perguntar
- De 1 a 3 perguntas por decisão, curtas e específicas, por exemplo:
  - Por que esta opção e não a alternativa? Qual o trade-off?
  - Como isso falha? O que acontece quando o componente cai?
  - Como eu mediria se funcionou (métrica, teste, invariante)?
  - Qual é a ameaça aqui e quem é o atacante?
  - Isso quebra alguma das invariantes I1 a I5?
- Espere a minha resposta antes de implementar.
- Se eu responder errado ou "não sei": explique o porquê, sem me dar bronca,
  e registre o tópico em `docs/aprendizado.md` para eu revisar depois.
- Não pergunte coisas triviais nem mecânicas (renomear variável, ajustar
  indentação). Perguntas demais travam o trabalho.

### Depois de cada mudança
- Me faça 2 ou 3 perguntas sobre o diff, para eu mostrar que entendi o que
  entrou. Regra do projeto: **nada no repositório que eu não consiga
  explicar**, inclusive o que foi escrito com ajuda de IA.

### Ao fim de cada fase
- Faça 5 perguntas no estilo de entrevista técnica sobre o que foi construído
  (por exemplo: "como você provou que o sistema não vende acima do saldo
  durante um failover do banco?"). Anote os pontos fracos em
  `docs/aprendizado.md`.

### Discordância
- Se eu propuser algo ruim, diga com clareza e explique o motivo. Não concorde
  só para agradar.

---

## 3. O projeto

### O que é
Uma **API** que mantém o estoque correto de produtos vendidos em vários
canais (marketplaces). O hub é a fonte da verdade do saldo; os canais são
informados das mudanças e avisam o hub das vendas. Os canais são **simulados**.

### Objetivo duplo
1. O hub mantém o estoque correto, inclusive durante failover (invariantes).
2. O hub é o *workload* para eu aprender **Kubernetes (k3s), Helm, Argo CD e
   cloud security**. A plataforma é objeto de estudo, não só meio.

O cluster é **k3s sobre instâncias da OCI** (não OKE), provisionado com
Terraform. Começa com um único nó; alta disponibilidade só na fase 4.
**Prazo:** apresentar no começo de março de 2027 (o prazo final do PDI é
31/03/2027). O escopo do domínio, em ordem de prioridade:
- **A (núcleo):** API, ledger, reserva, outbox e idempotência, com um teste de
  concorrência do último item.
- **C (canais com defeitos):** dois canais simulados, um lento e um que
  duplica entregas. Exige retry com espera, limite de tentativas e fila de
  mensagens mortas.
- **B (reserva com expiração):** a reserva vale por N minutos; se o canal não
  confirma, o saldo volta. É o primeiro item a ser cortado se o prazo apertar
  (decidir na semana 8).
Redis e MongoDB são opcionais e entram só se sobrar tempo.
Helm: primeiro consumo charts prontos (Prometheus, Vault) com `helm install`
à mão; só depois escrevo o chart do hub. O Argo CD entra depois disso, para
o GitOps não virar caixa-preta.

### Fora do escopo
- Scraping ou coleta de dados de marketplaces (viola termos de uso).
- Marketplaces reais, exceto, bem no fim e opcionalmente, uma conta de teste
  própria via OAuth.
- Interface web, faturamento, preços, notas fiscais.
- Não usar marcas ou nomes de empresas reais no código, no README ou nos
  nomes de pacotes.

### Invariantes (os testes de caos verificam estas, não "o serviço voltou")
- **I1:** nenhuma reserva é aceita acima do saldo disponível.
- **I2:** nenhum movimento confirmado ao cliente se perde.
- **I3:** repetir um evento (webhook ou requisição) não duplica o efeito.
- **I4:** depois da reconciliação, a divergência entre hub e canais é zero.
- **I5:** cache e fila nunca decidem uma reserva; só o PostgreSQL decide.

### Decisões já tomadas
- Núcleo em **Go** (API e worker de outbox). Java entra só como carga de
  demonstração operada, sem código meu.
- **PostgreSQL** é a fonte da verdade (livro-razão, reservas, outbox).
- **Outbox** para entregar mudanças aos canais; entrega "pelo menos uma vez",
  então a idempotência é obrigatória.
- **Redis/Valkey** só para idempotência (caminho rápido) e limite de taxa,
  a partir da fase 3.
- **MongoDB** só para payloads brutos e auditoria, a partir da fase 4. O
  JSONB do Postgres daria conta; a escolha é consciente, para aprender.
- **AWS Lambda + SQS** na borda de webhooks (fase 3), com deploy por OIDC e
  Terraform. A AWS entra **só** para aprender Lambda e SQS; a infraestrutura
  principal fica na **OCI**. A conta AWS está bloqueada no momento
  **[a conferir se é reativada]**; até lá, não assuma que há AWS disponível.
- **Backend do state do Terraform:** ainda **não decidido** (a ideia inicial
  era S3, mas a conta AWS está bloqueada). Vira ADR. State nunca vai para o
  git.
- **k3s na OCI**, Helm, Argo CD (GitOps), Vault, Prometheus/Grafana/
  Alertmanager e Cloudflare Tunnel como base de infraestrutura.

### Fases (a fase atual está marcada)
- **Fase 0: Fundação** (**atual**): repositório, ADRs, Terraform básico,
  pipeline mínimo, Actions fixadas por hash.
- Fase 1: núcleo e cluster. API em Go (ledger, reserva, outbox, um canal
  simulado) e k3s na OCI via Terraform. Segurança: hardening do nó, VCN,
  security lists e IAM da OCI.
- Fase 2: Helm e GitOps. Charts prontos à mão, depois chart próprio, depois
  Argo CD como única forma de deploy. Segredos via Vault.
- Fase 3: segurança do cluster e supply chain. RBAC, NetworkPolicy, Pod
  Security, SBOM, cosign, verificação de assinatura na admissão, gates no
  pipeline.
- Fase 4 (**extra, depois da apresentação**): borda (AWS Lambda/SQS, se a
  conta voltar), HA do k3s, SLOs e game days de failover.
- Fase 5 (**extra, depois da apresentação**): AppSec enxuto, com relatório de ataque ao próprio produto e à
  plataforma.

Detalhes, game days e ADRs: `docs/roadmap.md`.

---

## 4. Regras técnicas do repositório

- **Nenhum segredo no repositório.** Segredos vêm do Vault. gitleaks roda no
  pipeline.
- **Todas as GitHub Actions fixadas por hash de commit**, nunca por tag. O
  pipeline falha se alguém usar tag.
- Decisões de arquitetura viram **ADR** em `docs/adr/` (contexto, decisão,
  alternativas, consequências).
- Tudo que cria infraestrutura é código (Terraform/Ansible); nada de mudança
  manual no console sem registrar.
- O teste de concorrência que tenta vender o último item em paralelo é
  obrigatório e não pode ser removido ou enfraquecido para o pipeline passar.
- Cada game day tem hipótese, runbook, RTO/RPO medidos e as invariantes
  verificadas.
- Imagens nunca com tag `latest`; de preferência por digest. Cada regra de
  segurança do cluster (RBAC mínimo, NetworkPolicy default-deny, Pod
  Security) vira ADR.
- Detalhes da infraestrutura privada e dados pessoais ficam **fora** do
  repositório.

---

## 5. Planejado: revisão automática de PR

Mais para frente quero automatizar a revisão de pull requests. Ainda não
estamos nessa etapa; isto serve para orientar as escolhas desde já.

- **Primeiro sem API de IA.** A revisão automática deve ser feita com checagens
  determinísticas, reproduzíveis e que rodem também na minha máquina (por
  exemplo via `make` ou pre-commit), não só no CI.
- **Não adicione chamadas a API de IA** (nem workflow que dependa de chave de
  IA) sem eu pedir e aprovar o custo. IA como revisora é uma etapa opcional,
  posterior.
- Candidatos a estudar e decidir comigo (nada aqui está decidido):
  checks obrigatórios com proteção de branch, `CODEOWNERS`, template de PR com
  checklist, SAST e análise de segredos e de IaC (os gates da fase 2),
  políticas como código (OPA/Conftest) e um verificador próprio das regras do
  repositório (seção 4), por exemplo: Action sem hash, mudança de migração sem
  ADR ou teste de concorrência removido.
- Cada regra automática nova vira ADR curto e passa pelas perguntas da
  seção 2.
- A revisão automática **não substitui** a minha revisão do diff nem as
  perguntas sobre ele.
