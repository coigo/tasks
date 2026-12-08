-- Queries do agente (tools MCP): só o que ele precisa para escolher, criar, executar e concluir tarefas.
-- Cada escrita é um único statement; guardas de concorrência ficam no WHERE.

-- name: ListProjetos :many
-- Necessário para o agente descobrir o projeto_id ao criar uma tarefa.
SELECT id, nome
FROM projetos
WHERE deletado_em IS NULL
ORDER BY nome;

-- name: ListTarefas :many
-- Lista compacta (sem descrição). Sem situacao_id, exclui tarefas encerradas.
-- Ordem: prioridade (alta primeiro), mais antiga primeiro.
SELECT t.id, t.numero, t.ano, t.titulo,
       t.prioridade, t.complexidade,
       t.projeto_id, p.nome AS projeto_nome,
       s.descricao AS situacao_descricao,
       t.responsavel_id
FROM tarefas t
JOIN projetos p ON p.id = t.projeto_id
JOIN tarefas_situacoes s ON s.id = t.situacao_id
WHERE (sqlc.narg('projeto_id')::int IS NULL OR t.projeto_id = sqlc.narg('projeto_id')::int)
  AND (sqlc.narg('responsavel_id')::int IS NULL OR t.responsavel_id = sqlc.narg('responsavel_id')::int)
  AND (
    CASE WHEN sqlc.narg('situacao_id')::int IS NULL
      THEN s.encerra_tarefa = FALSE
      ELSE t.situacao_id = sqlc.narg('situacao_id')::int
    END
  )
  AND (
    sqlc.narg('busca')::text IS NULL
    OR t.pesquisa @@ websearch_to_tsquery('portuguese', sqlc.narg('busca')::text)
  )
ORDER BY
  CASE t.prioridade WHEN 'alta' THEN 3 WHEN 'media' THEN 2 ELSE 1 END DESC,
  t.criado_em ASC,
  t.id ASC
LIMIT sqlc.arg('limite')::int;

-- name: GetTarefaById :one
-- Tarefa completa para execução, com o contexto do projeto (projetos.detalhes).
SELECT t.id, t.numero, t.ano, t.titulo, t.descricao,
       t.prioridade, t.complexidade, t.prazo,
       t.projeto_id, p.nome AS projeto_nome, p.detalhes AS projeto_detalhes,
       s.descricao AS situacao_descricao,
       s.encerra_tarefa AS situacao_encerra_tarefa,
       t.responsavel_id
FROM tarefas t
JOIN projetos p ON p.id = t.projeto_id
JOIN tarefas_situacoes s ON s.id = t.situacao_id
WHERE t.id = $1
LIMIT 1;

-- name: GetFilaConfiguracao :one
-- Situações usadas pela fila (disponível, em andamento, concluída). Podem estar nulas se não configuradas.
SELECT situacao_em_andamento_id, situacao_disponivel_id, situacao_conclusao_id
FROM fila_configuracao
WHERE id = 1;

-- name: GetTipoPadrao :one
-- tipo_id é NOT NULL e o agente não escolhe tipo: usa o primeiro cadastrado.
SELECT id FROM tarefas_tipo ORDER BY id LIMIT 1;

-- name: CriarTarefa :one
-- Cria tarefa sem responsável na situação disponível. Número, ano e pesquisa são calculados aqui.
-- Retorna nenhuma linha se o projeto não existe (ou foi deletado) ou a situação não existe.
INSERT INTO tarefas (
    numero, ano, titulo, descricao, projeto_id,
    criado_por_id, responsavel_id, situacao_id, tipo_id,
    prioridade, complexidade, pesquisa
)
SELECT
    (SELECT COALESCE(MAX(numero), 0) + 1 FROM tarefas WHERE ano = EXTRACT(YEAR FROM CURRENT_DATE)::int),
    EXTRACT(YEAR FROM CURRENT_DATE)::int,
    sqlc.arg('titulo')::text,
    sqlc.narg('descricao')::text,
    p.id,
    sqlc.arg('criado_por_id')::int,
    NULL,
    s.id,
    sqlc.arg('tipo_id')::int,
    COALESCE(sqlc.narg('prioridade')::text, 'media'),
    sqlc.narg('complexidade')::text,
    to_tsvector('portuguese', concat_ws(' ',
        p.nome, s.descricao, sqlc.arg('titulo')::text,
        regexp_replace(COALESCE(sqlc.narg('descricao')::text, ''), '<[^>]*>', ' ', 'g')))
FROM projetos p, tarefas_situacoes s
WHERE p.id = sqlc.arg('projeto_id')::int
  AND p.deletado_em IS NULL
  AND s.id = sqlc.arg('situacao_disponivel_id')::int
RETURNING id, numero, ano, titulo, descricao, prioridade, complexidade, projeto_id, situacao_id, responsavel_id;

-- name: AtualizarTarefa :one
-- Atualização parcial (campos nulos mantêm o valor atual) e só em tarefa livre ou do próprio usuário.
-- Reindexa o campo de pesquisa. Sem linhas: tarefa inexistente ou de outro responsável.
UPDATE tarefas t
SET titulo = COALESCE(sqlc.narg('titulo')::text, t.titulo),
    descricao = COALESCE(sqlc.narg('descricao')::text, t.descricao),
    prioridade = COALESCE(sqlc.narg('prioridade')::text, t.prioridade),
    complexidade = COALESCE(sqlc.narg('complexidade')::text, t.complexidade),
    atualizado_em = CURRENT_TIMESTAMP,
    pesquisa = to_tsvector('portuguese', concat_ws(' ',
        p.nome, s.descricao,
        COALESCE(sqlc.narg('titulo')::text, t.titulo),
        regexp_replace(COALESCE(sqlc.narg('descricao')::text, t.descricao, ''), '<[^>]*>', ' ', 'g')))
FROM projetos p, tarefas_situacoes s
WHERE t.id = sqlc.arg('id')::int
  AND p.id = t.projeto_id
  AND s.id = t.situacao_id
  AND (t.responsavel_id IS NULL OR t.responsavel_id = sqlc.arg('usuario_id')::int)
RETURNING t.id, t.numero, t.ano, t.titulo, t.descricao, t.prioridade, t.complexidade, t.projeto_id, t.situacao_id, t.responsavel_id;

-- name: AssumirTarefa :one
-- Atômico: só assume se estiver disponível e sem outro responsável. Registra a mudança no histórico.
-- Sem linhas: tarefa inexistente, já assumida por outro ou fora da situação disponível.
WITH atualizada AS (
    UPDATE tarefas
    SET responsavel_id = sqlc.arg('usuario_id')::int,
        situacao_id = sqlc.arg('situacao_em_andamento_id')::int,
        assumida_em = CURRENT_TIMESTAMP,
        atualizado_em = CURRENT_TIMESTAMP
    WHERE id = sqlc.arg('id')::int
      AND (responsavel_id IS NULL OR responsavel_id = sqlc.arg('usuario_id')::int)
      AND situacao_id = sqlc.arg('situacao_disponivel_id')::int
    RETURNING id, numero, ano, titulo, descricao, prioridade, complexidade, projeto_id, situacao_id, responsavel_id
), historico AS (
    INSERT INTO tarefas_historico (tarefa_id, campo, valor_anterior, valor_novo, criado_por_id)
    SELECT a.id, 'situacao',
           (SELECT descricao FROM tarefas_situacoes WHERE id = sqlc.arg('situacao_disponivel_id')::int),
           (SELECT descricao FROM tarefas_situacoes WHERE id = sqlc.arg('situacao_em_andamento_id')::int),
           sqlc.arg('usuario_id')::int
    FROM atualizada a
)
SELECT id, numero, ano, titulo, descricao, prioridade, complexidade, projeto_id, situacao_id, responsavel_id
FROM atualizada;

-- name: ConcluirTarefa :one
-- Atômico: só conclui tarefa em andamento do próprio usuário. O resumo (opcional) vai no motivo do histórico.
-- Sem linhas: tarefa inexistente, de outro responsável ou fora de andamento.
WITH atualizada AS (
    UPDATE tarefas
    SET situacao_id = sqlc.arg('situacao_conclusao_id')::int,
        atualizado_em = CURRENT_TIMESTAMP
    WHERE id = sqlc.arg('id')::int
      AND responsavel_id = sqlc.arg('usuario_id')::int
      AND situacao_id = sqlc.arg('situacao_em_andamento_id')::int
    RETURNING id, numero, ano, titulo, descricao, prioridade, complexidade, projeto_id, situacao_id, responsavel_id
), historico AS (
    INSERT INTO tarefas_historico (tarefa_id, campo, valor_anterior, valor_novo, criado_por_id, motivo)
    SELECT a.id, 'situacao',
           (SELECT descricao FROM tarefas_situacoes WHERE id = sqlc.arg('situacao_em_andamento_id')::int),
           (SELECT descricao FROM tarefas_situacoes WHERE id = sqlc.arg('situacao_conclusao_id')::int),
           sqlc.arg('usuario_id')::int,
           sqlc.narg('resumo')::text
    FROM atualizada a
)
SELECT id, numero, ano, titulo, descricao, prioridade, complexidade, projeto_id, situacao_id, responsavel_id
FROM atualizada;

-- name: DevolverTarefa :one
-- Atômico: só devolve tarefa em andamento do próprio usuário. O motivo (opcional) vai no histórico.
-- Sem linhas: tarefa inexistente, de outro responsável ou fora de andamento.
WITH atualizada AS (
    UPDATE tarefas
    SET responsavel_id = NULL,
        situacao_id = sqlc.arg('situacao_disponivel_id')::int,
        assumida_em = NULL,
        atualizado_em = CURRENT_TIMESTAMP
    WHERE id = sqlc.arg('id')::int
      AND responsavel_id = sqlc.arg('usuario_id')::int
      AND situacao_id = sqlc.arg('situacao_em_andamento_id')::int
    RETURNING id, numero, ano, titulo, descricao, prioridade, complexidade, projeto_id, situacao_id, responsavel_id
), historico AS (
    INSERT INTO tarefas_historico (tarefa_id, campo, valor_anterior, valor_novo, criado_por_id, motivo)
    SELECT a.id, 'situacao',
           (SELECT descricao FROM tarefas_situacoes WHERE id = sqlc.arg('situacao_em_andamento_id')::int),
           (SELECT descricao FROM tarefas_situacoes WHERE id = sqlc.arg('situacao_disponivel_id')::int),
           sqlc.arg('usuario_id')::int,
           sqlc.narg('motivo')::text
    FROM atualizada a
)
SELECT id, numero, ano, titulo, descricao, prioridade, complexidade, projeto_id, situacao_id, responsavel_id
FROM atualizada;
