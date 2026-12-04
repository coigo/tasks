package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

type ITarefaRepository interface {
	CreateTarefa(ctx context.Context, arg CreateTarefaParams) (CreateTarefaRow, error)
	GetTarefaById(ctx context.Context, id int32) (GetTarefaByIdRow, error)
	ListTarefas(ctx context.Context, arg ListTarefasParams) ([]ListTarefasRow, error)
	UpdateTarefa(ctx context.Context, arg UpdateTarefaParams) (UpdateTarefaRow, error)
	UpdateSituacaoTarefa(ctx context.Context, arg UpdateSituacaoTarefaParams) error
	DeleteTarefa(ctx context.Context, id int32) error
	GetMaxNumeroTarefaByAno(ctx context.Context, ano int32) (interface{}, error)
	CountTarefasBySituacao(ctx context.Context) ([]CountTarefasBySituacaoRow, error)
	CountTarefasByTipo(ctx context.Context) ([]CountTarefasByTipoRow, error)
	CountTarefasResponsavel(ctx context.Context) ([]CountTarefasResponsavelRow, error)
	ListTarefasMovimentadasNoPeriodo(ctx context.Context, arg ListTarefasMovimentadasNoPeriodoParams) ([]ListTarefasMovimentadasNoPeriodoRow, error)
	CountProjetosCriadosNoPeriodo(ctx context.Context, arg CountProjetosCriadosNoPeriodoParams) (int64, error)
	CountTarefasAbertasNoPeriodo(ctx context.Context, arg CountTarefasAbertasNoPeriodoParams) (int64, error)
	CountTarefasEncerradasNoPeriodo(ctx context.Context, arg CountTarefasEncerradasNoPeriodoParams) (int64, error)
	ListSubtarefasByTarefaPai(ctx context.Context, tarefaPaiID pgtype.Int4) ([]ListSubtarefasByTarefaPaiRow, error)
}

type ITarefaSituacaoRepository interface {
	CreateTarefaSituacao(ctx context.Context, arg CreateTarefaSituacaoParams) (CreateTarefaSituacaoRow, error)
	GetTarefaSituacaoById(ctx context.Context, id int32) (GetTarefaSituacaoByIdRow, error)
	ListTarefaSituacoes(ctx context.Context) ([]ListTarefaSituacoesRow, error)
	UpdateTarefaSituacao(ctx context.Context, arg UpdateTarefaSituacaoParams) (UpdateTarefaSituacaoRow, error)
	DeleteTarefaSituacao(ctx context.Context, id int32) error
}

type ITarefaTipoRepository interface {
	CreateTarefaTipo(ctx context.Context, descricao string) (TarefasTipo, error)
	GetTarefaTipoById(ctx context.Context, id int32) (TarefasTipo, error)
	ListTarefaTipos(ctx context.Context) ([]TarefasTipo, error)
	UpdateTarefaTipo(ctx context.Context, arg UpdateTarefaTipoParams) (TarefasTipo, error)
	DeleteTarefaTipo(ctx context.Context, id int32) error
}

type ITarefaHistoricoRepository interface {
	CreateTarefaHistorico(ctx context.Context, arg CreateTarefaHistoricoParams) (TarefasHistorico, error)
	ListTarefaHistoricoByTarefa(ctx context.Context, tarefaID int32) ([]ListTarefaHistoricoByTarefaRow, error)
}

type ITarefaAnexoRepository interface {
	CreateTarefaAnexo(ctx context.Context, arg CreateTarefaAnexoParams) (TarefasAnexo, error)
	GetTarefaAnexoById(ctx context.Context, id int32) (TarefasAnexo, error)
	ListTarefaAnexosByTarefa(ctx context.Context, tarefaID int32) ([]TarefasAnexo, error)
	DeleteTarefaAnexo(ctx context.Context, id int32) error
}

type IProjetoRepository interface {
	GetProjetoById(ctx context.Context, id int32) (GetProjetoByIdRow, error)
}

type IUsuarioRepository interface {
	GetUsuarioById(ctx context.Context, id int32) (GetUsuarioByIdRow, error)
}

// Garante em tempo de compilação que o código gerado pelo sqlc implementa as interfaces do domínio.
var (
	_ ITarefaRepository          = (*Queries)(nil)
	_ ITarefaSituacaoRepository  = (*Queries)(nil)
	_ ITarefaTipoRepository      = (*Queries)(nil)
	_ ITarefaHistoricoRepository = (*Queries)(nil)
	_ ITarefaAnexoRepository     = (*Queries)(nil)
	_ IProjetoRepository         = (*Queries)(nil)
	_ IUsuarioRepository         = (*Queries)(nil)
)
