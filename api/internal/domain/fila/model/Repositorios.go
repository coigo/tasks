package model

import "context"

type TarefaRepositorio interface {
	ListarTarefasAgente(ctx context.Context, filtro FiltroTarefasAgente) ([]TarefaAgente, error)
	ListFilaTarefas(ctx context.Context, arg DadosListarFilaTarefas) ([]TarefaDetalhada, error)
	ListFilaTarefasDeOutros(ctx context.Context, arg DadosListarFilaTarefasDeOutros) ([]TarefaDetalhada, error)
	AssumirTarefa(ctx context.Context, arg DadosAssumirTarefa) (Tarefa, error)
	DevolverTarefa(ctx context.Context, arg DadosDevolverTarefa) (Tarefa, error)
	ConcluirTarefa(ctx context.Context, arg DadosConcluirTarefa) (Tarefa, error)
	ListTarefasAtuaisDoUsuario(ctx context.Context, arg DadosListarTarefasAtuaisDoUsuario) ([]TarefaDetalhada, error)
	ListHistoricoConclusoesHoje(ctx context.Context, arg DadosListarHistoricoConclusoesHoje) ([]ConclusaoHoje, error)
	CreateTarefaRapida(ctx context.Context, arg DadosCriarTarefaRapida) (Tarefa, error)
	GetTarefaById(ctx context.Context, id int32) (TarefaDetalhada, error)
	GetMaxNumeroTarefaByAno(ctx context.Context, ano int) (int, error)
}

type FilaConfiguracaoRepositorio interface {
	GetFilaConfiguracao(ctx context.Context) (FilaConfiguracao, error)
	UpdateFilaConfiguracao(ctx context.Context, arg DadosAtualizarFilaConfiguracao) (FilaConfiguracao, error)
}

type TarefaSituacaoRepositorio interface {
	GetTarefaSituacaoById(ctx context.Context, id int32) (TarefaSituacao, error)
}

type TarefaTipoRepositorio interface {
	ListTarefaTipos(ctx context.Context) ([]TarefaTipo, error)
}

type ProjetoRepositorio interface {
	GetProjetoById(ctx context.Context, id int32) (Projeto, error)
}

type UsuarioRepositorio interface {
	GetUsuarioById(ctx context.Context, id int32) (Usuario, error)
}
