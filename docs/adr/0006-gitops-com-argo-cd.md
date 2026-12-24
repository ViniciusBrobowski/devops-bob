# 0006: GitOps com Argo CD e repositório `duna-gitops`

Status: proposto.

## Contexto
Hoje o que roda no cluster entra por `helm install` e `helm upgrade` à mão. Na prática
com o Redis e o RabbitMQ isso mostrou o problema: o `--set` solto não persiste entre
upgrades, os values ficaram fora do projeto e, ao recriar o cluster, foi preciso refazer
tudo de memória. O roadmap (semanas 5 e 6) prevê o Argo CD como **única forma de deploy**,
depois de entender o Helm à mão (já feito: install, upgrade, rollback e um chart próprio
do canal).

Restrições:
- Primeiro o Kubernetes do Docker Desktop (um nó); depois o k3s da OCI (Arm). O que
  muda entre os dois deve ser só values e destino, não o desenho.
- O Secret do RabbitMQ não pode estar no Git. O Vault entra nesta mesma fase do
  roadmap, mas ainda não existe.
- O ADR 0004 já decidiu que Redis e RabbitMQ vêm de charts prontos, via Argo CD.
- Plano gratuito do GitHub: rulesets (PR e checks obrigatórios) só valem em repositório
  público. Mesma razão do `duna-security` ser público no lab.

## Decisão
1. **Repositório separado `duna-gitops`**, público no lab, só com o estado desejado
   (as `Application`s e os values por ambiente). Mudança de ambiente é PR nele, com os
   mesmos checks do restante (Actions fixadas por hash, gitleaks).
2. **Argo CD instalado à mão com o chart oficial** (`argo/argo-cd`, versão fixada;
   **[a conferir]** a versão no dia da instalação). Namespace `argocd`. Sem expor a
   interface: acesso por `kubectl port-forward`.
3. **Estrutura do `duna-gitops`:**
   ```
   apps/<ambiente>/<app>.yaml      # as Applications do Argo CD
   values/<ambiente>/<app>.yaml    # o que muda por ambiente (local, oci)
   ```
   Ambientes: `local` (Docker Desktop) agora, `oci` na migração. Três aplicações: `redis`,
   `rabbitmq`, `canal`.
4. **Fontes das aplicações:** Redis e RabbitMQ usam os charts `groundhog2k` já escolhidos,
   com versão e imagens fixadas por digest. O canal usa o chart que mora no repositório
   `duna-channel` (`deploy/helm/duna-channel`), referenciado por commit, e os values vêm
   do `duna-gitops` (Application com mais de uma fonte; **[a conferir]** suporte e sintaxe na
   versão do Argo CD usada).
5. **Os values de ambiente passam a viver no `duna-gitops`.** O chart do canal guarda só
   os padrões. O `values-local.yaml` do `duna-channel` fica redundante e sai quando o
   fluxo estiver provado.
6. **Segredos fora do Git.** O Secret `rabbitmq-auth` continua criado à mão no cluster e o
   Argo CD **não o gerencia**. Quando o Vault entrar, um novo ADR decide como (External
   Secrets, Vault Agent ou similar).
7. **Sincronização manual no começo.** As aplicações nascem sem `automated`: o Argo CD
   mostra o que mudaria (diff) e eu mando aplicar. Só depois de entender `OutOfSync`,
   `prune` e `selfHeal` ligamos a sincronização automática.
8. **Projeto do Argo CD (`AppProject duna`)** que limita de quais repositórios as
   aplicações leem e para quais namespaces podem implantar, em vez do projeto `default`
   (aberto).
9. **Imagem do canal:** por enquanto `duna-channel:dev` construída localmente (funciona no
   Docker Desktop). Para a OCI, tag imutável por commit publicada num registro; fica para o
   ADR da migração.

## Alternativas
- **Seguir com `helm upgrade` à mão:** é o que causou o problema que motivou este ADR.
- **Manifests do GitOps dentro do `duna-channel` ou do `devops-bob`:** mistura o código do
  serviço com o estado do ambiente, e cada serviço ganharia um deploy próprio. O ADR
  pendente de divisão de repositórios apontava o `duna-gitops` separado.
- **Flux em vez de Argo CD:** igualmente válido; o roadmap e o objetivo de aprendizado
  são o Argo CD.
- **App-of-apps ou ApplicationSet desde já:** com 3 aplicações é abstração a mais.
  Adotar quando houver mais canais ou ambientes. (Revisto no ADR 0008: com 5 aplicações o
  custo de não ter a raiz apareceu.)
- **Sincronização automática desde o início:** esconde o diff justo quando se está
  aprendendo a ler o Argo CD.

## Consequências
- Mais um repositório para manter, e o estado do cluster passa a ser reconstruível a
  partir do Git (exceto o Secret manual, que precisa de procedimento documentado).
- Deploy de uma mudança do canal vira: merge do chart no `duna-channel`, subir a
  referência (commit) no `duna-gitops`, merge, sincronizar. Mais passos, com revisão e
  histórico em cada um.
- Existe **risco de deriva** entre o chart e os values de ambiente em repositórios
  diferentes; mitigação: o `helm template` com os values reais pode virar um check no
  `duna-gitops` (fase seguinte).
- O Argo CD é um componente privilegiado no cluster (pode criar recursos em qualquer
  namespace que o projeto permitir): a segurança dele (senha inicial do `admin`, RBAC,
  AppProject restrito, sem exposição pública) entra na fase de segurança do cluster do
  roadmap (semanas 10 e 11).
- Consome recursos do cluster; na OCI (2 OCPUs e 12 GB no Always Free) os requests e limits
  do Argo CD precisam ser medidos antes de ligar (ADR 0005).

## Referências a conferir
Documentação oficial do Argo CD (aplicações com várias fontes, `AppProject`, política de
sincronização) e do chart `argo-helm`. **[a conferir]** versões e flags antes de usar.
