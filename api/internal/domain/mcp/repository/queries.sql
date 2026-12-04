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
