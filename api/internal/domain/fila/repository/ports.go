package repository

import (
	"context"
)

type ITarefaRepository interface {
	ListFilaTarefas(ctx context.Context, arg ListFilaTarefasParams) ([]ListFilaTarefasRow, error)
	ListFilaTarefasDeOutros(ctx context.Context, arg ListFilaTarefasDeOutrosParams) ([]ListFilaTarefasDeOutrosRow, error)
	AssumirTarefa(ctx context.Context, arg AssumirTarefaParams) (AssumirTarefaRow, error)
	DevolverTarefa(ctx context.Context, arg DevolverTarefaParams) (DevolverTarefaRow, error)
	ConcluirTarefa(ctx context.Context, arg ConcluirTarefaParams) (ConcluirTarefaRow, error)
	ListTarefasAtuaisDoUsuario(ctx context.Context, arg ListTarefasAtuaisDoUsuarioParams) ([]ListTarefasAtuaisDoUsuarioRow, error)
	ListHistoricoConclusoesHoje(ctx context.Context, arg ListHistoricoConclusoesHojeParams) ([]ListHistoricoConclusoesHojeRow, error)
	CreateTarefaRapida(ctx context.Context, arg CreateTarefaRapidaParams) (CreateTarefaRapidaRow, error)
	GetTarefaById(ctx context.Context, id int32) (GetTarefaByIdRow, error)
	GetMaxNumeroTarefaByAno(ctx context.Context, ano int32) (interface{}, error)
}

type IFilaConfiguracaoRepository interface {
	GetFilaConfiguracao(ctx context.Context) (FilaConfiguracao, error)
	UpdateFilaConfiguracao(ctx context.Context, arg UpdateFilaConfiguracaoParams) (FilaConfiguracao, error)
}

type ITarefaSituacaoRepository interface {
	GetTarefaSituacaoById(ctx context.Context, id int32) (GetTarefaSituacaoByIdRow, error)
}

type ITarefaTipoRepository interface {
	ListTarefaTipos(ctx context.Context) ([]TarefasTipo, error)
}

type IProjetoRepository interface {
	GetProjetoById(ctx context.Context, id int32) (GetProjetoByIdRow, error)
}

type IUsuarioRepository interface {
	GetUsuarioById(ctx context.Context, id int32) (GetUsuarioByIdRow, error)
}

// Garante em tempo de compilação que o código gerado pelo sqlc implementa as interfaces do domínio.
var (
	_ ITarefaRepository           = (*Queries)(nil)
	_ IFilaConfiguracaoRepository = (*Queries)(nil)
	_ ITarefaSituacaoRepository   = (*Queries)(nil)
	_ ITarefaTipoRepository       = (*Queries)(nil)
	_ IProjetoRepository          = (*Queries)(nil)
	_ IUsuarioRepository          = (*Queries)(nil)
)
