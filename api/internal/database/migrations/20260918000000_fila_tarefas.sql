-- +goose Up
ALTER TABLE tarefas ALTER COLUMN responsavel_id DROP NOT NULL;

ALTER TABLE tarefas
    ADD COLUMN prioridade VARCHAR(10) NOT NULL DEFAULT 'media',
    ADD COLUMN complexidade VARCHAR(10) NULL,
    ADD COLUMN assumida_em TIMESTAMP NULL;

CREATE TABLE fila_configuracao (
    id SMALLINT PRIMARY KEY DEFAULT 1,
    situacao_em_andamento_id INT NULL REFERENCES tarefas_situacoes(id),
    situacao_disponivel_id INT NULL REFERENCES tarefas_situacoes(id),
    situacao_conclusao_id INT NULL REFERENCES tarefas_situacoes(id)
);

INSERT INTO fila_configuracao (id) VALUES (1);

ALTER TABLE tarefas_historico ADD COLUMN motivo TEXT NULL;

-- +goose Down
ALTER TABLE tarefas_historico DROP COLUMN IF EXISTS motivo;

DROP TABLE IF EXISTS fila_configuracao;

ALTER TABLE tarefas
    DROP COLUMN IF EXISTS assumida_em,
    DROP COLUMN IF EXISTS complexidade,
    DROP COLUMN IF EXISTS prioridade;

-- ATENCAO: restaurar NOT NULL falha se existirem tarefas sem responsavel
-- (responsavel_id IS NULL). Nesse caso e necessario fazer backfill manual
-- (por exemplo, atribuir criado_por_id) antes de executar este Down.
ALTER TABLE tarefas ALTER COLUMN responsavel_id SET NOT NULL;
