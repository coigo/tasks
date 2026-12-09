package repository

import (
	"context"
)

type ITarefaRepository interface {
	CreateTarefa(ctx context.Context, arg CreateTarefaParams) (CreateTarefaRow, error)
	GetTarefaById(ctx context.Context, id int32) (GetTarefaByIdRow, error)
	ListTarefas(ctx context.Context, arg ListTarefasParams) ([]ListTarefasRow, error)
	UpdateTarefa(ctx context.Context, arg UpdateTarefaParams) (UpdateTarefaRow, error)
	AssumirTarefa(ctx context.Context, arg AssumirTarefaParams) (AssumirTarefaRow, error)
	DevolverTarefa(ctx context.Context, arg DevolverTarefaParams) (DevolverTarefaRow, error)
	ConcluirTarefa(ctx context.Context, arg ConcluirTarefaParams) (ConcluirTarefaRow, error)
	GetMaxNumeroTarefaByAno(ctx context.Context, ano int32) (interface{}, error)
}

type IFilaConfiguracaoRepository interface {
	GetFilaConfiguracao(ctx context.Context) (FilaConfiguracao, error)
}

type ITarefaSituacaoRepository interface {
	GetTarefaSituacaoById(ctx context.Context, id int32) (GetTarefaSituacaoByIdRow, error)
}

type ITarefaTipoRepository interface {
	ListTarefaTipos(ctx context.Context) ([]TarefasTipo, error)
}

type IProjetoRepository interface {
	ListProjetos(ctx context.Context) ([]ListProjetosRow, error)
	GetProjetoById(ctx context.Context, id int32) (GetProjetoByIdRow, error)
}

// Garante em tempo de compilação que o código gerado pelo sqlc implementa as interfaces do domínio.
var (
	_ ITarefaRepository           = (*Queries)(nil)
	_ IFilaConfiguracaoRepository = (*Queries)(nil)
	_ ITarefaSituacaoRepository   = (*Queries)(nil)
	_ ITarefaTipoRepository       = (*Queries)(nil)
	_ IProjetoRepository          = (*Queries)(nil)
)
