-- Retry com espera (backoff) e desistência no outbox.
-- Etapa "expand": só ADICIONA colunas com valor padrão ou nulas, então uma
-- versão antiga do worker continua funcionando durante um deploy gradual.

ALTER TABLE outbox
    ADD COLUMN proxima_tentativa_em TIMESTAMPTZ NOT NULL DEFAULT now(), -- só é lida depois desta hora
    ADD COLUMN ultimo_erro          TEXT,                               -- para troubleshooting
    ADD COLUMN desistiu_em          TIMESTAMPTZ;                        -- NULL = ainda em jogo
