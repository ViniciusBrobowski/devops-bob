#!/bin/sh
# Roda só na PRIMEIRA vez que o volume do Postgres é criado (padrão da imagem).
# Cria o banco de testes e aplica as migrações nos dois bancos.
# Para aplicar uma migração nova num volume que já existe: rode o .sql à mão
# ou apague o volume com "docker compose down -v" (apaga os dados locais).
psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d postgres -c "CREATE DATABASE duna_test" || exit 1
for db in "$POSTGRES_DB" duna_test; do
  for f in /migrations/*.sql; do
    echo "aplicando $f em $db"
    psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$db" -f "$f" || exit 1
  done
done
