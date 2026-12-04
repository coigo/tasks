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
