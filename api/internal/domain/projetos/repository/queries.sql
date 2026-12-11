-- consulta: GetProjetoById
SELECT id, nome, detalhes, criado_em, deletado_em, atualizado_em FROM projetos
WHERE id = $1 limit 1;

-- consulta: ListProjetos
SELECT id, nome, criado_em, deletado_em, atualizado_em FROM projetos
WHERE deletado_em IS NULL
ORDER BY nome;

-- consulta: CreateProjeto
INSERT INTO projetos (nome)
VALUES ($1)
RETURNING id, nome, criado_em, deletado_em, atualizado_em;

-- consulta: UpdateProjeto
UPDATE projetos
SET nome = :nome,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = :id
RETURNING id, nome, criado_em, deletado_em, atualizado_em;

-- consulta: DeleteProjeto
UPDATE projetos
SET deletado_em = CURRENT_TIMESTAMP,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = $1;

-- consulta: UpdateProjetoDetalhes
UPDATE projetos
SET detalhes = :detalhes,
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = :id;

-- consulta: DeleteProjetoDetalhesChunksByProjeto
DELETE FROM projetos_detalhes_chunks WHERE projeto_id = $1;

-- consulta: CreateProjetoDetalhesChunk
INSERT INTO projetos_detalhes_chunks (
    projeto_id, content, header_path, ordem, pesquisa
)
VALUES (
    :projeto_id, :content, :header_path, :ordem,
    to_tsvector('portuguese', :content || ' ' || COALESCE(:header_path, ''))
)
RETURNING id, projeto_id, content, header_path, ordem, pesquisa, criado_em, atualizado_em;

-- consulta: BulkCreateProjetoDetalhesChunks
COPY projetos_detalhes_chunks (projeto_id, content, header_path, ordem) FROM STDIN;

-- consulta: UpdateProjetoDetalhesChunksPesquisa
UPDATE projetos_detalhes_chunks
SET pesquisa = to_tsvector('portuguese', content || ' ' || COALESCE(header_path, '')),
    atualizado_em = CURRENT_TIMESTAMP
WHERE projeto_id = $1;

-- consulta: SearchProjetoDetalhesChunks
-- TODO, medida provisoria - converte espacos em operadores OR para buscar por qualquer termo.
-- Reavaliar quando o parser de prompt for aprimorado.
SELECT
    id, projeto_id, content, header_path, ordem, pesquisa, criado_em, atualizado_em,
    ts_rank_cd(pesquisa, to_tsquery('portuguese', regexp_replace(CAST(:prompt AS text), '\s+', ' | ', 'g'))) AS rank
FROM projetos_detalhes_chunks
WHERE pesquisa @@ to_tsquery('portuguese', regexp_replace(CAST(:prompt AS text), '\s+', ' | ', 'g'))
  AND projeto_id = :projeto_id
ORDER BY rank DESC
LIMIT :limite;

-- consulta: ListProjetoDetalhesChunksByProjeto
SELECT id, projeto_id, content, header_path, ordem, pesquisa, criado_em, atualizado_em
FROM projetos_detalhes_chunks
WHERE projeto_id = $1
ORDER BY ordem;

-- consulta: GetProjetoDetalhesChunkById
SELECT id, projeto_id, content, header_path, ordem, pesquisa, criado_em, atualizado_em
FROM projetos_detalhes_chunks
WHERE id = $1;
