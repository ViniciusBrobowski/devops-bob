# 0008: Application raiz (app-of-apps), KEDA e autoscaling do canal

Status: proposto.

## Contexto
O ADR 0006 deixou o app-of-apps de fora ("com 3 aplicações é abstração a mais") e as
`Application`s eram aplicadas à mão com `kubectl apply`. O custo apareceu quando o commit do
chart do canal subiu por PR (duna-gitops#12): o Git ficou certo, o Argo CD disse `Synced`, e o
cluster continuou com o chart antigo, porque o objeto `Application` não era gerenciado por
ninguém. Com 5 aplicações (redis, rabbitmq, canal, keda e a raiz) e mais por vir (hub), isso
deixou de ser abstração a mais.

Em paralelo, os testes do canal com defeito (lento, duplica, retry) pediram teste de carga: um
canal lento com tráfego em rajada acumula fila, e um pod de produção leva tempo para subir
(cenário da virada de uma Black Friday).

Restrições: um notebook de 4 CPUs e ~5,8 GiB (Docker Desktop) como homologação, OCI Always Free
(2 OCPUs, 12 GB, ADR 0005) depois; nada de segredo no Git; mudança em produção por PR.

## Decisão
1. **Application raiz `apps-homolog`** (`bootstrap/root-homolog.yaml`) lê `apps/homolog/` e
   cria as demais. Mudar o commit do chart ou adicionar um app passa a ser só um PR.
   Aplicada uma vez à mão, junto dos projetos (ovo e galinha: alguém precisa criar a raiz).
2. **`prune: false` na raiz.** Apagar o arquivo de uma Application não a apaga do cluster,
   porque removê-la leva junto o que ela criou (Redis e RabbitMQ não têm persistência). Remover
   um app é ação deliberada (`kubectl -n argocd delete application <nome>`).
3. **Um projeto do Argo CD por superfície:** `duna` (sem recurso de escopo de cluster),
   `plataforma` (só a raiz: só cria objetos `Application`, só lê o `duna-gitops`) e `keda`.
4. **Projeto `default` trancado** (sem origens nem destinos). O app-of-apps abre uma escalada:
   quem puder mergear em `apps/` poderia criar uma Application no projeto `default`, que por
   padrão aceita qualquer repositório e destino, e escapar das regras do `duna`.
5. **KEDA como Application** (`apps/homolog/keda.yaml`, chart 2.21.2, fixado), com projeto
   próprio de lista fechada: CRDs, ClusterRole, ClusterRoleBinding, APIService,
   ValidatingWebhookConfiguration e Namespace, conferidos com `helm template`; destinos `keda`
   e `kube-system` (o chart cria ali um RoleBinding de autenticação). Em vez de afrouxar o
   projeto `duna`. `ServerSideApply=true` por causa dos CRDs grandes.
6. **Autoscaling do canal pelo tamanho da fila, não por CPU**, no chart do canal e desligado
   por padrão (`autoscaling.enabled`):
   - gatilho `rabbitmq` (API de gerenciamento HTTP, modo `QueueLength`; conta prontas mais
     não confirmadas), com `queueLength` por réplica;
   - **o Deployment omite `replicas` quando o autoscaling está ligado.** Fixar o valor faria o
     `selfHeal` do Argo CD desfazer o que o autoscaler faz;
   - **host do RabbitMQ com nome completo** (`<svc>.<namespace>.svc.cluster.local`): o KEDA
     roda em outro namespace e o nome curto não resolve lá. Usuário e senha vêm do Secret que
     já existe, por `TriggerAuthentication` (a doc do KEDA diz que a senha não pode ter
     caracteres especiais);
   - **pré-aquecimento por horário** com o gatilho `cron` do KEDA (janela com
     `desiredReplicas`), declarado no Git. O HPA usa o **maior** entre os gatilhos, então a
     janela vira um piso de réplicas antes da rajada;
   - `behavior` do HPA opcional, repassado como está.
7. **Redis não escala.** É instância única e com estado: réplicas não dividem os dados sem
   cluster. Medir o Redis durante o teste, não escalá-lo.

## Evidência (homologação, testes de 23 e 24/12/2026)
- A raiz criou a Application `keda` e aplicou a troca do commit do chart sem `kubectl apply`.
- Fila de 40 avisos com canal lento (5s por aviso): 1 para 4 pods; fila e DLQ sem perda.
- Rajadas com teto de 70: 21 para 70 pods em cerca de 35 s, em degraus de 15 s (padrão do HPA);
  todos os pods ficaram `1/1` e nenhum ficou `Pending` (reinícios não foram conferidos). Com o teto antigo de 5, a fila não esvaziava
  (`ScalingLimited: TooManyReplicas`): o gargalo era o dimensionamento (cerca de 14 avisos/s de
  saída contra ~17 de entrada, estimados pelos saltos da fila), não a ferramenta.
- Piso do cron: com a janela aberta o canal desceu de 5 para 3, **não para 1**.
- Redis a ~0,23 ms de média sob 70 pods; um pico de 11,8 ms sem comando lento no `SLOWLOG`.
- **Limite do que isso prova:** a subida foi rápida porque a imagem (5 MB) já estava no nó e o
  processo Go sobe em milissegundos. Não representa a OCI (nó novo, imagem fria, Arm).

## Alternativas
- **Manter `kubectl apply` manual das Applications:** é a origem do incidente do #12.
- **ApplicationSet:** faz sentido com muitos ambientes ou clusters; com uma pasta por
  ambiente, o app-of-apps é mais simples de entender e de depurar.
- **CronJob que altera `minReplicas`:** muda o cluster fora do Git, e o `selfHeal` brigaria.
- **HPA por CPU:** o canal é limitado por tempo de espera e I/O, não por CPU; ficaria em 1 pod
  com a fila crescendo.
- **Afrouxar o projeto `duna` para o KEDA:** abriria recursos de cluster para todo o projeto.
- **`prune: true` na raiz:** apagar um arquivo derrubaria o app e o que ele criou.

## Consequências
- **A raiz é ponto sensível.** Quem mergear em `apps/` cria Applications. Os projetos
  limitam o estrago, e a revisão do PR em `apps/` deve ter dono (CODEOWNERS) ao entrar a
  produção, na fase de segurança do cluster.
- **Projetos e a raiz continuam à mão:** mudar `bootstrap/` exige `kubectl apply`.
- **Ordem de chegada.** O commit do chart (na Application, atualizado pela raiz) e os values
  (lidos da `main` pela Application do canal) andam em velocidades diferentes. Ao subir os dois
  no mesmo PR, o app ficou `Degraded` por alguns minutos (values novos com o chart velho).
  Preferir mudanças compatíveis nos dois sentidos ou PRs separados.
- **O KEDA custa** três pods no nó (operador, servidor de métricas, webhooks). Os requests e
  limits de homologação são estimativas.
- **Teto de réplicas é decisão de capacidade.** `maxReplicas` precisa caber no nó; na OCI
  Always Free isso é o limite real (ADR 0005). O teto de 70 do teste foi temporário.
- **O cron do KEDA é diário** (expressão de 5 campos); a janela se repete até alguém removê-la.
  Cobre só o previsível; um pico inesperado depende do gatilho da fila.

## Referências a conferir
Documentação oficial do KEDA (escaladores `rabbitmq` e `cron`, `advanced.horizontalPodAutoscalerConfig`).
Não confirmado: o que o cron faz fora da janela em geral (observado: volta ao mínimo da fila);
se `ServerSideApply` é indispensável para os CRDs do KEDA (usado, não testado sem ele). Do
Argo CD: projetos (`AppProject`) e o padrão app-of-apps.
