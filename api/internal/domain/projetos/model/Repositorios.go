package model

import "context"

type ProjetoRepositorio interface {
	CreateProjeto(ctx context.Context, nome string) (Projeto, error)
	GetProjetoById(ctx context.Context, id int32) (Projeto, error)
	ListProjetos(ctx context.Context) ([]Projeto, error)
	UpdateProjeto(ctx context.Context, arg DadosAtualizarProjeto) (Projeto, error)
	DeleteProjeto(ctx context.Context, id int32) error
	UpdateProjetoDetalhes(ctx context.Context, arg DadosAtualizarProjetoDetalhes) error
	DeleteProjetoDetalhesChunksByProjeto(ctx context.Context, projetoID int) error
	CreateProjetoDetalhesChunk(ctx context.Context, arg DadosCriarProjetoDetalhesChunk) (ProjetoDetalhesChunk, error)
	BulkCreateProjetoDetalhesChunks(ctx context.Context, arg []DadosTrechoEmLote) (int64, error)
	UpdateProjetoDetalhesChunksPesquisa(ctx context.Context, projetoID int) error
	SearchProjetoDetalhesChunks(ctx context.Context, arg DadosBuscarProjetoDetalhesChunks) ([]TrechoEncontrado, error)
	ListProjetoDetalhesChunksByProjeto(ctx context.Context, projetoID int) ([]ProjetoDetalhesChunk, error)
	GetProjetoDetalhesChunkById(ctx context.Context, id int32) (ProjetoDetalhesChunk, error)
}
