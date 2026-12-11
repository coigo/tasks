package model

import "context"

type TarefaRepositorio interface {
	Listar(ctx context.Context, filtro FiltroListagem) ([]TarefaDetalhada, error)
	AtualizarTarefaAgente(ctx context.Context, dados DadosAtualizarTarefaAgente) (Tarefa, error)
	CreateTarefa(ctx context.Context, arg DadosCriarTarefa) (Tarefa, error)
	GetTarefaById(ctx context.Context, id int32) (TarefaDetalhada, error)
	UpdateTarefa(ctx context.Context, arg DadosAtualizarTarefa) (Tarefa, error)
	UpdateSituacaoTarefa(ctx context.Context, arg DadosAtualizarSituacaoTarefa) error
	DeleteTarefa(ctx context.Context, id int32) error
	GetMaxNumeroTarefaByAno(ctx context.Context, ano int) (int, error)
	CountTarefasBySituacao(ctx context.Context) ([]ResultadoContarTarefasPorSituacao, error)
	CountTarefasByTipo(ctx context.Context) ([]ResultadoContarTarefasPorTipo, error)
	CountTarefasResponsavel(ctx context.Context) ([]ResultadoContarTarefasResponsavel, error)
	ListTarefasMovimentadasNoPeriodo(ctx context.Context, arg DadosListarTarefasMovimentadasNoPeriodo) ([]TarefaDetalhada, error)
	CountProjetosCriadosNoPeriodo(ctx context.Context, arg DadosContarProjetosCriadosNoPeriodo) (int64, error)
	CountTarefasAbertasNoPeriodo(ctx context.Context, arg DadosContarTarefasAbertasNoPeriodo) (int64, error)
	CountTarefasEncerradasNoPeriodo(ctx context.Context, arg DadosContarTarefasEncerradasNoPeriodo) (int64, error)
	ListSubtarefasByTarefaPai(ctx context.Context, tarefaPaiID *int) ([]TarefaDetalhada, error)
}

type TarefaSituacaoRepositorio interface {
	CreateTarefaSituacao(ctx context.Context, arg DadosCriarTarefaSituacao) (TarefaSituacao, error)
	GetTarefaSituacaoById(ctx context.Context, id int32) (TarefaSituacao, error)
	ListTarefaSituacoes(ctx context.Context) ([]TarefaSituacao, error)
	UpdateTarefaSituacao(ctx context.Context, arg DadosAtualizarTarefaSituacao) (TarefaSituacao, error)
	DeleteTarefaSituacao(ctx context.Context, id int32) error
}

type TarefaTipoRepositorio interface {
	CreateTarefaTipo(ctx context.Context, descricao string) (TarefaTipo, error)
	GetTarefaTipoById(ctx context.Context, id int32) (TarefaTipo, error)
	ListTarefaTipos(ctx context.Context) ([]TarefaTipo, error)
	UpdateTarefaTipo(ctx context.Context, arg DadosAtualizarTarefaTipo) (TarefaTipo, error)
	DeleteTarefaTipo(ctx context.Context, id int32) error
}

type TarefaHistoricoRepositorio interface {
	CreateTarefaHistorico(ctx context.Context, arg DadosCriarTarefaHistorico) (TarefaHistorico, error)
	ListTarefaHistoricoByTarefa(ctx context.Context, tarefaID int) ([]HistoricoListagem, error)
}

type TarefaAnexoRepositorio interface {
	CreateTarefaAnexo(ctx context.Context, arg DadosCriarTarefaAnexo) (TarefaAnexo, error)
	GetTarefaAnexoById(ctx context.Context, id int32) (TarefaAnexo, error)
	ListTarefaAnexosByTarefa(ctx context.Context, tarefaID int) ([]TarefaAnexo, error)
	DeleteTarefaAnexo(ctx context.Context, id int32) error
}

type ProjetoRepositorio interface {
	GetProjetoById(ctx context.Context, id int32) (Projeto, error)
}

type UsuarioRepositorio interface {
	GetUsuarioById(ctx context.Context, id int32) (Usuario, error)
}
