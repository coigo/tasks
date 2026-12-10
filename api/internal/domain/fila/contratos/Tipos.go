package contratos

import (
	"errors"
	"time"
)

var ErrNaoEncontrado = errors.New("registro não encontrado em fila")

type FiltroTarefasAgente struct {
	SituacaoID    *int32
	ResponsavelID *int32
	ProjetoID     *int
	Busca         string
	Limite        int32
}

type TarefaAgente struct {
	ID                int32
	Numero            int
	Ano               int
	Titulo            string
	Prioridade        string
	Complexidade      *string
	ProjetoID         int
	ProjetoNome       string
	SituacaoDescricao string
	ResponsavelID     *int
}

type ResultadoAssumirTarefa struct {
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

type DadosAssumirTarefa struct {
	UsuarioID             int
	SituacaoEmAndamentoID int
	ID                    int32
	SituacaoDisponivelID  int
}

type ResultadoConcluirTarefa struct {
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

type DadosConcluirTarefa struct {
	SituacaoConclusaoID   int
	ID                    int32
	UsuarioID             int
	SituacaoEmAndamentoID int
}

type TarefaRapida struct {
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

type DadosCriarTarefaRapida struct {
	Numero               int
	Ano                  int
	Titulo               string
	Descricao            *string
	ProjetoID            int
	CriadoPorID          int
	SituacaoDisponivelID int
	TipoID               int
	Prioridade           *string
	Complexidade         *string
	Pesquisa             string
}

type ResultadoDevolverTarefa struct {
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

type DadosDevolverTarefa struct {
	SituacaoDisponivelID  int
	ID                    int32
	UsuarioID             int
	SituacaoEmAndamentoID int
}

type Configuracao struct {
	ID                    int16 `json:"id"`
	SituacaoEmAndamentoID *int  `json:"situacaoEmAndamentoId"`
	SituacaoDisponivelID  *int  `json:"situacaoDisponivelId"`
	SituacaoConclusaoID   *int  `json:"situacaoConclusaoId"`
}

type ProjetoConsultado struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	Detalhes     *string    `json:"detalhes"`
	CriadoEm     *time.Time `json:"criadoEm"`
	DeletadoEm   *time.Time `json:"deletadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type TarefaConsultada struct {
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

type SituacaoConsultada struct {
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

type TarefaDisponivel struct {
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

type DadosListarFilaTarefas struct {
	UsuarioID            int
	SituacaoDisponivelID int
	ProjetoID            *int
	OrdenarPor           string
}

type TarefaDeOutroUsuario struct {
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

type DadosListarFilaTarefasDeOutros struct {
	UsuarioID             int
	SituacaoEmAndamentoID int
	ProjetoID             *int
	OrdenarPor            string
}

type ConclusaoHoje struct {
	ID          int32      `json:"id"`
	Titulo      string     `json:"titulo"`
	ProjetoID   int        `json:"projetoId"`
	ProjetoNome string     `json:"projetoNome"`
	ConcluidaEm *time.Time `json:"concluidaEm"`
}

type DadosListarHistoricoConclusoesHoje struct {
	UsuarioID           int
	SituacaoConclusaoID int
}

type TipoTarefa struct {
	ID           int32      `json:"id"`
	Descricao    string     `json:"descricao"`
	CriadoEm     *time.Time `json:"criadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type TarefaAtual struct {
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

type DadosListarTarefasAtuaisDoUsuario struct {
	UsuarioID             int
	SituacaoEmAndamentoID int
}

type DadosAtualizarFilaConfiguracao struct {
	SituacaoEmAndamentoID *int
	SituacaoDisponivelID  *int
	SituacaoConclusaoID   *int
}
