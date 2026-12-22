# 0007: Ambientes, promoção de imagem e Argo CD Image Updater

Status: proposto.

## Contexto
O ADR 0006 pôs o deploy no Argo CD, com o estado no `duna-gitops`. Faltava resolver como
uma versão nova do código chega ao cluster. Hoje isso é manual e propenso a erro: construir
a imagem no Docker local, subir o commit do chart em `apps/local/canal.yaml` e subir a tag
em `values/local/canal.yaml`. A tag fixa `dev` já causou um incidente: o nó reaproveitou a
imagem antiga e o pod novo (com readiness probe) rodou código velho e nunca ficou pronto.

Queremos o fluxo de uma empresa grande: código aprovado por desenvolvimento, deploy em
homologação, e uma aprovação separada, do dono de produção, para promover a versão.

Restrições:
- Um desenvolvedor só no lab (os papéis são simulados), notebook amd64 como primeiro
  ambiente e OCI (Arm) depois.
- Rulesets só valem em repositório público (plano gratuito); a imagem não contém segredo
  (credenciais vêm de Secret em tempo de execução).
- A OCI não enxerga o Docker local: a imagem precisa estar num registro.

## Decisão
1. **Dois ambientes.** `homolog` é o notebook (Docker Desktop); `prod` será a OCI, criado na
   migração. O que o ADR 0006 chamava de `local` passa a se chamar `homolog`
   (`apps/homolog`, `values/homolog`).
2. **Construir uma vez, promover a mesma imagem.** O CI do `duna-channel` constrói a imagem a
   cada merge na `main` e a publica no **GHCR** (`ghcr.io`), **pública**, com a tag igual ao
   commit. É multi-arch (amd64 e arm64), para servir ao notebook e à OCI. Produção roda
   exatamente a imagem testada em homologação (mesma tag e mesmo digest).
3. **Homologação é automática.** O **Argo CD Image Updater** observa o registro, só no
   cluster de homologação, e abre PR no `duna-gitops` com a tag nova. O PR é mergeado
   automaticamente quando os checks obrigatórios passam. Nenhuma aprovação humana de deploy.
4. **Produção é por promoção.** Um PR no `duna-gitops` troca a tag de `prod` pela que já está
   em homologação. **O dono de produção aprova** (CODEOWNERS no caminho de `prod`). O Image
   Updater nunca escreve em `prod`.
5. **Aprovações humanas no total: duas**, a do código (PR no `duna-channel`) e a da promoção
   (PR de `prod`).
6. **Um Argo CD por cluster.** O do notebook lê `apps/homolog`; o da OCI lerá `apps/prod`.
   O do notebook não controla a OCI.
7. **Segredos separados por ambiente**, criados em cada cluster; nunca compartilhados.
8. **A versão do chart continua fixada por commit** em `apps/<ambiente>/canal.yaml`. O Image
   Updater atualiza só a imagem. Mudança que mexe no chart e na imagem exige subir os dois
   (decisão revisitável: seguir a `main` do chart em homologação).
9. **Primeiro passo de adoção:** testar o Image Updater em um arquivo descartável antes do
   `values/homolog/canal.yaml`, por causa do histórico de problemas com Applications de
   várias fontes (ver Consequências).

## Alternativas
- **Manter tudo manual:** é a origem do incidente da tag `dev`.
- **O CI abrir o PR no `duna-gitops`** (sem Image Updater): mais simples, sem componente novo
  no cluster, e sobe chart e imagem juntos. Ficou de fora por decisão de aprendizado; segue
  como plano B se o multi-source não funcionar.
- **Push direto na `main` do `duna-gitops`:** fura o ruleset (PR e checks obrigatórios).
- **Registro privado:** exigiria `imagePullSecret` e um token a mais, sem ganho, já que a
  imagem não tem segredo.
- **Auto-merge também em produção:** remove justamente o portão que se quer manter.

## Consequências
- **Componente novo e privilegiado.** O Image Updater precisa de credencial para abrir PR no
  `duna-gitops` (token fine-grained restrito a esse repositório, ou GitHub App). Quem a
  obtiver pode propor mudanças no que roda no cluster; o ruleset e os checks limitam o
  estrago, e a credencial entra na fase de segurança do cluster.
- **Risco técnico conhecido:** o suporte a Applications de várias fontes teve problemas
  relatados (arquivo de values sobrescrito, arquivo errado). **[a conferir]** se foram
  corrigidos na versão adotada (v1.5.1, chart 1.5.4 na data deste ADR).
- **Auto-merge exige** habilitar "Allow auto-merge" no `duna-gitops` e um workflow que o
  ative só nos PRs da branch do Image Updater. Os checks do `duna-gitops` não testam se a
  imagem funciona: quem protege contra imagem quebrada é a readiness probe com o rolling
  update (o pod antigo permanece até o novo ficar pronto, comprovado no lab).
- **Limitação:** homologação só avança com o notebook ligado.
- **Imagem multi-arch** aumenta o tempo de build do CI; o `Dockerfile` já compila de forma
  cruzada por `TARGETARCH`.
- **Digest:** além da tag, convém registrar o digest da imagem publicada; produção pode
  passar a fixar por digest (planejado).

## Referências a conferir
Documentação oficial do Argo CD Image Updater (CRD `ImageUpdater`, write-back em Git com PR,
`helmvalues`, multi-source) e do GHCR (visibilidade de pacotes, `GITHUB_TOKEN` com
`packages: write`).
