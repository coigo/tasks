package repository

import (
	"context"
)

type IUsuarioRepository interface {
	CreateUsuario(ctx context.Context, arg CreateUsuarioParams) (CreateUsuarioRow, error)
	GetUsuarioById(ctx context.Context, id int32) (GetUsuarioByIdRow, error)
	GetUsuarioByUsuario(ctx context.Context, usuario string) (GetUsuarioByUsuarioRow, error)
	ListUsuarios(ctx context.Context) ([]ListUsuariosRow, error)
	UpdateUsuario(ctx context.Context, arg UpdateUsuarioParams) (UpdateUsuarioRow, error)
	DeleteUsuario(ctx context.Context, id int32) error
	UpdateUsuarioNotificacoes(ctx context.Context, arg UpdateUsuarioNotificacoesParams) error
	ListNotificacoes(ctx context.Context, id int32) ([]byte, error)
}

// Garante em tempo de compilação que o código gerado pelo sqlc implementa as interfaces do domínio.
var (
	_ IUsuarioRepository = (*Queries)(nil)
)
