package repository

import (
	"context"
	_ "embed"

	"tasks/internal/database"
	"tasks/internal/domain/projetos/contratos"

	"github.com/jackc/pgx/v5"
)

//go:embed queries.sql
var consultasSQL string

type Repositorio struct {
	consultas database.Consultas
	banco     database.BancoComCopia
}

var (
	_ contratos.ProjetoRepositorio = (*Repositorio)(nil)
)

func New(banco database.BancoComCopia) (*Repositorio, error) {
	consultas, err := database.NewConsultas(banco, consultasSQL, contratos.ErrNaoEncontrado)
	if err != nil {
		return nil, err
	}
	return &Repositorio{consultas: consultas, banco: banco}, nil
}

func (r *Repositorio) GetProjetoById(ctx context.Context, id int32) (contratos.ProjetoDetalhado, error) {
	return database.Buscar(r.consultas, ctx, "GetProjetoById", pgx.RowToStructByPos[contratos.ProjetoDetalhado], id)
}

func (r *Repositorio) ListProjetos(ctx context.Context) ([]contratos.ProjetoListado, error) {
	return database.Listar(r.consultas, ctx, "ListProjetos", pgx.RowToStructByPos[contratos.ProjetoListado])
}

func (r *Repositorio) CreateProjeto(ctx context.Context, nome string) (contratos.ProjetoCriado, error) {
	return database.Buscar(r.consultas, ctx, "CreateProjeto", pgx.RowToStructByPos[contratos.ProjetoCriado], nome)
}

func (r *Repositorio) UpdateProjeto(ctx context.Context, arg contratos.DadosAtualizarProjeto) (contratos.ProjetoAtualizado, error) {
	return database.Buscar(r.consultas, ctx, "UpdateProjeto", pgx.RowToStructByPos[contratos.ProjetoAtualizado], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) DeleteProjeto(ctx context.Context, id int32) error {
	return r.consultas.Executar(ctx, "DeleteProjeto", id)
}

func (r *Repositorio) UpdateProjetoDetalhes(ctx context.Context, arg contratos.DadosAtualizarProjetoDetalhes) error {
	return r.consultas.Executar(ctx, "UpdateProjetoDetalhes", pgx.StrictStructArgs(arg))
}

func (r *Repositorio) DeleteProjetoDetalhesChunksByProjeto(ctx context.Context, projetoID int) error {
	return r.consultas.Executar(ctx, "DeleteProjetoDetalhesChunksByProjeto", projetoID)
}

func (r *Repositorio) CreateProjetoDetalhesChunk(ctx context.Context, arg contratos.DadosCriarProjetoDetalhesChunk) (contratos.TrechoProjeto, error) {
	return database.Buscar(r.consultas, ctx, "CreateProjetoDetalhesChunk", pgx.RowToStructByPos[contratos.TrechoProjeto], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) BulkCreateProjetoDetalhesChunks(ctx context.Context, trechos []contratos.DadosTrechoEmLote) (int64, error) {
	linhas := pgx.CopyFromSlice(len(trechos), func(i int) ([]any, error) {
		trecho := trechos[i]
		return []any{trecho.ProjetoID, trecho.Content, trecho.HeaderPath, trecho.Ordem}, nil
	})
	return database.Copiar(ctx, r.banco, r.consultas, "BulkCreateProjetoDetalhesChunks", linhas)
}

func (r *Repositorio) UpdateProjetoDetalhesChunksPesquisa(ctx context.Context, projetoID int) error {
	return r.consultas.Executar(ctx, "UpdateProjetoDetalhesChunksPesquisa", projetoID)
}

func (r *Repositorio) SearchProjetoDetalhesChunks(ctx context.Context, arg contratos.DadosBuscarProjetoDetalhesChunks) ([]contratos.TrechoEncontrado, error) {
	return database.Listar(r.consultas, ctx, "SearchProjetoDetalhesChunks", pgx.RowToStructByPos[contratos.TrechoEncontrado], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) ListProjetoDetalhesChunksByProjeto(ctx context.Context, projetoID int) ([]contratos.TrechoProjeto, error) {
	return database.Listar(r.consultas, ctx, "ListProjetoDetalhesChunksByProjeto", pgx.RowToStructByPos[contratos.TrechoProjeto], projetoID)
}

func (r *Repositorio) GetProjetoDetalhesChunkById(ctx context.Context, id int32) (contratos.TrechoProjeto, error) {
	return database.Buscar(r.consultas, ctx, "GetProjetoDetalhesChunkById", pgx.RowToStructByPos[contratos.TrechoProjeto], id)
}
