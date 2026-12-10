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
VALUES (@Nome, @Usuario, @Senha)
RETURNING id, nome, usuario, criado_em, atualizado_em;

-- consulta: UpdateUsuario
UPDATE usuarios
SET nome = @Nome,
    usuario = @Usuario,
    senha = COALESCE(NULLIF(@Senha, ''), senha),
    atualizado_em = CURRENT_TIMESTAMP
WHERE id = @ID
RETURNING id, nome, usuario, criado_em, atualizado_em;

-- consulta: DeleteUsuario
DELETE FROM usuarios WHERE id = $1;

-- consulta: UpdateUsuarioNotificacoes
UPDATE usuarios
SET notificacoes = @Notificacoes
WHERE id = @ID;

-- consulta: ListNotificacoes
SELECT notificacoes
FROM usuarios
WHERE id = $1;
