-- name: GetUsuarioByUsuario :one
SELECT id, nome, usuario, senha, criado_em, atualizado_em FROM usuarios
WHERE usuario = $1 limit 1;

-- name: GetUsuarioById :one
SELECT id, nome, usuario, notificacoes, senha, criado_em, atualizado_em FROM usuarios
WHERE id = $1 limit 1;
