package repository

import (
	"context"
)

// IToolRepository reúne tudo o que as tools do agente (MCP) precisam, leitura e escrita.
type IToolRepository interface {
	ListProjetos(ctx context.Context) ([]ListProjetosRow, error)
	ListTarefas(ctx context.Context, arg ListTarefasParams) ([]ListTarefasRow, error)
	GetTarefaById(ctx context.Context, id int32) (GetTarefaByIdRow, error)
	GetFilaConfiguracao(ctx context.Context) (GetFilaConfiguracaoRow, error)
	GetTipoPadrao(ctx context.Context) (int32, error)
	CriarTarefa(ctx context.Context, arg CriarTarefaParams) (CriarTarefaRow, error)
	AtualizarTarefa(ctx context.Context, arg AtualizarTarefaParams) (AtualizarTarefaRow, error)
	AssumirTarefa(ctx context.Context, arg AssumirTarefaParams) (AssumirTarefaRow, error)
	ConcluirTarefa(ctx context.Context, arg ConcluirTarefaParams) (ConcluirTarefaRow, error)
	DevolverTarefa(ctx context.Context, arg DevolverTarefaParams) (DevolverTarefaRow, error)
}

// Garante em tempo de compilação que o código gerado pelo sqlc implementa as interfaces do domínio.
var (
	_ IToolRepository = (*Queries)(nil)
)
