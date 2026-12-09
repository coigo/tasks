-- name: ListProjetos :many
SELECT id, nome FROM projetos
WHERE deletado_em IS NULL
ORDER BY nome;

-- name: GetProjetoById :one
SELECT id, nome, detalhes, criado_em, deletado_em, atualizado_em FROM projetos
WHERE id = $1 limit 1;

-- name: GetFilaConfiguracao :one
SELECT id, situacao_em_andamento_id, situacao_disponivel_id, situacao_conclusao_id
FROM fila_configuracao
WHERE id = 1;

-- name: GetTarefaSituacaoById :one
SELECT id, descricao, encerra_tarefa, cor, criado_em, atualizado_em FROM tarefas_situacoes
WHERE id = $1 limit 1;

-- name: ListTarefaTipos :many
SELECT id, descricao, criado_em, atualizado_em FROM tarefas_tipo
ORDER BY descricao;

-- name: GetMaxNumeroTarefaByAno :one
SELECT COALESCE(MAX(numero), 0) FROM tarefas WHERE ano = $1;

-- name: CreateTarefa :one
INSERT INTO tarefas (
    numero, ano, titulo, descricao, projeto_id,
    criado_por_id, responsavel_id, situacao_id, tipo_id,
    prioridade, complexidade, pesquisa
)
VALUES ($1, $2, $3, $4, $5, $6, NULL, $7, $8,
    COALESCE(sqlc.narg('prioridade')::text, 'media'), sqlc.narg('complexidade')::text,
    to_tsvector('portuguese', sqlc.arg(pesquisa)::text))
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

-- name: ListTarefas :many
-- Ordem: prioridade (alta primeiro), mais antiga primeiro.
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
WHERE (sqlc.narg('responsavel_id')::int IS NULL OR t.responsavel_id = sqlc.narg('responsavel_id'))
  AND (sqlc.narg('situacao_id')::int IS NULL OR t.situacao_id = sqlc.narg('situacao_id'))
  AND (sqlc.narg('projeto_id')::int IS NULL OR t.projeto_id = sqlc.narg('projeto_id'))
  AND (
    sqlc.narg(busca)::text IS NULL
    OR t.pesquisa @@ websearch_to_tsquery('portuguese', sqlc.narg(busca)::text)
  )
  AND (sqlc.arg('incluir_encerradas')::bool = TRUE OR s.encerra_tarefa = FALSE)
ORDER BY
  CASE t.prioridade WHEN 'alta' THEN 3 WHEN 'media' THEN 2 ELSE 1 END DESC,
  t.criado_em ASC,
  t.id ASC
LIMIT sqlc.arg('limite')::int;

-- name: UpdateTarefa :one
UPDATE tarefas
SET titulo = $2,
    descricao = $3,
    prioridade = $4,
    complexidade = $5,
    pesquisa = to_tsvector('portuguese', sqlc.arg(pesquisa)::text),
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = $1
  AND (responsavel_id IS NULL OR responsavel_id = sqlc.arg('usuario_id')::int)
RETURNING id, numero, ano, titulo, descricao, projeto_id, criado_por_id, responsavel_id, situacao_id, tipo_id, inicio_previsto, prazo, tarefa_pai_id, prioridade, complexidade, assumida_em, criado_em, atualizado_em;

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
