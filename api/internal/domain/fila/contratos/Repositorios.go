package contratos

import "context"

type TarefaRepositorio interface {
	ListarTarefasAgente(ctx context.Context, filtro FiltroTarefasAgente) ([]TarefaAgente, error)
	ListFilaTarefas(ctx context.Context, arg DadosListarFilaTarefas) ([]TarefaDisponivel, error)
	ListFilaTarefasDeOutros(ctx context.Context, arg DadosListarFilaTarefasDeOutros) ([]TarefaDeOutroUsuario, error)
	AssumirTarefa(ctx context.Context, arg DadosAssumirTarefa) (ResultadoAssumirTarefa, error)
	DevolverTarefa(ctx context.Context, arg DadosDevolverTarefa) (ResultadoDevolverTarefa, error)
	ConcluirTarefa(ctx context.Context, arg DadosConcluirTarefa) (ResultadoConcluirTarefa, error)
	ListTarefasAtuaisDoUsuario(ctx context.Context, arg DadosListarTarefasAtuaisDoUsuario) ([]TarefaAtual, error)
	ListHistoricoConclusoesHoje(ctx context.Context, arg DadosListarHistoricoConclusoesHoje) ([]ConclusaoHoje, error)
	CreateTarefaRapida(ctx context.Context, arg DadosCriarTarefaRapida) (TarefaRapida, error)
	GetTarefaById(ctx context.Context, id int32) (TarefaConsultada, error)
	GetMaxNumeroTarefaByAno(ctx context.Context, ano int) (int, error)
}

type FilaConfiguracaoRepositorio interface {
	GetFilaConfiguracao(ctx context.Context) (Configuracao, error)
	UpdateFilaConfiguracao(ctx context.Context, arg DadosAtualizarFilaConfiguracao) (Configuracao, error)
}

type TarefaSituacaoRepositorio interface {
	GetTarefaSituacaoById(ctx context.Context, id int32) (SituacaoConsultada, error)
}

type TarefaTipoRepositorio interface {
	ListTarefaTipos(ctx context.Context) ([]TipoTarefa, error)
}

type ProjetoRepositorio interface {
	GetProjetoById(ctx context.Context, id int32) (ProjetoConsultado, error)
}

type UsuarioRepositorio interface {
	GetUsuarioById(ctx context.Context, id int32) (UsuarioConsultado, error)
}
