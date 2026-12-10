package contratos

import "context"

type TarefaRepositorio interface {
	Listar(ctx context.Context, filtro FiltroListagem) ([]TarefaListada, error)
	AtualizarTarefaAgente(ctx context.Context, dados DadosAtualizarTarefaAgente) (TarefaAtualizada, error)
	CreateTarefa(ctx context.Context, arg DadosCriarTarefa) (TarefaGravada, error)
	GetTarefaById(ctx context.Context, id int32) (TarefaDetalhada, error)
	UpdateTarefa(ctx context.Context, arg DadosAtualizarTarefa) (TarefaAtualizada, error)
	UpdateSituacaoTarefa(ctx context.Context, arg DadosAtualizarSituacaoTarefa) error
	DeleteTarefa(ctx context.Context, id int32) error
	GetMaxNumeroTarefaByAno(ctx context.Context, ano int) (int, error)
	CountTarefasBySituacao(ctx context.Context) ([]ResultadoContarTarefasPorSituacao, error)
	CountTarefasByTipo(ctx context.Context) ([]ResultadoContarTarefasPorTipo, error)
	CountTarefasResponsavel(ctx context.Context) ([]ResultadoContarTarefasResponsavel, error)
	ListTarefasMovimentadasNoPeriodo(ctx context.Context, arg DadosListarTarefasMovimentadasNoPeriodo) ([]TarefaMovimentada, error)
	CountProjetosCriadosNoPeriodo(ctx context.Context, arg DadosContarProjetosCriadosNoPeriodo) (int64, error)
	CountTarefasAbertasNoPeriodo(ctx context.Context, arg DadosContarTarefasAbertasNoPeriodo) (int64, error)
	CountTarefasEncerradasNoPeriodo(ctx context.Context, arg DadosContarTarefasEncerradasNoPeriodo) (int64, error)
	ListSubtarefasByTarefaPai(ctx context.Context, tarefaPaiID *int) ([]TarefaDetalhada, error)
}

type TarefaSituacaoRepositorio interface {
	CreateTarefaSituacao(ctx context.Context, arg DadosCriarTarefaSituacao) (ResultadoCriarTarefaSituacao, error)
	GetTarefaSituacaoById(ctx context.Context, id int32) (ResultadoBuscarTarefaSituacaoPorID, error)
	ListTarefaSituacoes(ctx context.Context) ([]ResultadoListarTarefaSituacoes, error)
	UpdateTarefaSituacao(ctx context.Context, arg DadosAtualizarTarefaSituacao) (ResultadoAtualizarTarefaSituacao, error)
	DeleteTarefaSituacao(ctx context.Context, id int32) error
}

type TarefaTipoRepositorio interface {
	CreateTarefaTipo(ctx context.Context, descricao string) (TipoTarefa, error)
	GetTarefaTipoById(ctx context.Context, id int32) (TipoTarefa, error)
	ListTarefaTipos(ctx context.Context) ([]TipoTarefa, error)
	UpdateTarefaTipo(ctx context.Context, arg DadosAtualizarTarefaTipo) (TipoTarefa, error)
	DeleteTarefaTipo(ctx context.Context, id int32) error
}

type TarefaHistoricoRepositorio interface {
	CreateTarefaHistorico(ctx context.Context, arg DadosCriarTarefaHistorico) (ItemHistorico, error)
	ListTarefaHistoricoByTarefa(ctx context.Context, tarefaID int) ([]HistoricoListagem, error)
}

type TarefaAnexoRepositorio interface {
	CreateTarefaAnexo(ctx context.Context, arg DadosCriarTarefaAnexo) (Anexo, error)
	GetTarefaAnexoById(ctx context.Context, id int32) (Anexo, error)
	ListTarefaAnexosByTarefa(ctx context.Context, tarefaID int) ([]Anexo, error)
	DeleteTarefaAnexo(ctx context.Context, id int32) error
}

type ProjetoRepositorio interface {
	GetProjetoById(ctx context.Context, id int32) (ProjetoConsultado, error)
}

type UsuarioRepositorio interface {
	GetUsuarioById(ctx context.Context, id int32) (UsuarioConsultado, error)
}
