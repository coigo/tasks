package contratos

import (
	"errors"
	"time"
)

var ErrNaoEncontrado = errors.New("registro não encontrado em tarefas")

type DadosAtualizarTarefaAgente struct {
	ID           int32
	UsuarioID    int32
	Titulo       *string
	Descricao    *string
	Prioridade   *string
	Complexidade *string
}

type DadosContarProjetosCriadosNoPeriodo struct {
	DataInicio *time.Time
	DataFim    *time.Time
}

type DadosContarTarefasAbertasNoPeriodo struct {
	DataInicio *time.Time
	DataFim    *time.Time
}

type ResultadoContarTarefasPorSituacao struct {
	ID            int32   `json:"id"`
	Descricao     string  `json:"descricao"`
	EncerraTarefa *bool   `json:"encerraTarefa"`
	Cor           *string `json:"cor"`
	Total         int64   `json:"total"`
}

type ResultadoContarTarefasPorTipo struct {
	ID        int32  `json:"id"`
	Descricao string `json:"descricao"`
	Total     int64  `json:"total"`
}

type DadosContarTarefasEncerradasNoPeriodo struct {
	DataInicio *time.Time
	DataFim    *time.Time
}

type ResultadoContarTarefasResponsavel struct {
	ID    int32  `json:"id"`
	Nome  string `json:"nome"`
	Total int64  `json:"total"`
}

type TarefaGravada struct {
	ID             int32       `json:"id"`
	Numero         int         `json:"numero"`
	Ano            int         `json:"ano"`
	Titulo         string      `json:"titulo"`
	Descricao      *string     `json:"descricao"`
	ProjetoID      int         `json:"projetoId"`
	CriadoPorID    int         `json:"criadoPorId"`
	ResponsavelID  *int        `json:"responsavelId"`
	SituacaoID     int         `json:"situacaoId"`
	TipoID         int         `json:"tipoId"`
	InicioPrevisto *time.Time  `json:"inicioPrevisto"`
	Prazo          *time.Time  `json:"prazo"`
	TarefaPaiID    *int        `json:"tarefaPaiId"`
	Prioridade     string      `json:"prioridade"`
	Complexidade   *string     `json:"complexidade"`
	AssumidaEm     *time.Time  `json:"assumidaEm"`
	CriadoEm       *time.Time  `json:"criadoEm"`
	AtualizadoEm   *time.Time  `json:"atualizadoEm"`
	Pesquisa       interface{} `json:"pesquisa"`
}

type DadosCriarTarefa struct {
	Numero         int
	Ano            int
	Titulo         string
	Descricao      *string
	ProjetoID      int
	CriadoPorID    int
	ResponsavelID  *int
	SituacaoID     int
	TipoID         int
	InicioPrevisto *time.Time
	Prazo          *time.Time
	TarefaPaiID    *int
	Pesquisa       string
	Prioridade     *string
	Complexidade   *string
}

type Anexo struct {
	ID           int32      `json:"id"`
	TarefaID     int        `json:"tarefaId"`
	Uuid         string     `json:"uuid"`
	Nome         string     `json:"nome"`
	Local        string     `json:"local"`
	Tamanho      *int64     `json:"tamanho"`
	CriadoEm     *time.Time `json:"criadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type DadosCriarTarefaAnexo struct {
	TarefaID int
	Uuid     string
	Nome     string
	Local    string
	Tamanho  *int64
}

type ItemHistorico struct {
	ID            int32      `json:"id"`
	TarefaID      int        `json:"tarefaId"`
	Campo         string     `json:"campo"`
	ValorAnterior *string    `json:"valorAnterior"`
	ValorNovo     *string    `json:"valorNovo"`
	CriadoPorID   int        `json:"criadoPorId"`
	CriadoEm      *time.Time `json:"criadoEm"`
	AtualizadoEm  *time.Time `json:"atualizadoEm"`
	Motivo        *string    `json:"motivo"`
}

type DadosCriarTarefaHistorico struct {
	TarefaID      int
	Campo         string
	ValorAnterior *string
	ValorNovo     *string
	CriadoPorID   int
	Motivo        *string
}

type ResultadoCriarTarefaSituacao struct {
	ID            int32      `json:"id"`
	Descricao     string     `json:"descricao"`
	EncerraTarefa *bool      `json:"encerraTarefa"`
	Cor           *string    `json:"cor"`
	CriadoEm      *time.Time `json:"criadoEm"`
	AtualizadoEm  *time.Time `json:"atualizadoEm"`
}

type DadosCriarTarefaSituacao struct {
	Descricao     string
	EncerraTarefa *bool
	Cor           *string
}

type TipoTarefa struct {
	ID           int32      `json:"id"`
	Descricao    string     `json:"descricao"`
	CriadoEm     *time.Time `json:"criadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type ProjetoConsultado struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	Detalhes     *string    `json:"detalhes"`
	CriadoEm     *time.Time `json:"criadoEm"`
	DeletadoEm   *time.Time `json:"deletadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type TarefaDetalhada struct {
	ID                    int32      `json:"id"`
	Numero                int        `json:"numero"`
	Ano                   int        `json:"ano"`
	Titulo                string     `json:"titulo"`
	Descricao             *string    `json:"descricao"`
	ProjetoID             int        `json:"projetoId"`
	CriadoPorID           int        `json:"criadoPorId"`
	ResponsavelID         *int       `json:"responsavelId"`
	SituacaoID            int        `json:"situacaoId"`
	TipoID                int        `json:"tipoId"`
	InicioPrevisto        *time.Time `json:"inicioPrevisto"`
	Prazo                 *time.Time `json:"prazo"`
	TarefaPaiID           *int       `json:"tarefaPaiId"`
	Prioridade            string     `json:"prioridade"`
	Complexidade          *string    `json:"complexidade"`
	AssumidaEm            *time.Time `json:"assumidaEm"`
	CriadoEm              *time.Time `json:"criadoEm"`
	AtualizadoEm          *time.Time `json:"atualizadoEm"`
	ProjetoNome           string     `json:"projetoNome"`
	CriadoPorNome         string     `json:"criadoPorNome"`
	ResponsavelNome       *string    `json:"responsavelNome"`
	SituacaoDescricao     string     `json:"situacaoDescricao"`
	SituacaoEncerraTarefa *bool      `json:"situacaoEncerraTarefa"`
	SituacaoCor           *string    `json:"situacaoCor"`
	TipoDescricao         string     `json:"tipoDescricao"`
}

type ResultadoBuscarTarefaSituacaoPorID struct {
	ID            int32      `json:"id"`
	Descricao     string     `json:"descricao"`
	EncerraTarefa *bool      `json:"encerraTarefa"`
	Cor           *string    `json:"cor"`
	CriadoEm      *time.Time `json:"criadoEm"`
	AtualizadoEm  *time.Time `json:"atualizadoEm"`
}

type UsuarioConsultado struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	Usuario      string     `json:"usuario"`
	Notificacoes []byte     `json:"notificacoes"`
	Senha        string     `json:"senha"`
	CriadoEm     *time.Time `json:"criadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type HistoricoListagem struct {
	ID            int32      `json:"id"`
	TarefaID      int        `json:"tarefaId"`
	Campo         string     `json:"campo"`
	ValorAnterior *string    `json:"valorAnterior"`
	ValorNovo     *string    `json:"valorNovo"`
	CriadoPorID   int        `json:"criadoPorId"`
	CriadoEm      *time.Time `json:"criadoEm"`
	AtualizadoEm  *time.Time `json:"atualizadoEm"`
	Motivo        *string    `json:"motivo"`
	CriadoPorNome string     `json:"criadoPorNome"`
}

type ResultadoListarTarefaSituacoes struct {
	ID            int32      `json:"id"`
	Descricao     string     `json:"descricao"`
	EncerraTarefa *bool      `json:"encerraTarefa"`
	Cor           *string    `json:"cor"`
	CriadoEm      *time.Time `json:"criadoEm"`
	AtualizadoEm  *time.Time `json:"atualizadoEm"`
}

type TarefaMovimentada struct {
	ID                    int32      `json:"id"`
	Numero                int        `json:"numero"`
	Ano                   int        `json:"ano"`
	Titulo                string     `json:"titulo"`
	Descricao             *string    `json:"descricao"`
	ProjetoID             int        `json:"projetoId"`
	CriadoPorID           int        `json:"criadoPorId"`
	ResponsavelID         *int       `json:"responsavelId"`
	SituacaoID            int        `json:"situacaoId"`
	TipoID                int        `json:"tipoId"`
	InicioPrevisto        *time.Time `json:"inicioPrevisto"`
	Prazo                 *time.Time `json:"prazo"`
	TarefaPaiID           *int       `json:"tarefaPaiId"`
	Prioridade            string     `json:"prioridade"`
	Complexidade          *string    `json:"complexidade"`
	AssumidaEm            *time.Time `json:"assumidaEm"`
	CriadoEm              *time.Time `json:"criadoEm"`
	AtualizadoEm          *time.Time `json:"atualizadoEm"`
	ProjetoNome           string     `json:"projetoNome"`
	CriadoPorNome         string     `json:"criadoPorNome"`
	ResponsavelNome       *string    `json:"responsavelNome"`
	SituacaoDescricao     string     `json:"situacaoDescricao"`
	SituacaoEncerraTarefa *bool      `json:"situacaoEncerraTarefa"`
	SituacaoCor           *string    `json:"situacaoCor"`
	TipoDescricao         string     `json:"tipoDescricao"`
}

type DadosListarTarefasMovimentadasNoPeriodo struct {
	DataInicio    *time.Time
	DataFim       *time.Time
	ResponsavelID interface{}
}

type DadosAtualizarSituacaoTarefa struct {
	ID         int32
	SituacaoID int
}

type TarefaAtualizada struct {
	ID             int32      `json:"id"`
	Numero         int        `json:"numero"`
	Ano            int        `json:"ano"`
	Titulo         string     `json:"titulo"`
	Descricao      *string    `json:"descricao"`
	ProjetoID      int        `json:"projetoId"`
	CriadoPorID    int        `json:"criadoPorId"`
	ResponsavelID  *int       `json:"responsavelId"`
	SituacaoID     int        `json:"situacaoId"`
	TipoID         int        `json:"tipoId"`
	InicioPrevisto *time.Time `json:"inicioPrevisto"`
	Prazo          *time.Time `json:"prazo"`
	TarefaPaiID    *int       `json:"tarefaPaiId"`
	Prioridade     string     `json:"prioridade"`
	Complexidade   *string    `json:"complexidade"`
	AssumidaEm     *time.Time `json:"assumidaEm"`
	CriadoEm       *time.Time `json:"criadoEm"`
	AtualizadoEm   *time.Time `json:"atualizadoEm"`
}

type DadosAtualizarTarefa struct {
	ID             int32
	Titulo         string
	Descricao      *string
	ProjetoID      int
	ResponsavelID  *int
	SituacaoID     int
	TipoID         int
	InicioPrevisto *time.Time
	Prazo          *time.Time
	TarefaPaiID    *int
	Prioridade     *string
	Complexidade   *string
}

type ResultadoAtualizarTarefaSituacao struct {
	ID            int32      `json:"id"`
	Descricao     string     `json:"descricao"`
	EncerraTarefa *bool      `json:"encerraTarefa"`
	Cor           *string    `json:"cor"`
	CriadoEm      *time.Time `json:"criadoEm"`
	AtualizadoEm  *time.Time `json:"atualizadoEm"`
}

type DadosAtualizarTarefaSituacao struct {
	ID            int32
	Descricao     string
	EncerraTarefa *bool
	Cor           *string
}

type DadosAtualizarTarefaTipo struct {
	ID        int32
	Descricao string
}
