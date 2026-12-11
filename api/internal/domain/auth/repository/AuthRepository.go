package repository

import (
	"context"
	_ "embed"

	"tasks/internal/database"
	"tasks/internal/domain/auth/model"
)

//go:embed queries.sql
var consultasSQL string

type Repositorio struct {
	consultas database.Consultas
}

var (
	_ model.UsuarioRepositorio = (*Repositorio)(nil)
)

func New(banco database.Banco) (*Repositorio, error) {
	consultas, err := database.NewConsultas(banco, consultasSQL, model.ErrNaoEncontrado)
	if err != nil {
		return nil, err
	}
	return &Repositorio{consultas: consultas}, nil
}

func (r *Repositorio) GetUsuarioByUsuario(ctx context.Context, usuario string) (model.Usuario, error) {
	return database.Buscar[model.Usuario](r.consultas, ctx, "GetUsuarioByUsuario", usuario)
}

func (r *Repositorio) GetUsuarioById(ctx context.Context, id int32) (model.Usuario, error) {
	return database.Buscar[model.Usuario](r.consultas, ctx, "GetUsuarioById", id)
}
