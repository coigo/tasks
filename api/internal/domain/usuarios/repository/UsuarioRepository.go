package repository

import (
	"context"
	_ "embed"

	"tasks/internal/database"
	"tasks/internal/domain/usuarios/contratos"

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

func (r *Repositorio) GetUsuarioByUsuario(ctx context.Context, usuario string) (contratos.UsuarioPorLogin, error) {
	return database.Buscar(r.consultas, ctx, "GetUsuarioByUsuario", pgx.RowToStructByPos[contratos.UsuarioPorLogin], usuario)
}

func (r *Repositorio) GetUsuarioById(ctx context.Context, id int32) (contratos.UsuarioConsultado, error) {
	return database.Buscar(r.consultas, ctx, "GetUsuarioById", pgx.RowToStructByPos[contratos.UsuarioConsultado], id)
}

func (r *Repositorio) ListUsuarios(ctx context.Context) ([]contratos.UsuarioListado, error) {
	return database.Listar(r.consultas, ctx, "ListUsuarios", pgx.RowToStructByPos[contratos.UsuarioListado])
}

func (r *Repositorio) CreateUsuario(ctx context.Context, arg contratos.DadosCriarUsuario) (contratos.UsuarioCriado, error) {
	return database.Buscar(r.consultas, ctx, "CreateUsuario", pgx.RowToStructByPos[contratos.UsuarioCriado], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) UpdateUsuario(ctx context.Context, arg contratos.DadosAtualizarUsuario) (contratos.UsuarioAtualizado, error) {
	return database.Buscar(r.consultas, ctx, "UpdateUsuario", pgx.RowToStructByPos[contratos.UsuarioAtualizado], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) DeleteUsuario(ctx context.Context, id int32) error {
	return r.consultas.Executar(ctx, "DeleteUsuario", id)
}

func (r *Repositorio) UpdateUsuarioNotificacoes(ctx context.Context, arg contratos.DadosAtualizarUsuarioNotificacoes) error {
	return r.consultas.Executar(ctx, "UpdateUsuarioNotificacoes", pgx.StrictStructArgs(arg))
}

func (r *Repositorio) ListNotificacoes(ctx context.Context, id int32) ([]byte, error) {
	return database.Buscar(r.consultas, ctx, "ListNotificacoes", pgx.RowTo[[]byte], id)
}
