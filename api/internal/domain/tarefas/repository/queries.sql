-- consulta: GetTarefaSituacaoById
SELECT id, descricao, encerra_tarefa, cor, criado_em, atualizado_em FROM tarefas_situacoes
WHERE id = $1 limit 1;

-- consulta: ListTarefaSituacoes
SELECT id, descricao, encerra_tarefa, cor, criado_em, atualizado_em FROM tarefas_situacoes
ORDER BY descricao;

-- consulta: CreateTarefaSituacao
INSERT INTO tarefas_situacoes (descricao, encerra_tarefa, cor)
VALUES (:descricao, :encerra_tarefa, :cor)
RETURNING id, descricao, encerra_tarefa, cor, criado_em, atualizado_em;

-- consulta: UpdateTarefaSituacao
UPDATE tarefas_situacoes
SET descricao = :descricao,
    encerra_tarefa = :encerra_tarefa,
    cor = :cor,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = :id
RETURNING id, descricao, encerra_tarefa, cor, criado_em, atualizado_em;

-- consulta: DeleteTarefaSituacao
DELETE FROM tarefas_situacoes WHERE id = $1;

-- consulta: GetTarefaTipoById
SELECT id, descricao, criado_em, atualizado_em FROM tarefas_tipo
WHERE id = $1 limit 1;

-- consulta: ListTarefaTipos
SELECT id, descricao, criado_em, atualizado_em FROM tarefas_tipo
ORDER BY descricao;

-- consulta: CreateTarefaTipo
INSERT INTO tarefas_tipo (descricao)
VALUES ($1)
RETURNING id, descricao, criado_em, atualizado_em;

-- consulta: UpdateTarefaTipo
UPDATE tarefas_tipo
SET descricao = :descricao,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = :id
RETURNING id, descricao, criado_em, atualizado_em;

-- consulta: DeleteTarefaTipo
DELETE FROM tarefas_tipo WHERE id = $1;

-- consulta: GetMaxNumeroTarefaByAno
SELECT COALESCE(MAX(numero), 0) FROM tarefas WHERE ano = $1;

-- consulta: CreateTarefa
INSERT INTO tarefas (
    numero, ano, titulo, descricao, projeto_id,
    criado_por_id, responsavel_id, situacao_id, tipo_id,
    inicio_previsto, prazo, tarefa_pai_id, pesquisa,
    prioridade, complexidade
)
VALUES (:numero, :ano, :titulo, :descricao, :projeto_id, :criado_por_id, :responsavel_id, :situacao_id, :tipo_id, :inicio_previsto, :prazo, :tarefa_pai_id, to_tsvector('portuguese', CAST(:pesquisa AS text)),
    COALESCE(CAST(:prioridade AS text), 'media'), CAST(:complexidade AS text))
RETURNING id, numero, ano, titulo, descricao, projeto_id, criado_por_id, responsavel_id, situacao_id, tipo_id, inicio_previsto, prazo, tarefa_pai_id, prioridade, complexidade, assumida_em, criado_em, atualizado_em, pesquisa;

-- consulta: GetTarefaById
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

-- consulta: ListarTarefas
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
WHERE (CAST(:responsavel_id AS int) = 0 OR t.responsavel_id = :responsavel_id)
  AND (CAST(:situacao_id AS int) = 0 OR t.situacao_id = :situacao_id)
  AND (CAST(:tipo_id AS int) = 0 OR t.tipo_id = :tipo_id)
  AND (CAST(:projeto_id AS int) = 0 OR t.projeto_id = :projeto_id)
  AND (
    CAST(:busca AS text) = ''
    OR t.pesquisa @@ websearch_to_tsquery('portuguese', CAST(:busca AS text))
  )
  AND (CAST(:incluir_encerradas AS bool) OR s.encerra_tarefa = FALSE)
ORDER BY t.atualizado_em DESC, t.id DESC;

-- consulta: UpdateTarefa
UPDATE tarefas
SET titulo = :titulo,
    descricao = :descricao,
    projeto_id = :projeto_id,
    responsavel_id = :responsavel_id,
    situacao_id = :situacao_id,
    tipo_id = :tipo_id,
    inicio_previsto = :inicio_previsto,
    prazo = :prazo,
    tarefa_pai_id = :tarefa_pai_id,
    prioridade = COALESCE(CAST(:prioridade AS text), prioridade),
    complexidade = COALESCE(CAST(:complexidade AS text), complexidade),
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = :id
RETURNING id, numero, ano, titulo, descricao, projeto_id, criado_por_id, responsavel_id, situacao_id, tipo_id, inicio_previsto, prazo, tarefa_pai_id, prioridade, complexidade, assumida_em, criado_em, atualizado_em;

-- consulta: AtualizarTarefaAgente
UPDATE tarefas t
SET titulo = COALESCE(CAST(:titulo AS text), t.titulo),
    descricao = COALESCE(CAST(:descricao AS text), t.descricao),
    prioridade = COALESCE(CAST(:prioridade AS text), t.prioridade),
    complexidade = COALESCE(CAST(:complexidade AS text), t.complexidade),
    pesquisa = to_tsvector('portuguese', concat_ws(' ', p.nome, s.descricao,
        COALESCE(CAST(:titulo AS text), t.titulo),
        regexp_replace(COALESCE(CAST(:descricao AS text), t.descricao, ''), '<[^>]*>', ' ', 'g'))),
    atualizado_em = CURRENT_TIMESTAMP
FROM projetos p, tarefas_situacoes s
WHERE t.id = :id AND (t.responsavel_id IS NULL OR t.responsavel_id = :usuario_id)
  AND p.id = t.projeto_id AND s.id = t.situacao_id
RETURNING t.id, t.numero, t.ano, t.titulo, t.descricao, t.projeto_id, t.criado_por_id,
          t.responsavel_id, t.situacao_id, t.tipo_id, t.inicio_previsto, t.prazo,
          t.tarefa_pai_id, t.prioridade, t.complexidade, t.assumida_em, t.criado_em, t.atualizado_em;

-- consulta: UpdateSituacaoTarefa
UPDATE tarefas
SET situacao_id = :situacao_id,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = :id;

-- consulta: DeleteTarefa
DELETE FROM tarefas WHERE id = $1;

-- consulta: CountTarefasBySituacao
SELECT s.id, s.descricao, s.encerra_tarefa, s.cor, COUNT(t.id) AS total
FROM tarefas_situacoes s
LEFT JOIN tarefas t ON t.situacao_id = s.id
GROUP BY s.id, s.descricao, s.encerra_tarefa, s.cor
ORDER BY s.descricao;

-- consulta: CountTarefasByTipo
SELECT tp.id, tp.descricao, COUNT(t.id) AS total
FROM tarefas_tipo tp
LEFT JOIN tarefas t ON t.tipo_id = tp.id
GROUP BY tp.id, tp.descricao
ORDER BY tp.descricao;

-- consulta: CountTarefasResponsavel
SELECT u.id, u.nome, COUNT(t.id) AS total
FROM usuarios u
LEFT JOIN tarefas t ON t.responsavel_id = u.id
GROUP BY u.id, u.nome
ORDER BY u.nome;

-- consulta: CreateTarefaHistorico
INSERT INTO tarefas_historico (tarefa_id, campo, valor_anterior, valor_novo, criado_por_id, motivo)
VALUES (:tarefa_id, :campo, :valor_anterior, :valor_novo, :criado_por_id, CAST(:motivo AS text))
RETURNING id, tarefa_id, campo, valor_anterior, valor_novo, criado_por_id, criado_em, atualizado_em, motivo;

-- consulta: ListTarefaHistoricoByTarefa
SELECT h.id, h.tarefa_id, h.campo, h.valor_anterior, h.valor_novo, h.criado_por_id, h.criado_em, h.atualizado_em, h.motivo,
       u.nome AS criado_por_nome
FROM tarefas_historico h
JOIN usuarios u ON u.id = h.criado_por_id
WHERE h.tarefa_id = $1
ORDER BY h.criado_em DESC;

-- consulta: CreateTarefaAnexo
INSERT INTO tarefas_anexos (tarefa_id, uuid, nome, local, tamanho)
VALUES (:tarefa_id, :uuid, :nome, :local, :tamanho)
RETURNING id, tarefa_id, uuid, nome, local, tamanho,criado_em, atualizado_em;

-- consulta: ListTarefaAnexosByTarefa
SELECT id, tarefa_id, uuid, nome, local, tamanho,criado_em, atualizado_em FROM tarefas_anexos
WHERE tarefa_id = $1
ORDER BY criado_em DESC;

-- consulta: GetTarefaAnexoById
SELECT id, tarefa_id, uuid, nome, local, tamanho,criado_em, atualizado_em FROM tarefas_anexos
WHERE id = $1 limit 1;

-- consulta: DeleteTarefaAnexo
DELETE FROM tarefas_anexos WHERE id = $1;

-- consulta: ListTarefasMovimentadasNoPeriodo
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
WHERE h.criado_em BETWEEN :data_inicio AND :data_fim
  AND (:responsavel_id = 0 OR t.responsavel_id = :responsavel_id)
ORDER BY t.atualizado_em DESC;

-- consulta: ListSubtarefasByTarefaPai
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
WHERE t.tarefa_pai_id = $1
ORDER BY t.atualizado_em DESC, t.id DESC;

-- consulta: CountProjetosCriadosNoPeriodo
SELECT COUNT(*) AS total
FROM projetos
WHERE deletado_em IS NULL
  AND criado_em BETWEEN :data_inicio AND :data_fim;

-- consulta: CountTarefasAbertasNoPeriodo
SELECT COUNT(*) AS total
FROM tarefas t
JOIN tarefas_situacoes s ON s.id = t.situacao_id
WHERE t.criado_em BETWEEN :data_inicio AND :data_fim
  AND s.encerra_tarefa = false;

-- consulta: CountTarefasEncerradasNoPeriodo
SELECT COUNT(*) AS total
FROM tarefas t
JOIN tarefas_situacoes s ON s.id = t.situacao_id
WHERE t.atualizado_em BETWEEN :data_inicio AND :data_fim
  AND s.encerra_tarefa = true;

-- consulta: GetProjetoById
SELECT id, nome, detalhes, criado_em, deletado_em, atualizado_em FROM projetos
WHERE id = $1 limit 1;

-- consulta: GetUsuarioById
SELECT id, nome, usuario, notificacoes, senha, criado_em, atualizado_em FROM usuarios
WHERE id = $1 limit 1;
