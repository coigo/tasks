-- consulta: GetFilaConfiguracao
SELECT id, situacao_em_andamento_id, situacao_disponivel_id, situacao_conclusao_id
FROM fila_configuracao
WHERE id = 1;

-- consulta: UpdateFilaConfiguracao
UPDATE fila_configuracao
SET situacao_em_andamento_id = @SituacaoEmAndamentoID,
    situacao_disponivel_id = @SituacaoDisponivelID,
    situacao_conclusao_id = @SituacaoConclusaoID
WHERE id = 1
RETURNING id, situacao_em_andamento_id, situacao_disponivel_id, situacao_conclusao_id;

-- consulta: ListFilaTarefas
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
WHERE (t.responsavel_id IS NULL OR t.responsavel_id = @UsuarioID::int)
  AND t.situacao_id = @SituacaoDisponivelID::int
  AND (@ProjetoID::int IS NULL OR t.projeto_id = @ProjetoID::int)
ORDER BY
  (CASE WHEN @OrdenarPor::text = 'prioridade' THEN
    CASE t.prioridade WHEN 'alta' THEN 3 WHEN 'media' THEN 2 ELSE 1 END
  END) DESC NULLS LAST,
  (CASE WHEN @OrdenarPor::text = 'projeto' THEN p.nome END) ASC NULLS LAST,
  t.criado_em ASC,
  t.id ASC;

-- consulta: ListFilaTarefasDeOutros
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
  AND t.responsavel_id <> @UsuarioID::int
  AND t.situacao_id = @SituacaoEmAndamentoID::int
  AND (@ProjetoID::int IS NULL OR t.projeto_id = @ProjetoID::int)
ORDER BY
  (CASE WHEN @OrdenarPor::text = 'prioridade' THEN
    CASE t.prioridade WHEN 'alta' THEN 3 WHEN 'media' THEN 2 ELSE 1 END
  END) DESC NULLS LAST,
  (CASE WHEN @OrdenarPor::text = 'projeto' THEN p.nome END) ASC NULLS LAST,
  t.criado_em ASC,
  t.id ASC;

-- consulta: ListTarefasAtuaisDoUsuario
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
WHERE t.responsavel_id = @UsuarioID::int
  AND t.situacao_id = @SituacaoEmAndamentoID::int
ORDER BY t.assumida_em ASC NULLS LAST, t.id ASC;

-- consulta: AssumirTarefa
UPDATE tarefas
SET responsavel_id = @UsuarioID::int,
    situacao_id = @SituacaoEmAndamentoID::int,
    assumida_em = CURRENT_TIMESTAMP,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = @ID
  AND (responsavel_id IS NULL OR responsavel_id = @UsuarioID::int)
  AND situacao_id = @SituacaoDisponivelID::int
RETURNING id, numero, ano, titulo, descricao, projeto_id, criado_por_id, responsavel_id, situacao_id, tipo_id, inicio_previsto, prazo, tarefa_pai_id, prioridade, complexidade, assumida_em, criado_em, atualizado_em;

-- consulta: DevolverTarefa
UPDATE tarefas
SET responsavel_id = NULL,
    situacao_id = @SituacaoDisponivelID::int,
    assumida_em = NULL,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = @ID
  AND responsavel_id = @UsuarioID::int
  AND situacao_id = @SituacaoEmAndamentoID::int
RETURNING id, numero, ano, titulo, descricao, projeto_id, criado_por_id, responsavel_id, situacao_id, tipo_id, inicio_previsto, prazo, tarefa_pai_id, prioridade, complexidade, assumida_em, criado_em, atualizado_em;

-- consulta: ConcluirTarefa
UPDATE tarefas
SET situacao_id = @SituacaoConclusaoID::int,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = @ID
  AND responsavel_id = @UsuarioID::int
  AND situacao_id = @SituacaoEmAndamentoID::int
RETURNING id, numero, ano, titulo, descricao, projeto_id, criado_por_id, responsavel_id, situacao_id, tipo_id, inicio_previsto, prazo, tarefa_pai_id, prioridade, complexidade, assumida_em, criado_em, atualizado_em;

-- consulta: ListHistoricoConclusoesHoje
SELECT t.id, t.titulo, t.projeto_id, p.nome AS projeto_nome, t.atualizado_em AS concluida_em
FROM tarefas t
JOIN projetos p ON p.id = t.projeto_id
WHERE t.responsavel_id = @UsuarioID::int
  AND t.situacao_id = @SituacaoConclusaoID::int
  AND t.atualizado_em >= CURRENT_DATE
  AND t.atualizado_em < CURRENT_DATE + INTERVAL '1 day'
ORDER BY t.atualizado_em DESC, t.id DESC;

-- consulta: CreateTarefaRapida
INSERT INTO tarefas (
    numero, ano, titulo, descricao, projeto_id,
    criado_por_id, responsavel_id, situacao_id, tipo_id,
    prioridade, complexidade, pesquisa
)
VALUES (
    @Numero, @Ano, @Titulo, @Descricao, @ProjetoID,
    @CriadoPorID, NULL, @SituacaoDisponivelID::int, @TipoID,
    COALESCE(@Prioridade::text, 'media'), @Complexidade::text,
    to_tsvector('portuguese', @Pesquisa::text)
)
RETURNING id, numero, ano, titulo, descricao, projeto_id, criado_por_id, responsavel_id, situacao_id, tipo_id, inicio_previsto, prazo, tarefa_pai_id, prioridade, complexidade, assumida_em, criado_em, atualizado_em;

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

-- consulta: GetMaxNumeroTarefaByAno
SELECT COALESCE(MAX(numero), 0) FROM tarefas WHERE ano = $1;

-- consulta: GetTarefaSituacaoById
SELECT id, descricao, encerra_tarefa, cor, criado_em, atualizado_em FROM tarefas_situacoes
WHERE id = $1 limit 1;

-- consulta: ListTarefaTipos
SELECT id, descricao, criado_em, atualizado_em FROM tarefas_tipo
ORDER BY descricao;

-- consulta: GetProjetoById
SELECT id, nome, detalhes, criado_em, deletado_em, atualizado_em FROM projetos
WHERE id = $1 limit 1;

-- consulta: GetUsuarioById
SELECT id, nome, usuario, notificacoes, senha, criado_em, atualizado_em FROM usuarios
WHERE id = $1 limit 1;
-- consulta: ListarTarefasAgente
SELECT t.id, t.numero, t.ano, t.titulo, t.prioridade, t.complexidade,
       t.projeto_id, p.nome AS projeto_nome, s.descricao AS situacao_descricao, t.responsavel_id
FROM tarefas t
JOIN projetos p ON p.id = t.projeto_id
JOIN tarefas_situacoes s ON s.id = t.situacao_id
WHERE (@SituacaoID::int IS NULL OR (t.situacao_id = @SituacaoID AND t.responsavel_id IS NULL))
  AND (@ResponsavelID::int IS NULL OR t.responsavel_id = @ResponsavelID)
  AND (@ProjetoID::int IS NULL OR t.projeto_id = @ProjetoID)
  AND (@Busca::text = '' OR t.pesquisa @@ websearch_to_tsquery('portuguese', @Busca::text))
  AND s.encerra_tarefa = FALSE
ORDER BY CASE t.prioridade WHEN 'alta' THEN 3 WHEN 'media' THEN 2 ELSE 1 END DESC,
         t.criado_em ASC, t.id ASC
LIMIT @Limite::int;
