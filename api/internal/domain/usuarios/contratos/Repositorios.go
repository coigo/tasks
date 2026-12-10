package contratos

import "context"

type UsuarioRepositorio interface {
	CreateUsuario(ctx context.Context, arg DadosCriarUsuario) (UsuarioCriado, error)
	GetUsuarioById(ctx context.Context, id int32) (UsuarioConsultado, error)
	GetUsuarioByUsuario(ctx context.Context, usuario string) (UsuarioPorLogin, error)
	ListUsuarios(ctx context.Context) ([]UsuarioListado, error)
	UpdateUsuario(ctx context.Context, arg DadosAtualizarUsuario) (UsuarioAtualizado, error)
	DeleteUsuario(ctx context.Context, id int32) error
	UpdateUsuarioNotificacoes(ctx context.Context, arg DadosAtualizarUsuarioNotificacoes) error
	ListNotificacoes(ctx context.Context, id int32) ([]byte, error)
}
