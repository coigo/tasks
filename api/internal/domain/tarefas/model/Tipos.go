package model

import (
	"errors"
	"time"
)

var ErrNaoEncontrado = errors.New("registro não encontrado em tarefas")

type DadosAtualizarTarefaAgente struct {
	ID           int32   `db:"id"`
	UsuarioID    int32   `db:"usuario_id"`
	Titulo       *string `db:"titulo"`
	Descricao    *string `db:"descricao"`
	Prioridade   *string `db:"prioridade"`
	Complexidade *string `db:"complexidade"`
}

type DadosContarProjetosCriadosNoPeriodo struct {
	DataInicio *time.Time `db:"data_inicio"`
	DataFim    *time.Time `db:"data_fim"`
}

type DadosContarTarefasAbertasNoPeriodo struct {
	DataInicio *time.Time `db:"data_inicio"`
	DataFim    *time.Time `db:"data_fim"`
}

type ResultadoContarTarefasPorSituacao struct {
	ID            int32   `json:"id" db:"id"`
	Descricao     string  `json:"descricao" db:"descricao"`
	EncerraTarefa *bool   `json:"encerraTarefa" db:"encerra_tarefa"`
	Cor           *string `json:"cor" db:"cor"`
	Total         int64   `json:"total" db:"total"`
}

type ResultadoContarTarefasPorTipo struct {
	ID        int32  `json:"id" db:"id"`
	Descricao string `json:"descricao" db:"descricao"`
	Total     int64  `json:"total" db:"total"`
}

type DadosContarTarefasEncerradasNoPeriodo struct {
	DataInicio *time.Time `db:"data_inicio"`
	DataFim    *time.Time `db:"data_fim"`
}

type ResultadoContarTarefasResponsavel struct {
	ID    int32  `json:"id" db:"id"`
	Nome  string `json:"nome" db:"nome"`
	Total int64  `json:"total" db:"total"`
}

type DadosCriarTarefa struct {
	Numero         int        `db:"numero"`
	Ano            int        `db:"ano"`
	Titulo         string     `db:"titulo"`
	Descricao      *string    `db:"descricao"`
	ProjetoID      int        `db:"projeto_id"`
	CriadoPorID    int        `db:"criado_por_id"`
	ResponsavelID  *int       `db:"responsavel_id"`
	SituacaoID     int        `db:"situacao_id"`
	TipoID         int        `db:"tipo_id"`
	InicioPrevisto *time.Time `db:"inicio_previsto"`
	Prazo          *time.Time `db:"prazo"`
	TarefaPaiID    *int       `db:"tarefa_pai_id"`
	Pesquisa       string     `db:"pesquisa"`
	Prioridade     *string    `db:"prioridade"`
	Complexidade   *string    `db:"complexidade"`
}

type DadosCriarTarefaAnexo struct {
	TarefaID int    `db:"tarefa_id"`
	Uuid     string `db:"uuid"`
	Nome     string `db:"nome"`
	Local    string `db:"local"`
	Tamanho  *int64 `db:"tamanho"`
}

type DadosCriarTarefaHistorico struct {
	TarefaID      int     `db:"tarefa_id"`
	Campo         string  `db:"campo"`
	ValorAnterior *string `db:"valor_anterior"`
	ValorNovo     *string `db:"valor_novo"`
	CriadoPorID   int     `db:"criado_por_id"`
	Motivo        *string `db:"motivo"`
}

type DadosCriarTarefaSituacao struct {
	Descricao     string  `db:"descricao"`
	EncerraTarefa *bool   `db:"encerra_tarefa"`
	Cor           *string `db:"cor"`
}

type DadosListarTarefasMovimentadasNoPeriodo struct {
	DataInicio    *time.Time  `db:"data_inicio"`
	DataFim       *time.Time  `db:"data_fim"`
	ResponsavelID interface{} `db:"responsavel_id"`
}

type DadosAtualizarSituacaoTarefa struct {
	ID         int32 `db:"id"`
	SituacaoID int   `db:"situacao_id"`
}

type DadosAtualizarTarefa struct {
	ID             int32      `db:"id"`
	Titulo         string     `db:"titulo"`
	Descricao      *string    `db:"descricao"`
	ProjetoID      int        `db:"projeto_id"`
	ResponsavelID  *int       `db:"responsavel_id"`
	SituacaoID     int        `db:"situacao_id"`
	TipoID         int        `db:"tipo_id"`
	InicioPrevisto *time.Time `db:"inicio_previsto"`
	Prazo          *time.Time `db:"prazo"`
	TarefaPaiID    *int       `db:"tarefa_pai_id"`
	Prioridade     *string    `db:"prioridade"`
	Complexidade   *string    `db:"complexidade"`
}

type DadosAtualizarTarefaSituacao struct {
	ID            int32   `db:"id"`
	Descricao     string  `db:"descricao"`
	EncerraTarefa *bool   `db:"encerra_tarefa"`
	Cor           *string `db:"cor"`
}

type DadosAtualizarTarefaTipo struct {
	ID        int32  `db:"id"`
	Descricao string `db:"descricao"`
}
