-- name: GetUsuarioByUsuario :one
SELECT id, nome, usuario, senha, criado_em, atualizado_em FROM usuarios
WHERE usuario = $1 limit 1;

-- name: GetUsuarioById :one
SELECT id, nome, usuario, notificacoes, senha, criado_em, atualizado_em FROM usuarios
WHERE id = $1 limit 1;

-- name: ListUsuarios :many
SELECT id, nome, usuario, criado_em, atualizado_em FROM usuarios
ORDER BY nome;

-- name: CreateUsuario :one
INSERT INTO usuarios (nome, usuario, senha)
VALUES ($1, $2, $3)
RETURNING id, nome, usuario, criado_em, atualizado_em;

-- name: UpdateUsuario :one
UPDATE usuarios
SET nome = sqlc.arg(nome),
    usuario = sqlc.arg(usuario),
    senha = COALESCE(NULLIF(sqlc.arg(senha), ''), senha),
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = sqlc.arg(id)
RETURNING id, nome, usuario, criado_em, atualizado_em;

-- name: DeleteUsuario :exec
DELETE FROM usuarios WHERE id = $1;

-- name: UpdateUsuarioNotificacoes :exec
UPDATE usuarios
SET notificacoes = sqlc.arg(notificacoes)
WHERE id = sqlc.arg(id);

-- name: ListNotificacoes :one
SELECT notificacoes
FROM usuarios
WHERE id = sqlc.arg(id);

-- name: GetProjetoById :one
SELECT id, nome, detalhes, criado_em, deletado_em, atualizado_em FROM projetos
WHERE id = $1 limit 1;

-- name: ListProjetos :many
SELECT id, nome, criado_em, deletado_em, atualizado_em FROM projetos
WHERE deletado_em IS NULL
ORDER BY nome;

-- name: CreateProjeto :one
INSERT INTO projetos (nome)
VALUES ($1)
RETURNING id, nome, criado_em, deletado_em, atualizado_em;

-- name: UpdateProjeto :one
UPDATE projetos
SET nome = $2,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING id, nome, criado_em, deletado_em, atualizado_em;

-- name: DeleteProjeto :exec
UPDATE projetos
SET deletado_em = CURRENT_TIMESTAMP,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: UpdateProjetoDetalhes :exec
UPDATE projetos
SET detalhes = $2,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: GetTarefaSituacaoById :one
SELECT id, descricao, encerra_tarefa, cor, criado_em, atualizado_em FROM tarefas_situacoes
WHERE id = $1 limit 1;

-- name: ListTarefaSituacoes :many
SELECT id, descricao, encerra_tarefa, cor, criado_em, atualizado_em FROM tarefas_situacoes
ORDER BY descricao;

-- name: CreateTarefaSituacao :one
INSERT INTO tarefas_situacoes (descricao, encerra_tarefa, cor)
VALUES ($1, $2, $3)
RETURNING id, descricao, encerra_tarefa, cor, criado_em, atualizado_em;

-- name: UpdateTarefaSituacao :one
UPDATE tarefas_situacoes
SET descricao = $2,
    encerra_tarefa = $3,
    cor = $4,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING id, descricao, encerra_tarefa, cor, criado_em, atualizado_em;

-- name: DeleteTarefaSituacao :exec
DELETE FROM tarefas_situacoes WHERE id = $1;

-- name: GetTarefaTipoById :one
SELECT id, descricao, criado_em, atualizado_em FROM tarefas_tipo
WHERE id = $1 limit 1;

-- name: ListTarefaTipos :many
SELECT id, descricao, criado_em, atualizado_em FROM tarefas_tipo
ORDER BY descricao;

-- name: CreateTarefaTipo :one
INSERT INTO tarefas_tipo (descricao)
VALUES ($1)
RETURNING id, descricao, criado_em, atualizado_em;

-- name: UpdateTarefaTipo :one
UPDATE tarefas_tipo
SET descricao = $2,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING id, descricao, criado_em, atualizado_em;

-- name: DeleteTarefaTipo :exec
DELETE FROM tarefas_tipo WHERE id = $1;

-- name: GetMaxNumeroTarefaByAno :one
SELECT COALESCE(MAX(numero), 0) FROM tarefas WHERE ano = $1;

-- name: CreateTarefa :one
INSERT INTO tarefas (
    numero, ano, titulo, descricao, projeto_id,
    criado_por_id, responsavel_id, situacao_id, tipo_id,
    inicio_previsto, prazo, tarefa_pai_id, pesquisa,
    prioridade, complexidade
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, to_tsvector('portuguese', sqlc.arg(pesquisa)::text),
    COALESCE(sqlc.narg('prioridade')::text, 'media'), sqlc.narg('complexidade')::text)
RETURNING id, numero, ano, titulo, descricao, projeto_id, criado_por_id, responsavel_id, situacao_id, tipo_id, inicio_previsto, prazo, tarefa_pai_id, prioridade, complexidade, assumida_em, criado_em, atualizado_em, pesquisa;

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
  AND (sqlc.narg('tipo_id')::int IS NULL OR t.tipo_id = sqlc.narg('tipo_id'))
  AND (sqlc.narg('projeto_id')::int IS NULL OR t.projeto_id = sqlc.narg('projeto_id'))
  AND (
    sqlc.narg(busca)::text IS NULL
    OR t.pesquisa @@ websearch_to_tsquery('portuguese', sqlc.narg(busca)::text)
  )
  AND (sqlc.arg('incluir_encerradas')::bool = TRUE OR s.encerra_tarefa = FALSE)
ORDER BY t.atualizado_em DESC, t.id DESC;

-- name: UpdateTarefa :one
UPDATE tarefas
SET titulo = $2,
    descricao = $3,
    projeto_id = $4,
    responsavel_id = $5,
    situacao_id = $6,
    tipo_id = $7,
    inicio_previsto = $8,
    prazo = $9,
    tarefa_pai_id = $10,
    prioridade = COALESCE(sqlc.narg('prioridade')::text, prioridade),
    complexidade = COALESCE(sqlc.narg('complexidade')::text, complexidade),
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING id, numero, ano, titulo, descricao, projeto_id, criado_por_id, responsavel_id, situacao_id, tipo_id, inicio_previsto, prazo, tarefa_pai_id, prioridade, complexidade, assumida_em, criado_em, atualizado_em;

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

-- name: GetTarefaAtualDoUsuario :one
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
ORDER BY t.assumida_em DESC NULLS LAST, t.id DESC
LIMIT 1;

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

-- name: UpdateSituacaoTarefa :exec
UPDATE tarefas
SET situacao_id = $2,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: DeleteTarefa :exec
DELETE FROM tarefas WHERE id = $1;

-- name: CountTarefasBySituacao :many
SELECT s.id, s.descricao, s.encerra_tarefa, s.cor, COUNT(t.id) AS total
FROM tarefas_situacoes s
LEFT JOIN tarefas t ON t.situacao_id = s.id
GROUP BY s.id, s.descricao, s.encerra_tarefa, s.cor
ORDER BY s.descricao;

-- name: CountTarefasByTipo :many
SELECT tp.id, tp.descricao, COUNT(t.id) AS total
FROM tarefas_tipo tp
LEFT JOIN tarefas t ON t.tipo_id = tp.id
GROUP BY tp.id, tp.descricao
ORDER BY tp.descricao;

-- name: CountTarefasResponsavel :many
SELECT u.id, u.nome, COUNT(t.id) AS total
FROM usuarios u
LEFT JOIN tarefas t ON t.responsavel_id = u.id
GROUP BY u.id, u.nome
ORDER BY u.nome;

-- name: CreateTarefaHistorico :one
INSERT INTO tarefas_historico (tarefa_id, campo, valor_anterior, valor_novo, criado_por_id, motivo)
VALUES ($1, $2, $3, $4, $5, sqlc.narg('motivo')::text)
RETURNING id, tarefa_id, campo, valor_anterior, valor_novo, criado_por_id, criado_em, atualizado_em, motivo;

-- name: ListTarefaHistoricoByTarefa :many
SELECT h.id, h.tarefa_id, h.campo, h.valor_anterior, h.valor_novo, h.criado_por_id, h.criado_em, h.atualizado_em, h.motivo,
       u.nome AS criado_por_nome
FROM tarefas_historico h
JOIN usuarios u ON u.id = h.criado_por_id
WHERE h.tarefa_id = $1
ORDER BY h.criado_em DESC;

-- name: CreateTarefaAnexo :one
INSERT INTO tarefas_anexos (tarefa_id, uuid, nome, local, tamanho)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, tarefa_id, uuid, nome, local, tamanho,criado_em, atualizado_em;

-- name: ListTarefaAnexosByTarefa :many
SELECT id, tarefa_id, uuid, nome, local, tamanho,criado_em, atualizado_em FROM tarefas_anexos
WHERE tarefa_id = $1
ORDER BY criado_em DESC;

-- name: GetTarefaAnexoById :one
SELECT id, tarefa_id, uuid, nome, local, tamanho,criado_em, atualizado_em FROM tarefas_anexos
WHERE id = $1 limit 1;

-- name: DeleteTarefaAnexo :exec
DELETE FROM tarefas_anexos WHERE id = $1;

-- name: ListTarefasMovimentadasNoPeriodo :many
SELECT DISTINCT t.id, t.numero, t.ano, t.titulo, t.descricao, t.projeto_id,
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
JOIN tarefas_historico h ON h.tarefa_id = t.id
WHERE h.criado_em BETWEEN sqlc.arg(data_inicio) AND sqlc.arg(data_fim)
  AND (sqlc.arg(responsavel_id) = 0 OR t.responsavel_id = sqlc.arg(responsavel_id))
ORDER BY t.atualizado_em DESC;

-- name: ListSubtarefasByTarefaPai :many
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
WHERE t.tarefa_pai_id = sqlc.arg(tarefa_pai_id)
ORDER BY t.atualizado_em DESC, t.id DESC;

-- name: CountProjetosCriadosNoPeriodo :one
SELECT COUNT(*) AS total
FROM projetos
WHERE deletado_em IS NULL
  AND criado_em BETWEEN sqlc.arg(data_inicio) AND sqlc.arg(data_fim);

-- name: CountTarefasAbertasNoPeriodo :one
SELECT COUNT(*) AS total
FROM tarefas t
JOIN tarefas_situacoes s ON s.id = t.situacao_id
WHERE t.criado_em BETWEEN sqlc.arg(data_inicio) AND sqlc.arg(data_fim)
  AND s.encerra_tarefa = false;

-- name: CountTarefasEncerradasNoPeriodo :one
SELECT COUNT(*) AS total
FROM tarefas t
JOIN tarefas_situacoes s ON s.id = t.situacao_id
WHERE t.atualizado_em BETWEEN sqlc.arg(data_inicio) AND sqlc.arg(data_fim)
  AND s.encerra_tarefa = true;

-- name: DeleteProjetoDetalhesChunksByProjeto :exec
DELETE FROM projetos_detalhes_chunks WHERE projeto_id = $1;

-- name: CreateProjetoDetalhesChunk :one
INSERT INTO projetos_detalhes_chunks (
    projeto_id, content, header_path, ordem, pesquisa
)
VALUES (
    $1, $2, $3, $4,
    to_tsvector('portuguese', $2 || ' ' || COALESCE($3, ''))
)
RETURNING id, projeto_id, content, header_path, ordem, pesquisa, criado_em, atualizado_em;

-- name: BulkCreateProjetoDetalhesChunks :copyfrom
INSERT INTO projetos_detalhes_chunks (
    projeto_id, content, header_path, ordem
)
VALUES ($1, $2, $3, $4);

-- name: UpdateProjetoDetalhesChunksPesquisa :exec
UPDATE projetos_detalhes_chunks
SET pesquisa = to_tsvector('portuguese', content || ' ' || COALESCE(header_path, '')),
    atualizado_em = CURRENT_TIMESTAMP
WHERE projeto_id = $1;

-- name: SearchProjetoDetalhesChunks :many
-- TODO: medida provisoria - converte espacos em operadores OR para buscar por qualquer termo.
-- Reavaliar quando o parser de prompt for aprimorado.
SELECT
    id, projeto_id, content, header_path, ordem, pesquisa, criado_em, atualizado_em,
    ts_rank_cd(pesquisa, to_tsquery('portuguese', regexp_replace(sqlc.arg(prompt)::text, '\s+', ' | ', 'g'))) AS rank
FROM projetos_detalhes_chunks
WHERE pesquisa @@ to_tsquery('portuguese', regexp_replace(sqlc.arg(prompt)::text, '\s+', ' | ', 'g'))
  AND projeto_id = sqlc.arg(projeto_id)
ORDER BY rank DESC
LIMIT sqlc.arg(limite);

-- name: ListProjetoDetalhesChunksByProjeto :many
SELECT id, projeto_id, content, header_path, ordem, pesquisa, criado_em, atualizado_em
FROM projetos_detalhes_chunks
WHERE projeto_id = $1
ORDER BY ordem;

-- name: GetProjetoDetalhesChunkById :one
SELECT id, projeto_id, content, header_path, ordem, pesquisa, criado_em, atualizado_em
FROM projetos_detalhes_chunks
WHERE id = $1;
