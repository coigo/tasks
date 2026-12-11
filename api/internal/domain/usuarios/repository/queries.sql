-- consulta: GetUsuarioByUsuario
SELECT id, nome, usuario, senha, criado_em, atualizado_em FROM usuarios
WHERE usuario = $1 limit 1;

-- consulta: GetUsuarioById
SELECT id, nome, usuario, notificacoes, senha, criado_em, atualizado_em FROM usuarios
WHERE id = $1 limit 1;

-- consulta: ListUsuarios
SELECT id, nome, usuario, criado_em, atualizado_em FROM usuarios
ORDER BY nome;

-- consulta: CreateUsuario
INSERT INTO usuarios (nome, usuario, senha)
VALUES (:nome, :usuario, :senha)
RETURNING id, nome, usuario, criado_em, atualizado_em;

-- consulta: UpdateUsuario
UPDATE usuarios
SET nome = :nome,
    usuario = :usuario,
    senha = COALESCE(NULLIF(:senha, ''), senha),
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = :id
RETURNING id, nome, usuario, criado_em, atualizado_em;

-- consulta: DeleteUsuario
DELETE FROM usuarios WHERE id = $1;

-- consulta: UpdateUsuarioNotificacoes
UPDATE usuarios
SET notificacoes = :notificacoes
WHERE id = :id;

-- consulta: ListNotificacoes
SELECT notificacoes
FROM usuarios
WHERE id = $1;
