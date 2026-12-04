package repository

import (
	"context"
)

type IProjetoRepository interface {
	CreateProjeto(ctx context.Context, nome string) (CreateProjetoRow, error)
	GetProjetoById(ctx context.Context, id int32) (GetProjetoByIdRow, error)
	ListProjetos(ctx context.Context) ([]ListProjetosRow, error)
	UpdateProjeto(ctx context.Context, arg UpdateProjetoParams) (UpdateProjetoRow, error)
	DeleteProjeto(ctx context.Context, id int32) error
	UpdateProjetoDetalhes(ctx context.Context, arg UpdateProjetoDetalhesParams) error
	DeleteProjetoDetalhesChunksByProjeto(ctx context.Context, projetoID int32) error
	CreateProjetoDetalhesChunk(ctx context.Context, arg CreateProjetoDetalhesChunkParams) (ProjetosDetalhesChunk, error)
	BulkCreateProjetoDetalhesChunks(ctx context.Context, arg []BulkCreateProjetoDetalhesChunksParams) (int64, error)
	UpdateProjetoDetalhesChunksPesquisa(ctx context.Context, projetoID int32) error
	SearchProjetoDetalhesChunks(ctx context.Context, arg SearchProjetoDetalhesChunksParams) ([]SearchProjetoDetalhesChunksRow, error)
	ListProjetoDetalhesChunksByProjeto(ctx context.Context, projetoID int32) ([]ProjetosDetalhesChunk, error)
	GetProjetoDetalhesChunkById(ctx context.Context, id int32) (ProjetosDetalhesChunk, error)
}

// Garante em tempo de compilação que o código gerado pelo sqlc implementa as interfaces do domínio.
var (
	_ IProjetoRepository = (*Queries)(nil)
)
