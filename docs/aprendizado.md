# Aprendizado: pontos para revisar

Tópicos em que travei ou errei. Revisar antes de entrevistas e ao fim de cada fase.

## Terraform: state remoto, lock e segredos

**Pergunta:** no state remoto, o que protege o acesso e evita dois `apply`
simultâneos? Qual o papel do lock?

**Status:** não soube responder (fase 0).

**Resumo para revisar:**
- O state é o mapa entre o código (`.tf`) e os recursos reais. Sem ele o
  Terraform não sabe o que já existe e tende a recriar ou duplicar.
- **Lock:** antes de `plan`/`apply`, o Terraform pega um lock no backend.
  Se outro `apply` já está rodando, o segundo espera ou falha. Sem lock, dois
  applies simultâneos corrompem o state ou criam recursos duplicados. Em
  state em git não existe lock.
- **Proteção de acesso:** o backend remoto controla quem lê/escreve (token,
  IAM), criptografa em repouso e guarda versões do state para rollback.
- **Segredos:** o state guarda valores em texto puro (senhas geradas, chaves).
  Por isso não vai para o git, nem em repositório privado. Se já foi,
  considerar rotacionar o que estava lá. Self-hosted privado reduz o risco,
  mas não elimina: quem tem acesso ao repo lê o segredo, e ele fica no
  histórico.

**Referência:** documentação oficial do Terraform, seções "State" e "Backends"
**[a conferir os detalhes do backend que eu escolher no projeto]**.

## Serviços que compartilham banco e migração de schema

**Pergunta:** se `api` e `outbox-worker` leem e escrevem nas mesmas tabelas, são
mesmo serviços independentes? O que acontece com a migração de schema se um
deles ficar numa versão antiga?

**Status:** não soube responder (fase 0).

**Resumo para revisar:**
- Dois processos que compartilham tabelas estão **acoplados pelo banco**. O
  schema é o contrato entre eles. Separar os deploys não os torna independentes.
- Num deploy gradual (rolling), as versões **nova e antiga convivem** por um
  tempo, mesmo com um só `go.mod`. Se a migração renomeia ou remove uma coluna
  que a versão antiga ainda usa, ela quebra.
- Se quem quebra é o worker de outbox, as mudanças param de sair para os
  canais: risco para I2 (nada confirmado se perde) e I4 (reconciliação).
- Padrão para isso: **expand/contract** (migração compatível com a versão
  anterior). Expandir (adicionar coluna nullable), migrar os dados e o código,
  e só depois contrair (remover o que não é mais usado), em deploys separados.
- Separar por **unidade de deploy** é seguro. Separar o **domínio de dados** do
  ledger (reserva e saldo) em bancos distintos não é: I1 e I5 exigem a decisão
  numa só transação no PostgreSQL.

**Referência:** buscar "expand and contract migrations" e a documentação de
transações do PostgreSQL **[a conferir as fontes]**.

## Mensageria: confirmação de offset, idempotência e dual write

**Perguntas:** (1) se o consumidor grava no banco e cai antes de confirmar o
offset, o que acontece quando volta? (2) por que o outbox existe em vez de a API
publicar direto no Kafka depois de gravar?

**Status:** (1) resposta parcial, o Kafka não avisa que a gravação foi feita;
(2) não soube responder (fase 0).

**Resumo para revisar:**
- Quem confirma é o **consumidor**, ao fazer commit do offset. O Kafka não sabe
  se a gravação no banco aconteceu.
- Commit **depois** de processar: se cair no meio, a mensagem volta e é
  reprocessada (pelo menos uma vez, risco de duplicar). Commit **antes**: se
  cair, a mensagem se perde (no máximo uma vez).
- Como o reprocessamento acontece, o efeito precisa ser **idempotente**: uma
  chave única do evento, gravada na **mesma transação** do efeito, e
  `INSERT ... ON CONFLICT DO NOTHING`. Isso é a invariante I3.
- **Dual write:** gravar no banco e publicar no broker são dois sistemas sem
  transação em comum. Cair entre os dois deixa o estado inconsistente: gravou e
  não publicou (perde o evento, quebra I2 e I4), ou publicou e a gravação falhou
  (evento fantasma).
- **Outbox:** o evento é gravado numa tabela, na **mesma transação** da mudança
  de negócio. Um worker publica depois, com entrega pelo menos uma vez.

**Referência:** buscar "transactional outbox pattern" e "dual write problem"
**[a conferir as fontes]**.

## Idempotência: chave e efeito na mesma transação

**Pergunta:** e se a chave de idempotência fosse gravada numa transação separada
do efeito?

**Status:** respondi sobre falha de serviço e latência, não sobre atomicidade
(fase 0).

**Resumo para revisar:**
- Efeito na transação A e chave na B, com queda entre as duas: o efeito foi
  aplicado, a chave não foi gravada, a mensagem volta e o efeito se **duplica**
  (quebra I3).
- Ordem inversa (chave primeiro, efeito depois): a chave diz "já processei", mas
  o efeito falhou e **se perde** (quebra I2).
- Solução: efeito e chave na **mesma transação**, com unique constraint na chave.

**Referência:** documentação de transações e de `INSERT ... ON CONFLICT` do
PostgreSQL **[a conferir as fontes]**.

## Outbox: por que a entrega é "pelo menos uma vez"

**Pergunta:** o worker lê a linha pendente, publica e depois marca como enviada.
Se cair entre publicar e marcar, o que acontece quando volta?

**Status:** respondi sobre confirmação falsa ao cliente, não sobre a
republicação (fase 0).

**Resumo para revisar:**
- A confirmação ao cliente acontece **depois do commit** da transação que gravou
  a mudança e a linha do outbox. Por isso ela é verdadeira: o outbox existe para
  evitar a confirmação falsa (I2).
- Queda entre publicar e marcar: a linha continua "pendente", o worker reinicia,
  lê de novo e **publica de novo**. O canal recebe a mesma mensagem duas vezes.
- Por isso o consumidor precisa ser idempotente (I3). O outbox troca "pode perder"
  por "pode duplicar".
- A mesma duplicação acontece se a publicação deu certo mas o ack se perdeu (timeout).

## Helm antes do Argo CD

**Pergunta:** por que o Argo CD entra só depois de fazer `helm install` à mão?

**Status:** respondi que sem isso eu não entenderia o Helm; faltou o papel do Argo CD (fase 2).

**Resumo para revisar:**
- O Argo CD **não** roda `helm install`: ele renderiza o chart (como `helm template`) e aplica o YAML.
- O Helm continua sendo a linguagem do app: values, templates, helpers, dependências.
- Sem entender o chart, não dá para depurar "OutOfSync" nem o que foi renderizado.

**Referência:** documentação oficial do Helm e do Argo CD (Helm) **[a conferir os detalhes]**.

## Falha de um nó único e as invariantes

**Pergunta:** no k3s de um nó, qual invariante fica mais exposta numa queda do nó?

**Status:** chutei I1 e I3; os mais expostos são I2 e I4 (fase 2).

**Resumo para revisar:**
- Nó fora: nada é aceito, então I1 vale por omissão. I3 é protegida pela chave de idempotência na mesma transação.
- I2: se o Postgres está no nó e o disco/volume se perde, movimentos confirmados somem.
- I4: o outbox para e os canais divergem até a reconciliação.
- O que decide: onde o Postgres guarda os dados e se há backup ou réplica fora do nó.

## Por que regra de segurança vira ADR

**Pergunta:** por que NetworkPolicy/RBAC viram ADR em vez de só YAML?

**Status:** não soube responder (fase 2).

**Resumo para revisar:**
- O YAML diz o quê; o ADR diz por quê: ameaça coberta, alternativas descartadas, custo.
- Default-deny quebra coisas; sem o ADR, alguém remove a regra "para funcionar".
- Em entrevista, o que se defende é a decisão, não o arquivo.

## Persistência do Postgres: volume não é backup

**Pergunta:** como proteger I2 se o Postgres roda no único nó do k3s?

**Status:** respondi "volume no disco da instância"; faltou separar do ciclo de vida da instância e o backup (fase 2).

**Resumo para revisar:**
- Disco local/boot costuma morrer com a instância. Usar block volume separado, com `prevent_destroy` no Terraform **[a conferir o comportamento na OCI]**.
- Volume não é backup: corrupção e erro lógico se replicam. Precisa de base backup + arquivamento de WAL no Object Storage (point-in-time recovery).
- Backup sem teste de restauração não conta; vira game day.
- k3s: `local-path` usa o disco do nó; estudar PV, PVC e StorageClass.
- Define o RPO; vira ADR de persistência e backup.

## Retenção por lifecycle rule e falha silenciosa de backup

**Pergunta:** por que a retenção fica numa lifecycle rule e não num `delete` no script? E o que `Forbid` muda?

**Status:** respondi custo acumulado (risco inverso) e que o segundo Job não roda (certo); faltou o risco real (fase 2).

**Resumo para revisar:**
- Lifecycle por idade apaga mesmo se o backup falhar: falha silenciosa por dias leva a zero backups. Precisa de alerta de idade do último backup bem-sucedido.
- `delete` no script: risco de apagar o antigo antes de o novo estar gravado e verificado.
- `Forbid` pula o segundo run, mas um Job travado bloqueia todos os seguintes; usar `activeDeadlineSeconds` e o alerta.

## Perda do state local do bootstrap

**Pergunta:** se o state local do bootstrap se perder, o que acontece com o bucket do state?

**Status:** não soube responder (fase 0).

**Resumo para revisar:**
- O bucket continua existindo; o que se perde é o mapa entre o código e o recurso.
- Próximo `apply` tenta criar o bucket de novo e falha (nome já existe).
- Solução: `terraform import` para religar o bucket ao código **[a conferir a sintaxe do recurso na OCI]**.
- Prevenção: `prevent_destroy` no bucket e cópia do state local fora do git.

## Go e CI: defer, init sem backend, fetch-depth, persist-credentials

**Status:** respondi com confusão em 4 de 6 (fase 0).

**Resumo para revisar:**
- `defer f.Close()`: fecha o arquivo quando a função termina, em qualquer caminho (inclusive `return` de erro). Não "garante o processo".
- `terraform init -backend=false` no CI: sem credencial da OCI, o init falharia ao conectar no bucket; com a flag só baixa providers, o que o `validate` precisa.
- `fetch-depth: 0`: baixa o histórico inteiro; o gitleaks procura **segredos** (não vulnerabilidades) em commits antigos. O checkout padrão pega só o último commit.
- `persist-credentials: false`: o checkout não deixa o GITHUB_TOKEN gravado na config do git, para passos seguintes ou Actions maliciosas não o usarem para push. Não tem relação com hash.
- `checkFile` acha as linhas `uses:`; `checkUses` só julga o valor (função pura, fácil de testar).

## Mover o bucket de compartment e menor privilégio no IAM

**Perguntas:** (1) se o plan mostrar "must be replaced" ao mover o bucket, o que protege o state? (2) por que a política dá só permissões de objeto, e não acesso total ao Object Storage?

**Status:** não soube responder (fase 0).

**Resumo para revisar:**
- `prevent_destroy` faz o plan/apply **falhar com erro** antes de recriar o bucket; nada é apagado. O versionamento é a segunda camada (recuperar versões do objeto).
- Menor privilégio: se a chave do grupo vazar ou for mal usada, ela só mexe nos objetos daquele bucket. Não apaga bucket, não toca em outros buckets nem em outros serviços. Limita o estrago (blast radius).
- Políticas IAM da OCI só concedem acesso (não negam); administradores da tenancy continuam com acesso total.

## Propagação de IAM e o que "funciona" quando você é admin

**Status:** observado na prática (fase 0).

**Resumo para revisar:**
- Mudanças de compartment e de política levam alguns minutos para valer; o erro 404 `BucketNotFound` da OCI significa "não existe **ou** sem autorização" (não revela qual).
- Como sou administrador, nenhum teste meu prova a política do grupo: o acesso passaria de qualquer jeito. Prova de menor privilégio exige um usuário só do grupo.

## Concorrência (I1) x idempotência (I3) e saldo guardado x calculado

**Perguntas:** saldo somado do ledger ou guardado? Idempotência resolve duas reservas simultâneas?

**Status:** saldo somado (custo de latência, mas não resolve a corrida); idempotência para a corrida: não soube (fase 1).

**Resumo para revisar:**
- Somar o ledger não evita a corrida: duas transações leem o mesmo valor. O padrão é ledger imutável + saldo guardado atualizado na mesma transação, com checagem periódica (soma do ledger = saldo).
- Concorrência (compradores diferentes, mesmo item) é resolvida com decisão atômica no banco: `UPDATE ... SET disponivel = disponivel - n WHERE ... AND disponivel >= n` e conferir as linhas afetadas.
- Idempotência (mesmo evento repetido) é outro problema: chave única gravada na mesma transação do efeito.
- Saldo guardado no Postgres não quebra a I5.

**Referência:** documentação do PostgreSQL sobre travas de linha, `UPDATE` e níveis de isolamento **[a conferir as fontes]**.

## RabbitMQ: ack, redelivery e idempotência no consumidor

**Pergunta:** se o canal recebe a mensagem e cai antes do ack, o que acontece?

**Status:** não soube responder (fase 1).

**Resumo para revisar:**
- Sem ack, o broker recoloca a mensagem na fila e entrega de novo (pelo menos uma vez).
- Por isso o consumidor precisa ser idempotente (I3), mesmo com broker: o repetido é inevitável.
- Mesma lógica do outbox: troca "pode perder" por "pode duplicar".

## Constraints no banco: CHECK e UNIQUE como última barreira

**Perguntas:** (1) por que `CHECK (disponivel >= 0)` se o `UPDATE ... WHERE` já protege? (2) por que a chave do evento é `UNIQUE` no banco e não só no código?

**Status:** (1) acertei (dupla validação); (2) não soube (fase 1).

**Resumo para revisar:**
- Defesa em profundidade: a condição do UPDATE cobre o caminho normal; o CHECK cobre bug futuro, correção manual e outras queries.
- "Checar e depois gravar" no código tem corrida (dois requests veem "não existe" ao mesmo tempo). O UNIQUE faz o Postgres rejeitar o segundo de forma atômica.
- Padrão: `INSERT ... ON CONFLICT DO NOTHING` e conferir as linhas afetadas (0 = já processado).

## Limite de custo, ignore_changes e transição de estado atômica

**Perguntas:** (1) o que impede custo após o alerta de 100%? (2) o que o `ignore_changes` deixa de vigiar? (3) como evitar confirmar uma reserva já cancelada?

**Status:** (1) parcial ("limit budget"); (2) não soube; (3) direção certa, faltou a atomicidade (fase 1).

**Resumo para revisar:**
- Orçamento da OCI só alerta. O limite que impede é quota de compartment (ex.: máximo de OCPUs A1) **[a conferir a sintaxe]**.
- `ignore_changes = [members]`: Terraform não vigia mais quem está no grupo; mudança manual no console passa batida. Conferir membros à mão.
- "Ler o status e depois decidir" tem corrida. A transição de estado é um `UPDATE ... WHERE id = X AND status = 'criada'` e conferir as linhas afetadas (0 = transição inválida). Mesmo padrão do saldo.

## Ledger imutável x saldo editável

**Pergunta:** por que o saldo pode ser editado e o ledger não, e o que garante que não divirjam?

**Status:** acertei o porquê do ledger; faltou o resto (fase 1).

**Resumo para revisar:**
- Ledger = história (imutável, fonte da verdade). Saldo = estado atual (derivado, mutável).
- Se o saldo se perder, reconstrói-se somando o ledger; o contrário não vale.
- Garantia: ledger + saldo na mesma transação (atomicidade) e checagem periódica soma(ledger) = saldo (relaciona com a I4).
- Defesa do ledger: trigger agora; permissões do usuário da aplicação (só INSERT/SELECT) como camada principal depois.

## SQL parametrizado e recusa como resultado de negócio

**Perguntas:** (1) por que `$1`, `$2` e não valor na string? (2) se o saldo é insuficiente, o evento recusado fica gravado?

**Status:** (1) não soube; (2) intuição certa, mas o esqueleto desfazia tudo com o Rollback (fase 1).

**Resumo para revisar:**
- Parâmetros (`$1`) enviam comando e valores separados: o valor nunca vira SQL (evita SQL injection). Nunca concatenar string em SQL.
- "Sem saldo" é resultado de negócio, não erro de sistema. Se retornar erro antes do Commit, o `defer Rollback` desfaz inclusive o `evento_processado`, e a repetição do evento recusado seria tratada como nova (quebra a I3).
- Padrão: gravar o resultado "recusada", dar Commit, e só então devolver o erro de negócio ao chamador.

## Reserva atômica: ON CONFLICT, commit na recusa e teste de mutação

**Perguntas:** (1) por que `ON CONFLICT DO NOTHING` e não SELECT antes? (2) por que Commit no caso "sem saldo"? (3) o que a mutação diz sobre o teste de concorrência?

**Status:** não soube responder nenhuma das três (fase 1).

**Resumo para revisar:**
- SELECT antes de gravar tem corrida (dois pedidos veem "não existe" juntos). `ON CONFLICT DO NOTHING` é uma operação atômica: 0 linhas afetadas = evento repetido; o segundo pedido espera o primeiro terminar.
- Recusa por falta de saldo é resultado de negócio. Sem Commit, o `defer Rollback` desfaz o registro do evento e a repetição seria tratada como nova (quebra a I3 para recusados). Padrão: gravar "recusada", Commit, devolver o erro depois.
- Mutação: quebrar a regra de propósito e ver o teste falhar prova que o teste não é vazio. No caso, o `CHECK` do banco foi a segunda barreira (defesa em profundidade).

## Liveness x readiness e banco fora do ar

**Pergunta:** com o banco fora por 2 minutos, o que acontece com os Pods, o /healthz e o /readyz?

**Status:** acertei a parada de tráfego (readiness); errei que os Pods reiniciariam (fase 1).

**Resumo para revisar:**
- `/healthz` (liveness) é simples e não olha dependências: falhar reinicia o container. `/readyz` (readiness) olha o banco: falhar tira o Pod do balanceamento, sem reiniciar.
- Se o liveness checasse o banco, uma queda do banco reiniciaria todos os Pods em loop (CrashLoopBackOff), piorando a recuperação.
- Com o banco de volta, o readiness passa e o tráfego retorna sozinho.

## RabbitMQ: confirms, mandatory, duplicatas e backoff

**Perguntas:** (1) publisher confirms x mandatory; (2) worker cai entre publicar e marcar; (3) por que a espera cresce e tem variação aleatória.

**Status:** (1) não soube; (2) parcial; (3) acertei (fase 1).

**Resumo para revisar:**
- Exchange recebe, routing key decide a fila, fila guarda até o consumidor dar ack.
- Publisher confirms: o broker confirma que recebeu e guardou. `mandatory`: o broker devolve a mensagem se nenhuma fila a recebe. Sem o segundo, o broker confirma e descarta em silêncio (perda que parece sucesso).
- Queda entre publicar e marcar: a linha segue pendente e é publicada de novo, uma vez a mais por queda; não depende de MaxTentativas (que conta falhas de publicação). O consumidor descarta repetidas pelo message_id (= id da linha do outbox).
- Backoff crescente + jitter: dá tempo para a causa passar e evita que vários workers tentem juntos (efeito manada).

## Consumidor: mensagem inválida x falha passageira, ack e routing key compartilhada

**Perguntas:** (1) por que inválida vai para as mortas e falha do Redis volta para a fila? (2) por que `nack` seria pior para versão antiga? (3) dois canais com a mesma routing key, quem recebe?

**Status:** (2) acertei; (1) intuição certa, explicação do Redis errada; (3) errei (fase 1).

**Resumo para revisar:**
- Inválida = defeito da mensagem (nunca funciona): fila de mortas. Falha passageira = defeito do ambiente (Redis fora): devolver à fila depois de uma pausa. Tudo nas mortas perde avisos válidos numa queda curta; tudo devolvido faz a inválida voltar para sempre.
- Versão antiga é tratada, não é erro: `ack`. Com `nack`+requeue ela volta e é ignorada de novo, em laço infinito.
- Exchange topic: cada fila ligada recebe uma cópia (A e B recebem). Dois consumidores na MESMA fila dividem as mensagens (cada uma vai para um só). Sem fila ligada: `NO_ROUTE`, a mensagem volta ao worker.
- Fila sem consumidor cresce para sempre; em produção limitar com TTL ou tamanho máximo.

## Argo CD: quem renderiza e quem compara

**Pergunta:** qual componente do Argo CD renderiza o chart e qual compara o resultado com o cluster?

**Status:** errei: respondi que quem renderiza é o `argocd-server` e que o resultado seria o `dex-server` (semana 5).

**Resumo para revisar:**
- **`repo-server` renderiza.** Clona o Git e gera o YAML final (roda o equivalente a `helm template` com os values).
- **`application-controller` compara e aplica.** Pega o YAML do `repo-server`, compara com o que está vivo no cluster e decide `Synced` ou `OutOfSync`. Também executa o sync e o `selfHeal`.
- **`argocd-server`** é a API e a interface (e o que a CLI chama): autentica e mostra. Não renderiza nem compara.
- **`dex-server`** é só login (SSO), sem relação com o resultado do deploy.
- `redis` é cache do Argo CD (não é o Redis do canal). `applicationset-controller` gera Applications a partir de um modelo. `notifications-controller` envia alertas (candidato ao alerta futuro).
- Fluxo: `Git → repo-server (renderiza) → application-controller (compara com o cluster) → cluster`.
- Onde olhar quando algo falha: erro ao gerar o chart (como o `required image.tag`) aparece no log do **`repo-server`**; diferença entre Git e cluster, no do **`application-controller`**. O `argocd-server` quase nunca é o culpado.

**Referência:** documentação oficial do Argo CD, seção de arquitetura **[a conferir os detalhes]**.

## GitOps: a própria Application também precisa de dono (app-of-apps)

**Perguntas:** (1) por que o pod não trocou sozinho depois do merge do PR do chart? (2) devemos deixar o Argo CD gerenciar também os objetos `Application`?

**Status:** dúvidas suas durante os testes do canal (sem quiz); a segunda ideia estava certa (dez/2026).

**Resumo para revisar:**
- Mudar o **values** de um app chega sozinho: o Argo CD lê o arquivo do Git a cada ~3 min. Mudar o **commit do chart** não chegou: ele mora no objeto `Application`, e esse objeto era aplicado à mão. O Git dizia `15d9b70`, o cluster seguia no chart antigo e o Argo CD dizia `Synced`, porque comparava o que o objeto mandava.
- **App-of-apps:** uma Application raiz (`apps-homolog`) lê a pasta `apps/homolog/` e cria as outras. Mudar um app passa a ser só um PR. Provado duas vezes: o KEDA apareceu sozinho, e a troca do commit do chart chegou sozinha.
- **A raiz é ponto sensível.** Quem mergeia em `apps/` cria Applications. Por isso: projeto próprio que só pode criar objetos `Application`, e o projeto `default` trancado (por padrão ele aceita qualquer repositório e destino, uma escalada de privilégio).
- **`prune: false` na raiz:** apagar o arquivo não apaga o app, porque removê-lo levaria junto o que ele criou (Redis e RabbitMQ sem persistência).
- **Ovo e galinha:** os projetos e a raiz continuam aplicados à mão; alguém precisa criar a primeira.
- **Ordem de chegada:** o commit do chart (atualizado pela raiz) e os values (lidos da `main` pelo app) andam em velocidades diferentes. Mudar os dois no mesmo PR deixou o canal `Degraded` por alguns minutos (values novos com o chart velho).

**Referência:** ADR 0008.

## Autoscaling por fila: KEDA, HPA e o selfHeal

**Perguntas:** (1) por que escalar pela fila e não pela CPU? (2) por que o pod demorava a subir e o que fazer antes de uma rajada? (3) o cron do KEDA é a ferramenta certa?

**Status:** ideia sua (escalar pela fila e pré-aquecer antes de uma virada de Black Friday); a pergunta sobre a ferramenta foi boa (dez/2026).

**Resumo para revisar:**
- Canal de fila é limitado por **espera e I/O**, não por CPU: com a fila crescendo, a CPU ficaria baixa e o HPA por CPU não escalaria. O KEDA lê o tamanho da fila (`QueueLength`, que por HTTP conta prontas **mais** não confirmadas) e o HPA calcula `réplicas = fila / queueLength`.
- **`selfHeal` x autoscaler:** com o autoscaling ligado, o Deployment **não pode** fixar `replicas` no Git; o `selfHeal` derrubaria os pods que o autoscaler criou.
- **O KEDA roda em outro namespace.** O nome curto `rabbitmq` só resolve dentro de `duna`; do namespace do KEDA deu `lookup ... server misbehaving`. Precisa do nome completo `rabbitmq.duna.svc.cluster.local`.
- **Subida em degraus:** observado 5 para 10 para 20 para 70, a cada ~15 s (dobra; o padrão do HPA, **[a conferir]**). **Descida:** o HPA espera ~5 min usando a **maior** recomendação recente (`ScaleDownStabilized`); nunca desce de imediato.
- **Cron do KEDA** sobe um **piso** de réplicas numa janela, antes da fila encher (o HPA usa o **maior** entre os gatilhos). Observado: com a janela aberta, o canal desceu de 5 para 3, não para 1. É a ferramenta certa para pico **previsível** e declarada no Git; pico inesperado depende do gatilho da fila. Um CronJob mexendo em `minReplicas` brigaria com o `selfHeal`.
- **Dimensionar é conta:** `queueLength` = vazão de um pod x tempo de escoamento tolerado. Com o canal lento (5 s por aviso), um pod faz 0,2 aviso/s; 70 pods fazem ~14/s e não davam conta de ~17/s de entrada (`ScalingLimited: TooManyReplicas`). O teto de réplicas é decisão de capacidade, não de ferramenta.
- **Cada pod segura até 10 mensagens em processamento** (`prefetch`); por isso o "em processamento" da fila é ~10 por pod.
- **O que o teste não provou:** a subida foi rápida (~1 s) porque a imagem (5 MB) já estava no nó e o Go sobe em milissegundos. Não representa a OCI (nó novo, imagem fria). Para isso o cron existe.

**Referência:** documentação oficial do KEDA (escaladores `rabbitmq` e `cron`) **[a conferir o que o cron faz fora da janela]**; ADR 0008.

## Redis: timeout, latência e o que fazer se virar gargalo

**Perguntas:** (1) por que cada tentativa de retry levava 8 a 21 s? (2) o que significa a saída do `redis-cli --latency`? (3) dá para ver o histórico do Redis? (4) se o Redis virar gargalo, só ampliar recursos ou montar cluster?

**Status:** dúvidas suas durante o teste de retry e a rajada (dez/2026).

**Resumo para revisar:**
- **Timeout:** o go-redis tenta conectar **5 vezes** (`DialerRetries`), até **5 s** cada (`DialTimeout`). Como o consumidor processa uma mensagem por vez, uma mensagem presa parava a fila inteira. Conserto em duas camadas: prazo por operação (3 s) e timeouts curtos no cliente. A doc do go-redis avisa que o prazo no contexto não interrompe os dials em segundo plano.
- **`--latency`:** colunas **mínimo, máximo, média (ms) e nº de amostras**. Observado sob 70 pods: média 0,23 ms, máximo 11,8 ms. O `SLOWLOG` registra só o tempo de **execução** do comando; o `PING` mede ida e volta e inclui a **espera** na fila do Redis (um comando por vez), por isso um pico de 11 ms pode não ser um comando lento. Hipótese não confirmada: o `fork` do snapshot RDB.
- **Histórico:** o Redis não guarda série temporal. O `INFO` é uma foto (contadores acumulados desde que subiu); o `SLOWLOG` guarda só comandos acima de 10 ms; o monitor de latência vem **desligado** (`latency-monitor-threshold 0`). Para curvas no tempo: Prometheus e Grafana com o `redis_exporter`.
- **Ruído:** ~99% dos comandos eram `PING` do readiness dos pods; o trabalho real do canal é uma fração mínima.
- **Se virar gargalo, em ordem de custo:** (1) **medir** (latência, ops/s, `SLOWLOG`) antes de agir; (2) **ampliar recursos** (vertical), o primeiro a tentar; (3) **Sentinel** (alta disponibilidade e leitura em réplicas, mas **escrita continua em um só nó**, então não resolve gargalo de escrita); (4) **Redis Cluster** (divide as chaves, escala escrita). Nossa chave `canal:<canal>:saldo:<produto>` é uma por produto e vai como `KEYS` do script Lua, então o modelo já é compatível com sharding. O custo do cluster é o cliente em modo cluster e o orçamento de CPU e memória da OCI Always Free.

## ReplicaSets, Helm e imagens prontas

**Perguntas:** (1) por que há tantos ReplicaSets no ambiente? (2) por que criamos coisas a partir do Helm? (3) por que não usar a imagem pronta direto no Argo CD?

**Status:** dúvidas suas ao olhar a interface do Argo CD (dez/2026).

**Resumo para revisar:**
- **ReplicaSet** é o registro de uma versão do template do pod. Cada mudança no template (imagem, variável, probe) cria um novo e escala o antigo para 0, que fica guardado para rollback. O Kubernetes mantém os últimos **10** (`revisionHistoryLimit`). Por isso viu 7 (rev 1 a 8) com um só pod vivo. No nosso fluxo o rollback é por Git, então o histórico serve pouco.
- **O Argo CD não implanta imagens, e sim manifestos** (YAML de Deployment, Service...), vindos de Git, de um chart Helm ou do Kustomize. Uma imagem sozinha não diz réplicas, porta, variáveis, probes nem Secret. O chart é o jeito de entregar a imagem com a configuração certa.
- **Imagens prontas já usamos:** Redis, RabbitMQ e KEDA vêm de imagens oficiais, entregues por charts de terceiros. Só o **canal** tem imagem própria (código nosso), construída no CI e publicada no GHCR.
- **O ScaledObject mora no chart do canal** porque pertence ao app (nome do alvo, fila, credencial), é opcional por ambiente (`autoscaling.enabled`) e precisa concordar com o Deployment sobre quem manda no `replicas`.
- **Por que Helm e não YAML solto:** values por ambiente, flags (`lento`, `duplica`, `autoscaling`), e o mesmo chart servindo homologação e produção.

## Observabilidade vem antes do AIOps

**Pergunta:** como colocar AIOps no ambiente e mostrar ao time de DevOps qual foi o gargalo depois de uma rajada?

**Status:** ideia sua (dez/2026).

**Resumo para revisar:**
- Hoje o gargalo só apareceu porque a mão rodou `kubectl`, `rabbitmqctl` e `redis-cli`, e o histórico se perdeu. **Sem métricas guardadas não há o que analisar.**
- Camadas: (1) **observabilidade** (Prometheus, Grafana, `/metrics` no canal, exporters); (2) **relatório de gargalo por regras** (método USE: utilização, saturação, erros por componente), determinístico e auditável; (3) **IA** sobre o relatório estruturado, para narrar e recomendar, em somente leitura.
- **A IA fica fora do caminho do estoque:** saldo e ledger continuam determinísticos. Só números agregados e anonimizados vão a um LLM externo (nada de logs brutos, Secrets nem topologia).
- Registrado no roadmap como candidato, dentro do prazo só se sobrar tempo depois do hub no cluster.

**Referência:** `docs/roadmap.md`, seção "Observabilidade e AIOps (candidatos)".

