-- name: GetFilaConfiguracao :one
SELECT id, situacao_em_andamento_id, situacao_disponivel_id, situacao_conclusao_id
FROM fila_configuracao
WHERE id = 1;

-- name: UpdateFilaConfiguracao :one
UPDATE fila_configuracao
SET situacao_em_andamento_id = sqlc.narg('situacao_em_andamento_id'),
    situacao_disponivel_id = sqlc.narg('situacao_disponivel_id'),
    situacao_conclusao_id = sqlc.narg('situacao_conclusao_id')
WHERE id = 1
RETURNING id, situacao_em_andamento_id, situacao_disponivel_id, situacao_conclusao_id;

-- name: ListFilaTarefas :many
-- ordenar_por: 'prioridade' (padrao), 'antiguidade' ou 'projeto'.
-- Desempate sempre por criado_em e id.
SELECT t.id, t.numero, t.ano, t.titulo, t.descricao, t.projeto_id,
       t.criado_por_id, t.responsavel_id, t.situacao_id, t.tipo_id,
       t.inicio_previsto, t.prazo, t.tarefa_pai_id,
       t.prioridade, t.complexidade, t.assumida_em,
       t.criado_em, t.atualizado_em,
       p.nome AS projeto_nome,
       u_criado.nome AS criado_por_nome,
       u_resp.nome AS responsavel_nome,
       s.descricao AS situacao_descricao,
       s.encerra_tarefa AS situacao_encerra_tarefa,
       s.cor AS situacao_cor,
       tp.descricao AS tipo_descricao
FROM tarefas t
JOIN projetos p ON p.id = t.projeto_id
JOIN usuarios u_criado ON u_criado.id = t.criado_por_id
LEFT JOIN usuarios u_resp ON u_resp.id = t.responsavel_id
JOIN tarefas_situacoes s ON s.id = t.situacao_id
JOIN tarefas_tipo tp ON tp.id = t.tipo_id
WHERE (t.responsavel_id IS NULL OR t.responsavel_id = sqlc.arg('usuario_id')::int)
  AND t.situacao_id = sqlc.arg('situacao_disponivel_id')::int
  AND (sqlc.narg('projeto_id')::int IS NULL OR t.projeto_id = sqlc.narg('projeto_id')::int)
ORDER BY
  (CASE WHEN sqlc.arg('ordenar_por')::text = 'prioridade' THEN
    CASE t.prioridade WHEN 'alta' THEN 3 WHEN 'media' THEN 2 ELSE 1 END
  END) DESC NULLS LAST,
  (CASE WHEN sqlc.arg('ordenar_por')::text = 'projeto' THEN p.nome END) ASC NULLS LAST,
  t.criado_em ASC,
  t.id ASC;

-- name: ListFilaTarefasDeOutros :many
-- Tarefas em andamento de outros usuarios (somente leitura). Mesmos criterios de ordenacao de ListFilaTarefas.
SELECT t.id, t.numero, t.ano, t.titulo, t.descricao, t.projeto_id,
       t.criado_por_id, t.responsavel_id, t.situacao_id, t.tipo_id,
       t.inicio_previsto, t.prazo, t.tarefa_pai_id,
       t.prioridade, t.complexidade, t.assumida_em,
       t.criado_em, t.atualizado_em,
       p.nome AS projeto_nome,
       u_criado.nome AS criado_por_nome,
       u_resp.nome AS responsavel_nome,
       s.descricao AS situacao_descricao,
       s.encerra_tarefa AS situacao_encerra_tarefa,
       s.cor AS situacao_cor,
       tp.descricao AS tipo_descricao
FROM tarefas t
JOIN projetos p ON p.id = t.projeto_id
JOIN usuarios u_criado ON u_criado.id = t.criado_por_id
LEFT JOIN usuarios u_resp ON u_resp.id = t.responsavel_id
JOIN tarefas_situacoes s ON s.id = t.situacao_id
JOIN tarefas_tipo tp ON tp.id = t.tipo_id
WHERE t.responsavel_id IS NOT NULL
  AND t.responsavel_id <> sqlc.arg('usuario_id')::int
  AND t.situacao_id = sqlc.arg('situacao_em_andamento_id')::int
  AND (sqlc.narg('projeto_id')::int IS NULL OR t.projeto_id = sqlc.narg('projeto_id')::int)
ORDER BY
  (CASE WHEN sqlc.arg('ordenar_por')::text = 'prioridade' THEN
    CASE t.prioridade WHEN 'alta' THEN 3 WHEN 'media' THEN 2 ELSE 1 END
  END) DESC NULLS LAST,
  (CASE WHEN sqlc.arg('ordenar_por')::text = 'projeto' THEN p.nome END) ASC NULLS LAST,
  t.criado_em ASC,
  t.id ASC;

-- name: ListTarefasAtuaisDoUsuario :many
SELECT t.id, t.numero, t.ano, t.titulo, t.descricao, t.projeto_id,
       t.criado_por_id, t.responsavel_id, t.situacao_id, t.tipo_id,
       t.inicio_previsto, t.prazo, t.tarefa_pai_id,
       t.prioridade, t.complexidade, t.assumida_em,
       t.criado_em, t.atualizado_em,
       p.nome AS projeto_nome,
       u_criado.nome AS criado_por_nome,
       u_resp.nome AS responsavel_nome,
       s.descricao AS situacao_descricao,
       s.encerra_tarefa AS situacao_encerra_tarefa,
       s.cor AS situacao_cor,
       tp.descricao AS tipo_descricao
FROM tarefas t
JOIN projetos p ON p.id = t.projeto_id
JOIN usuarios u_criado ON u_criado.id = t.criado_por_id
LEFT JOIN usuarios u_resp ON u_resp.id = t.responsavel_id
JOIN tarefas_situacoes s ON s.id = t.situacao_id
JOIN tarefas_tipo tp ON tp.id = t.tipo_id
WHERE t.responsavel_id = sqlc.arg('usuario_id')::int
  AND t.situacao_id = sqlc.arg('situacao_em_andamento_id')::int
ORDER BY t.assumida_em ASC NULLS LAST, t.id ASC;

-- name: AssumirTarefa :one
UPDATE tarefas
SET responsavel_id = sqlc.arg('usuario_id')::int,
    situacao_id = sqlc.arg('situacao_em_andamento_id')::int,
    assumida_em = CURRENT_TIMESTAMP,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = sqlc.arg('id')
  AND (responsavel_id IS NULL OR responsavel_id = sqlc.arg('usuario_id')::int)
  AND situacao_id = sqlc.arg('situacao_disponivel_id')::int
RETURNING id, numero, ano, titulo, descricao, projeto_id, criado_por_id, responsavel_id, situacao_id, tipo_id, inicio_previsto, prazo, tarefa_pai_id, prioridade, complexidade, assumida_em, criado_em, atualizado_em;

-- name: DevolverTarefa :one
UPDATE tarefas
SET responsavel_id = NULL,
    situacao_id = sqlc.arg('situacao_disponivel_id')::int,
    assumida_em = NULL,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = sqlc.arg('id')
  AND responsavel_id = sqlc.arg('usuario_id')::int
  AND situacao_id = sqlc.arg('situacao_em_andamento_id')::int
RETURNING id, numero, ano, titulo, descricao, projeto_id, criado_por_id, responsavel_id, situacao_id, tipo_id, inicio_previsto, prazo, tarefa_pai_id, prioridade, complexidade, assumida_em, criado_em, atualizado_em;

-- name: ConcluirTarefa :one
UPDATE tarefas
SET situacao_id = sqlc.arg('situacao_conclusao_id')::int,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = sqlc.arg('id')
  AND responsavel_id = sqlc.arg('usuario_id')::int
  AND situacao_id = sqlc.arg('situacao_em_andamento_id')::int
RETURNING id, numero, ano, titulo, descricao, projeto_id, criado_por_id, responsavel_id, situacao_id, tipo_id, inicio_previsto, prazo, tarefa_pai_id, prioridade, complexidade, assumida_em, criado_em, atualizado_em;

-- name: ListHistoricoConclusoesHoje :many
SELECT t.id, t.titulo, t.projeto_id, p.nome AS projeto_nome, t.atualizado_em AS concluida_em
FROM tarefas t
JOIN projetos p ON p.id = t.projeto_id
WHERE t.responsavel_id = sqlc.arg('usuario_id')::int
  AND t.situacao_id = sqlc.arg('situacao_conclusao_id')::int
  AND t.atualizado_em >= CURRENT_DATE
  AND t.atualizado_em < CURRENT_DATE + INTERVAL '1 day'
ORDER BY t.atualizado_em DESC, t.id DESC;

-- name: CreateTarefaRapida :one
INSERT INTO tarefas (
    numero, ano, titulo, descricao, projeto_id,
    criado_por_id, responsavel_id, situacao_id, tipo_id,
    prioridade, complexidade, pesquisa
)
VALUES (
    sqlc.arg('numero'), sqlc.arg('ano'), sqlc.arg('titulo'), sqlc.narg('descricao'), sqlc.arg('projeto_id'),
    sqlc.arg('criado_por_id'), NULL, sqlc.arg('situacao_disponivel_id')::int, sqlc.arg('tipo_id'),
    COALESCE(sqlc.narg('prioridade')::text, 'media'), sqlc.narg('complexidade')::text,
    to_tsvector('portuguese', sqlc.arg('pesquisa')::text)
)
RETURNING id, numero, ano, titulo, descricao, projeto_id, criado_por_id, responsavel_id, situacao_id, tipo_id, inicio_previsto, prazo, tarefa_pai_id, prioridade, complexidade, assumida_em, criado_em, atualizado_em;

-- name: GetTarefaById :one
SELECT t.id, t.numero, t.ano, t.titulo, t.descricao, t.projeto_id,
       t.criado_por_id, t.responsavel_id, t.situacao_id, t.tipo_id,
       t.inicio_previsto, t.prazo, t.tarefa_pai_id,
       t.prioridade, t.complexidade, t.assumida_em,
       t.criado_em, t.atualizado_em,
       p.nome AS projeto_nome,
       u_criado.nome AS criado_por_nome,
       u_resp.nome AS responsavel_nome,
       s.descricao AS situacao_descricao,
       s.encerra_tarefa AS situacao_encerra_tarefa,
       s.cor AS situacao_cor,
       tp.descricao AS tipo_descricao
FROM tarefas t
JOIN projetos p ON p.id = t.projeto_id
JOIN usuarios u_criado ON u_criado.id = t.criado_por_id
LEFT JOIN usuarios u_resp ON u_resp.id = t.responsavel_id
JOIN tarefas_situacoes s ON s.id = t.situacao_id
JOIN tarefas_tipo tp ON tp.id = t.tipo_id
WHERE t.id = $1 limit 1;

-- name: GetMaxNumeroTarefaByAno :one
SELECT COALESCE(MAX(numero), 0) FROM tarefas WHERE ano = $1;

-- name: GetTarefaSituacaoById :one
SELECT id, descricao, encerra_tarefa, cor, criado_em, atualizado_em FROM tarefas_situacoes
WHERE id = $1 limit 1;

-- name: ListTarefaTipos :many
SELECT id, descricao, criado_em, atualizado_em FROM tarefas_tipo
ORDER BY descricao;

-- name: GetProjetoById :one
SELECT id, nome, detalhes, criado_em, deletado_em, atualizado_em FROM projetos
WHERE id = $1 limit 1;


-- name: GetUsuarioById :one
SELECT id, nome, usuario, notificacoes, senha, criado_em, atualizado_em FROM usuarios
WHERE id = $1 limit 1;
