# 0005: Controle de custo e limites de recurso

Status: proposto.

## Contexto
A conta da OCI é Pay As You Go. O Always Free (2 OCPUs Arm e 12 GB de memória
no total, 200 GB de volume, 20 GB de Object Storage) continua gratuito, mas
tudo acima disso é cobrado, e a OCI não corta sozinha. Teto aceito para o
projeto: **R$ 50 por mês**. Preços de lista conferidos em 2026-12-05: A1 a
US$ 0,01 por OCPU-hora e US$ 0,0015 por GB-hora; 4 OCPUs e 24 GB ligados
24h custariam cerca de US$ 27 por mês acima do free **[estimativa, a conferir
na fatura]**.

## Decisão
- Começar **dentro do Always Free** (2 OCPUs e 12 GB) e **medir** o consumo
  antes de pagar por mais.
- **Orçamento mensal** de R$ 50 no compartment `DunaCloud`, por Terraform,
  com alertas por e-mail: gasto real em 50% e 100%, e previsão de 100%.
  O orçamento **só alerta**, não bloqueia.
- O e-mail dos alertas fica só no `terraform.tfvars` (ignorado pelo git).
- Ambiente efêmero: desligar o que não estiver em uso. A cobrança é por hora.

## Alternativas
- Subir já para 4 OCPUs e 24 GB: folga, mas custo contínuo sem necessidade medida.
- Sem orçamento: um recurso esquecido gera fatura sem aviso. Descartada.
- Postgres gerenciado no Azure: ver ADR futuro; latência entre nuvens e uma
  terceira superfície de segurança.

## Consequências
- O alerta chega depois do gasto, não impede: a disciplina de desligar continua
  necessária.
- O orçamento cobre só o compartment `DunaCloud`; recursos fora dele (outras
  nuvens, outros compartments) não entram.
- Se o consumo medido ultrapassar o free, decidimos o aumento com base em dados.
