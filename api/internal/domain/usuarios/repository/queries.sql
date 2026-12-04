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
