# 0001: Backup do PostgreSQL no lab (pg_dump diário no OCI Object Storage)

Status: aceito (RPO de 24 h confirmado).

## Contexto
O PostgreSQL é a fonte da verdade (I1 a I5) e roda no k3s de um nó, na OCI. Se
instância e volume se perderem juntos, os movimentos confirmados se perdem (I2).
É um lab: a base é pequena e não há exigência de RPO zero.

## Decisão
- `pg_dump` lógico, uma vez por dia, enviado a um bucket do **OCI Object
  Storage** (não AWS S3).
- Retenção: **3 backups**, aplicada por **lifecycle rule do bucket** (por idade),
  definida em Terraform. Não há script que apague manualmente. Versionamento do
  bucket ligado.
- Credenciais e chave de criptografia vêm do Vault; nada no repositório.
- **Alerta de idade do último backup bem-sucedido** (Alertmanager). A lifecycle
  rule por idade continua apagando mesmo se os backups falharem; sem alerta, o
  lab pode ficar sem nenhum backup. O `CronJob` usa `concurrencyPolicy: Forbid`
  e `activeDeadlineSeconds` para um Job travado não bloquear os seguintes em
  silêncio.
- **Teste de restauração** agendado: restaura num Postgres temporário e confere
  uma contagem. Backup sem restauração testada não conta.

## Alternativas
- Base backup + WAL arquivado (PITR): RPO de segundos a minutos, mas mais
  complexo; fica como evolução se o RPO precisar cair.
- Réplica assíncrona ou síncrona: exige segundo nó; entra na fase 4.
- Apagar o backup do dia anterior (retenção de 1): descartada, porque um backup
  de hoje corrompido deixaria o lab sem nenhum bom.

## Consequências
- **RPO de até 24 h.** A I2 vale com a ressalva: no nó único, até um dia de
  movimentos confirmados pode se perder.
- Retenção de 3 dias: corrupção percebida depois de 3 dias não é recuperável por
  backup. Aceito no lab.
- `pg_dump` não permite PITR e fica lento em bases grandes; aceito, pois a base é
  pequena.
- O RPO real será medido num game day da fase 4 e comparado com esta hipótese.
- Detalhes de compatibilidade S3 da OCI e de restore: **[a conferir]**.
