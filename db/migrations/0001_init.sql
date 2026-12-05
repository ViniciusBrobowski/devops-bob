-- Duna Cloud: esquema inicial (ledger, saldo, reserva, outbox, idempotência).
-- Invariantes: I1 saldo nunca negativo; I2 ledger imutável + outbox na mesma
-- transação; I3 evento único; I5 só o PostgreSQL decide.

CREATE TABLE produto (
    id   BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    sku  TEXT NOT NULL UNIQUE
);

CREATE TABLE saldo (
    produto_id  BIGINT PRIMARY KEY REFERENCES produto(id),
    disponivel  BIGINT NOT NULL CHECK (disponivel >= 0),   -- última barreira da I1
    reservado   BIGINT NOT NULL DEFAULT 0 CHECK (reservado >= 0)
);

CREATE TABLE ledger (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    produto_id  BIGINT NOT NULL REFERENCES produto(id),
    tipo        TEXT   NOT NULL,                           -- entrada, reserva, cancelamento
    quantidade  BIGINT NOT NULL CHECK (quantidade > 0),    -- o "tipo" dá a direção
    evento_id   TEXT   NOT NULL UNIQUE,                    -- I3
    criado_em   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE reserva (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    produto_id  BIGINT NOT NULL REFERENCES produto(id),
    quantidade  BIGINT NOT NULL CHECK (quantidade > 0),
    canal       TEXT   NOT NULL,
    status      TEXT   NOT NULL DEFAULT 'criada'
                CHECK (status IN ('criada', 'confirmada', 'cancelada')),
    expira_em   TIMESTAMPTZ,                               -- item B (expiração)
    criado_em   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE outbox (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tipo        TEXT  NOT NULL,
    payload     JSONB NOT NULL,
    criado_em   TIMESTAMPTZ NOT NULL DEFAULT now(),
    enviado_em  TIMESTAMPTZ,                               -- NULL = pendente
    tentativas  INT NOT NULL DEFAULT 0
);
CREATE INDEX outbox_pendentes ON outbox (id) WHERE enviado_em IS NULL;

CREATE TABLE evento_processado (
    evento_id   TEXT PRIMARY KEY,                          -- I3, inclusive para recusados
    resultado   JSONB NOT NULL,
    criado_em   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Ledger imutável (I2): bloqueia UPDATE e DELETE, inclusive para o dono do banco
-- (que ainda pode desligar o trigger). Camada extra; a principal será por
-- permissões (usuário da aplicação só com INSERT e SELECT), ver ADR futuro.
CREATE FUNCTION ledger_imutavel() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'ledger é imutável (% bloqueado)', TG_OP;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER ledger_sem_update_delete
    BEFORE UPDATE OR DELETE ON ledger
    FOR EACH ROW EXECUTE FUNCTION ledger_imutavel();
