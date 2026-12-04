package repository

import (
	"context"
)

type IUsuarioRepository interface {
	GetUsuarioById(ctx context.Context, id int32) (GetUsuarioByIdRow, error)
	GetUsuarioByUsuario(ctx context.Context, usuario string) (GetUsuarioByUsuarioRow, error)
}

// Garante em tempo de compilação que o código gerado pelo sqlc implementa as interfaces do domínio.
var (
	_ IUsuarioRepository = (*Queries)(nil)
)
