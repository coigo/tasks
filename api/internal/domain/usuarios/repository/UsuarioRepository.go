package repository

import (
	"context"
	_ "embed"

	"tasks/internal/database"
	"tasks/internal/domain/usuarios/model"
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

func (r *Repositorio) ListUsuarios(ctx context.Context) ([]model.Usuario, error) {
	return database.Listar[model.Usuario](r.consultas, ctx, "ListUsuarios")
}

func (r *Repositorio) CreateUsuario(ctx context.Context, arg model.DadosCriarUsuario) (model.Usuario, error) {
	return database.Buscar[model.Usuario](r.consultas, ctx, "CreateUsuario", arg)
}

func (r *Repositorio) UpdateUsuario(ctx context.Context, arg model.DadosAtualizarUsuario) (model.Usuario, error) {
	return database.Buscar[model.Usuario](r.consultas, ctx, "UpdateUsuario", arg)
}

func (r *Repositorio) DeleteUsuario(ctx context.Context, id int32) error {
	return r.consultas.Executar(ctx, "DeleteUsuario", id)
}

func (r *Repositorio) UpdateUsuarioNotificacoes(ctx context.Context, arg model.DadosAtualizarUsuarioNotificacoes) error {
	return r.consultas.Executar(ctx, "UpdateUsuarioNotificacoes", arg)
}

func (r *Repositorio) ListNotificacoes(ctx context.Context, id int32) ([]byte, error) {
	return database.Buscar[[]byte](r.consultas, ctx, "ListNotificacoes", id)
}
