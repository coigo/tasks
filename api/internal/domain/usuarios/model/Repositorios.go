package model

import "context"

type UsuarioRepositorio interface {
	CreateUsuario(ctx context.Context, arg DadosCriarUsuario) (Usuario, error)
	GetUsuarioById(ctx context.Context, id int32) (Usuario, error)
	GetUsuarioByUsuario(ctx context.Context, usuario string) (Usuario, error)
	ListUsuarios(ctx context.Context) ([]Usuario, error)
	UpdateUsuario(ctx context.Context, arg DadosAtualizarUsuario) (Usuario, error)
	DeleteUsuario(ctx context.Context, id int32) error
	UpdateUsuarioNotificacoes(ctx context.Context, arg DadosAtualizarUsuarioNotificacoes) error
	ListNotificacoes(ctx context.Context, id int32) ([]byte, error)
}
