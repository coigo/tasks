package repository

import (
	"context"
	_ "embed"

	"tasks/internal/database"
	"tasks/internal/domain/projetos/model"

	"github.com/jackc/pgx/v5"
)

//go:embed queries.sql
var consultasSQL string

type Repositorio struct {
	consultas database.Consultas
	copia     database.Copia
}

var (
	_ model.ProjetoRepositorio = (*Repositorio)(nil)
)

func New(banco database.Banco, copia database.Copia) (*Repositorio, error) {
	consultas, err := database.NewConsultas(banco, consultasSQL, model.ErrNaoEncontrado)
	if err != nil {
		return nil, err
	}
	return &Repositorio{consultas: consultas, copia: copia}, nil
}

func (r *Repositorio) GetProjetoById(ctx context.Context, id int32) (model.Projeto, error) {
	return database.Buscar[model.Projeto](r.consultas, ctx, "GetProjetoById", id)
}

func (r *Repositorio) ListProjetos(ctx context.Context) ([]model.Projeto, error) {
	return database.Listar[model.Projeto](r.consultas, ctx, "ListProjetos")
}

func (r *Repositorio) CreateProjeto(ctx context.Context, nome string) (model.Projeto, error) {
	return database.Buscar[model.Projeto](r.consultas, ctx, "CreateProjeto", nome)
}

func (r *Repositorio) UpdateProjeto(ctx context.Context, arg model.DadosAtualizarProjeto) (model.Projeto, error) {
	return database.Buscar[model.Projeto](r.consultas, ctx, "UpdateProjeto", arg)
}

func (r *Repositorio) DeleteProjeto(ctx context.Context, id int32) error {
	return r.consultas.Executar(ctx, "DeleteProjeto", id)
}

func (r *Repositorio) UpdateProjetoDetalhes(ctx context.Context, arg model.DadosAtualizarProjetoDetalhes) error {
	return r.consultas.Executar(ctx, "UpdateProjetoDetalhes", arg)
}

func (r *Repositorio) DeleteProjetoDetalhesChunksByProjeto(ctx context.Context, projetoID int) error {
	return r.consultas.Executar(ctx, "DeleteProjetoDetalhesChunksByProjeto", projetoID)
}

func (r *Repositorio) CreateProjetoDetalhesChunk(ctx context.Context, arg model.DadosCriarProjetoDetalhesChunk) (model.ProjetoDetalhesChunk, error) {
	return database.Buscar[model.ProjetoDetalhesChunk](r.consultas, ctx, "CreateProjetoDetalhesChunk", arg)
}

func (r *Repositorio) BulkCreateProjetoDetalhesChunks(ctx context.Context, trechos []model.DadosTrechoEmLote) (int64, error) {
	linhas := pgx.CopyFromSlice(len(trechos), func(i int) ([]any, error) {
		trecho := trechos[i]
		return []any{trecho.ProjetoID, trecho.Content, trecho.HeaderPath, trecho.Ordem}, nil
	})
	return database.Copiar(ctx, r.copia, r.consultas, "BulkCreateProjetoDetalhesChunks", linhas)
}

func (r *Repositorio) UpdateProjetoDetalhesChunksPesquisa(ctx context.Context, projetoID int) error {
	return r.consultas.Executar(ctx, "UpdateProjetoDetalhesChunksPesquisa", projetoID)
}

func (r *Repositorio) SearchProjetoDetalhesChunks(ctx context.Context, arg model.DadosBuscarProjetoDetalhesChunks) ([]model.TrechoEncontrado, error) {
	return database.Listar[model.TrechoEncontrado](r.consultas, ctx, "SearchProjetoDetalhesChunks", arg)
}

func (r *Repositorio) ListProjetoDetalhesChunksByProjeto(ctx context.Context, projetoID int) ([]model.ProjetoDetalhesChunk, error) {
	return database.Listar[model.ProjetoDetalhesChunk](r.consultas, ctx, "ListProjetoDetalhesChunksByProjeto", projetoID)
}

func (r *Repositorio) GetProjetoDetalhesChunkById(ctx context.Context, id int32) (model.ProjetoDetalhesChunk, error) {
	return database.Buscar[model.ProjetoDetalhesChunk](r.consultas, ctx, "GetProjetoDetalhesChunkById", id)
}
