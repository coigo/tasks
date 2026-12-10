package contratos

import "context"

type UsuarioRepositorio interface {
	GetUsuarioById(ctx context.Context, id int32) (UsuarioAutenticado, error)
	GetUsuarioByUsuario(ctx context.Context, usuario string) (CredenciaisUsuario, error)
}
