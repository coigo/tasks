package contratos

import "context"

type ProjetoRepositorio interface {
	CreateProjeto(ctx context.Context, nome string) (ProjetoCriado, error)
	GetProjetoById(ctx context.Context, id int32) (ProjetoDetalhado, error)
	ListProjetos(ctx context.Context) ([]ProjetoListado, error)
	UpdateProjeto(ctx context.Context, arg DadosAtualizarProjeto) (ProjetoAtualizado, error)
	DeleteProjeto(ctx context.Context, id int32) error
	UpdateProjetoDetalhes(ctx context.Context, arg DadosAtualizarProjetoDetalhes) error
	DeleteProjetoDetalhesChunksByProjeto(ctx context.Context, projetoID int) error
	CreateProjetoDetalhesChunk(ctx context.Context, arg DadosCriarProjetoDetalhesChunk) (TrechoProjeto, error)
	BulkCreateProjetoDetalhesChunks(ctx context.Context, arg []DadosTrechoEmLote) (int64, error)
	UpdateProjetoDetalhesChunksPesquisa(ctx context.Context, projetoID int) error
	SearchProjetoDetalhesChunks(ctx context.Context, arg DadosBuscarProjetoDetalhesChunks) ([]TrechoEncontrado, error)
	ListProjetoDetalhesChunksByProjeto(ctx context.Context, projetoID int) ([]TrechoProjeto, error)
	GetProjetoDetalhesChunkById(ctx context.Context, id int32) (TrechoProjeto, error)
}
