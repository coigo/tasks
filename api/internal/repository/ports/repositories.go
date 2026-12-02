package ports

import (
	"context"
	"tasks/internal/repository"

	"github.com/jackc/pgx/v5/pgtype"
)

type IProjetoRepository interface {
	CreateProjeto(ctx context.Context, nome string) (repository.CreateProjetoRow, error)
	GetProjetoById(ctx context.Context, id int32) (repository.GetProjetoByIdRow, error)
	ListProjetos(ctx context.Context) ([]repository.ListProjetosRow, error)
	UpdateProjeto(ctx context.Context, arg repository.UpdateProjetoParams) (repository.UpdateProjetoRow, error)
	DeleteProjeto(ctx context.Context, id int32) error
	UpdateProjetoDetalhes(ctx context.Context, arg repository.UpdateProjetoDetalhesParams) error

	// chunks dos detalhes para RAG
	DeleteProjetoDetalhesChunksByProjeto(ctx context.Context, projetoID int32) error
	CreateProjetoDetalhesChunk(ctx context.Context, arg repository.CreateProjetoDetalhesChunkParams) (repository.ProjetosDetalhesChunk, error)
	BulkCreateProjetoDetalhesChunks(ctx context.Context, arg []repository.BulkCreateProjetoDetalhesChunksParams) (int64, error)
	UpdateProjetoDetalhesChunksPesquisa(ctx context.Context, projetoID int32) error
	SearchProjetoDetalhesChunks(ctx context.Context, arg repository.SearchProjetoDetalhesChunksParams) ([]repository.SearchProjetoDetalhesChunksRow, error)
	ListProjetoDetalhesChunksByProjeto(ctx context.Context, projetoID int32) ([]repository.ProjetosDetalhesChunk, error)
	GetProjetoDetalhesChunkById(ctx context.Context, id int32) (repository.ProjetosDetalhesChunk, error)
}

type IUsuarioRepository interface {
	CreateUsuario(ctx context.Context, arg repository.CreateUsuarioParams) (repository.CreateUsuarioRow, error)
	GetUsuarioById(ctx context.Context, id int32) (repository.GetUsuarioByIdRow, error)
	GetUsuarioByUsuario(ctx context.Context, usuario string) (repository.GetUsuarioByUsuarioRow, error)
	ListUsuarios(ctx context.Context) ([]repository.ListUsuariosRow, error)
	UpdateUsuario(ctx context.Context, arg repository.UpdateUsuarioParams) (repository.UpdateUsuarioRow, error)
	DeleteUsuario(ctx context.Context, id int32) error
	UpdateUsuarioNotificacoes(ctx context.Context, arg repository.UpdateUsuarioNotificacoesParams) error
	ListNotificacoes(ctx context.Context, id int32) ([]byte, error)
}

type ITarefaSituacaoRepository interface {
	CreateTarefaSituacao(ctx context.Context, arg repository.CreateTarefaSituacaoParams) (repository.CreateTarefaSituacaoRow, error)
	GetTarefaSituacaoById(ctx context.Context, id int32) (repository.GetTarefaSituacaoByIdRow, error)
	ListTarefaSituacoes(ctx context.Context) ([]repository.ListTarefaSituacoesRow, error)
	UpdateTarefaSituacao(ctx context.Context, arg repository.UpdateTarefaSituacaoParams) (repository.UpdateTarefaSituacaoRow, error)
	DeleteTarefaSituacao(ctx context.Context, id int32) error
}

type ITarefaTipoRepository interface {
	CreateTarefaTipo(ctx context.Context, descricao string) (repository.TarefasTipo, error)
	GetTarefaTipoById(ctx context.Context, id int32) (repository.TarefasTipo, error)
	ListTarefaTipos(ctx context.Context) ([]repository.TarefasTipo, error)
	UpdateTarefaTipo(ctx context.Context, arg repository.UpdateTarefaTipoParams) (repository.TarefasTipo, error)
	DeleteTarefaTipo(ctx context.Context, id int32) error
}

type ITarefaRepository interface {
	CreateTarefa(ctx context.Context, arg repository.CreateTarefaParams) (repository.CreateTarefaRow, error)
	GetTarefaById(ctx context.Context, id int32) (repository.GetTarefaByIdRow, error)
	ListTarefas(ctx context.Context, arg repository.ListTarefasParams) ([]repository.ListTarefasRow, error)
	UpdateTarefa(ctx context.Context, arg repository.UpdateTarefaParams) (repository.UpdateTarefaRow, error)
	UpdateSituacaoTarefa(ctx context.Context, arg repository.UpdateSituacaoTarefaParams) error
	DeleteTarefa(ctx context.Context, id int32) error
	GetMaxNumeroTarefaByAno(ctx context.Context, ano int32) (interface{}, error)
	CountTarefasBySituacao(ctx context.Context) ([]repository.CountTarefasBySituacaoRow, error)
	CountTarefasByTipo(ctx context.Context) ([]repository.CountTarefasByTipoRow, error)
	CountTarefasResponsavel(ctx context.Context) ([]repository.CountTarefasResponsavelRow, error)
	ListTarefasMovimentadasNoPeriodo(ctx context.Context, arg repository.ListTarefasMovimentadasNoPeriodoParams) ([]repository.ListTarefasMovimentadasNoPeriodoRow, error)
	CountProjetosCriadosNoPeriodo(ctx context.Context, arg repository.CountProjetosCriadosNoPeriodoParams) (int64, error)
	CountTarefasAbertasNoPeriodo(ctx context.Context, arg repository.CountTarefasAbertasNoPeriodoParams) (int64, error)
	CountTarefasEncerradasNoPeriodo(ctx context.Context, arg repository.CountTarefasEncerradasNoPeriodoParams) (int64, error)
	ListSubtarefasByTarefaPai(ctx context.Context, tarefaPaiID pgtype.Int4) ([]repository.ListSubtarefasByTarefaPaiRow, error)

	// fila de tarefas
	ListFilaTarefas(ctx context.Context, arg repository.ListFilaTarefasParams) ([]repository.ListFilaTarefasRow, error)
	AssumirTarefa(ctx context.Context, arg repository.AssumirTarefaParams) (repository.AssumirTarefaRow, error)
	DevolverTarefa(ctx context.Context, arg repository.DevolverTarefaParams) (repository.DevolverTarefaRow, error)
	ConcluirTarefa(ctx context.Context, arg repository.ConcluirTarefaParams) (repository.ConcluirTarefaRow, error)
	GetTarefaAtualDoUsuario(ctx context.Context, arg repository.GetTarefaAtualDoUsuarioParams) (repository.GetTarefaAtualDoUsuarioRow, error)
	ListHistoricoConclusoesHoje(ctx context.Context, arg repository.ListHistoricoConclusoesHojeParams) ([]repository.ListHistoricoConclusoesHojeRow, error)
	CreateTarefaRapida(ctx context.Context, arg repository.CreateTarefaRapidaParams) (repository.CreateTarefaRapidaRow, error)
}

type IFilaConfiguracaoRepository interface {
	GetFilaConfiguracao(ctx context.Context) (repository.FilaConfiguracao, error)
	UpdateFilaConfiguracao(ctx context.Context, arg repository.UpdateFilaConfiguracaoParams) (repository.FilaConfiguracao, error)
}

// Garante em tempo de compilação que o código gerado pelo sqlc implementa os ports da fila.
var (
	_ ITarefaRepository           = (*repository.Queries)(nil)
	_ IFilaConfiguracaoRepository = (*repository.Queries)(nil)
)

type ITarefaHistoricoRepository interface {
	CreateTarefaHistorico(ctx context.Context, arg repository.CreateTarefaHistoricoParams) (repository.TarefasHistorico, error)
	ListTarefaHistoricoByTarefa(ctx context.Context, tarefaID int32) ([]repository.ListTarefaHistoricoByTarefaRow, error)
}

type ITarefaAnexoRepository interface {
	CreateTarefaAnexo(ctx context.Context, arg repository.CreateTarefaAnexoParams) (repository.TarefasAnexo, error)
	GetTarefaAnexoById(ctx context.Context, id int32) (repository.TarefasAnexo, error)
	ListTarefaAnexosByTarefa(ctx context.Context, tarefaID int32) ([]repository.TarefasAnexo, error)
	DeleteTarefaAnexo(ctx context.Context, id int32) error
}
