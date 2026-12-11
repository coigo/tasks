package model

import "context"

type UsuarioRepositorio interface {
	GetUsuarioById(ctx context.Context, id int32) (Usuario, error)
	GetUsuarioByUsuario(ctx context.Context, usuario string) (Usuario, error)
}
