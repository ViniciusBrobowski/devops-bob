# 0004: Mensageria: RabbitMQ na entrega e Kafka como log de eventos

Status: aceito para o **RabbitMQ**. O Kafka continua como extra, decidido depois
do RabbitMQ funcionar.

## Contexto
O worker do outbox precisa entregar as mudanças de saldo aos canais (pelo menos
uma vez, I2/I3). Os canais simulados são serviços separados, cada um com seu
repo e pipeline. Quero aprender os dois modelos: fila (ack, retry, DLQ) e log
(offset, replay). Ambiente: k3s em instâncias Arm do Always Free da OCI.
Conferido na documentação da OCI em 2026-12-05: o Always Free equivale a
**2 OCPUs e 12 GB** de memória no total (não 4 e 24), e não há PostgreSQL
gerenciado gratuito, então o Postgres roda no cluster. Capacidade na região:
**[a conferir ao criar a instância]**.

## Decisão
- **RabbitMQ** na entrega aos canais: o worker publica a partir do outbox; cada
  canal consome com ack, retry com espera e fila de mensagens mortas (DLQ).
- **Kafka** (um broker) como log de eventos de estoque, consumido pela
  reconciliação para reler o passado (I4). Entra depois do RabbitMQ.
- O PostgreSQL continua decidindo as reservas (I5). Os brokers só transportam.
- Ambos instalados por charts Helm prontos, via Argo CD **[a conferir charts e
  suporte a arm64]**.

## Alternativas
- Só RabbitMQ: cumpre o essencial; perde o aprendizado de log e replay.
- Só Kafka: retry e DLQ precisam ser construídos; mais pesado no cluster.
- Redis como fila: descartado; Redis fica só para idempotência e limite de
  taxa (opcional).
- Worker chamando os canais por HTTP direto: simples, mas sem desacoplamento
  nem aprendizado de mensageria.

## Consequências
- Dois componentes stateful a operar, com persistência e backup próprios.
- Mais pipeline, mais Helm, mais observabilidade (filas, lag de consumidor).
- O Kafka é o primeiro item a ser cortado se o prazo apertar.
- Imagens precisam ser arm64 (afeta o build dos serviços Go).
