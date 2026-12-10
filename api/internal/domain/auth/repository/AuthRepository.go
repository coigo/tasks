package repository

import (
	"context"
	_ "embed"

	"tasks/internal/database"
	"tasks/internal/domain/auth/contratos"

	"github.com/jackc/pgx/v5"
)

//go:embed queries.sql
var consultasSQL string

type Repositorio struct {
	consultas database.Consultas
}

var (
	_ contratos.UsuarioRepositorio = (*Repositorio)(nil)
)

func New(banco database.Banco) (*Repositorio, error) {
	consultas, err := database.NewConsultas(banco, consultasSQL, contratos.ErrNaoEncontrado)
	if err != nil {
		return nil, err
	}
	return &Repositorio{consultas: consultas}, nil
}

func (r *Repositorio) GetUsuarioByUsuario(ctx context.Context, usuario string) (contratos.CredenciaisUsuario, error) {
	return database.Buscar(r.consultas, ctx, "GetUsuarioByUsuario", pgx.RowToStructByPos[contratos.CredenciaisUsuario], usuario)
}

func (r *Repositorio) GetUsuarioById(ctx context.Context, id int32) (contratos.UsuarioAutenticado, error) {
	return database.Buscar(r.consultas, ctx, "GetUsuarioById", pgx.RowToStructByPos[contratos.UsuarioAutenticado], id)
}
