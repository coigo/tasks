package model

import (
	"errors"
	"time"
)

var ErrNaoEncontrado = errors.New("registro não encontrado em fila")

type FiltroTarefasAgente struct {
	SituacaoID    *int32 `db:"situacao_id"`
	ResponsavelID *int32 `db:"responsavel_id"`
	ProjetoID     *int   `db:"projeto_id"`
	Busca         string `db:"busca"`
	Limite        int32  `db:"limite"`
}

type TarefaAgente struct {
	ID                int32   `db:"id"`
	Numero            int     `db:"numero"`
	Ano               int     `db:"ano"`
	Titulo            string  `db:"titulo"`
	Prioridade        string  `db:"prioridade"`
	Complexidade      *string `db:"complexidade"`
	ProjetoID         int     `db:"projeto_id"`
	ProjetoNome       string  `db:"projeto_nome"`
	SituacaoDescricao string  `db:"situacao_descricao"`
	ResponsavelID     *int    `db:"responsavel_id"`
}

type DadosAssumirTarefa struct {
	UsuarioID             int   `db:"usuario_id"`
	SituacaoEmAndamentoID int   `db:"situacao_em_andamento_id"`
	ID                    int32 `db:"id"`
	SituacaoDisponivelID  int   `db:"situacao_disponivel_id"`
}

type DadosConcluirTarefa struct {
	SituacaoConclusaoID   int   `db:"situacao_conclusao_id"`
	ID                    int32 `db:"id"`
	UsuarioID             int   `db:"usuario_id"`
	SituacaoEmAndamentoID int   `db:"situacao_em_andamento_id"`
}

type DadosCriarTarefaRapida struct {
	Numero               int     `db:"numero"`
	Ano                  int     `db:"ano"`
	Titulo               string  `db:"titulo"`
	Descricao            *string `db:"descricao"`
	ProjetoID            int     `db:"projeto_id"`
	CriadoPorID          int     `db:"criado_por_id"`
	SituacaoDisponivelID int     `db:"situacao_disponivel_id"`
	TipoID               int     `db:"tipo_id"`
	Prioridade           *string `db:"prioridade"`
	Complexidade         *string `db:"complexidade"`
	Pesquisa             string  `db:"pesquisa"`
}

type DadosDevolverTarefa struct {
	SituacaoDisponivelID  int   `db:"situacao_disponivel_id"`
	ID                    int32 `db:"id"`
	UsuarioID             int   `db:"usuario_id"`
	SituacaoEmAndamentoID int   `db:"situacao_em_andamento_id"`
}

type DadosListarFilaTarefas struct {
	UsuarioID            int    `db:"usuario_id"`
	SituacaoDisponivelID int    `db:"situacao_disponivel_id"`
	ProjetoID            *int   `db:"projeto_id"`
	OrdenarPor           string `db:"ordenar_por"`
}

type DadosListarFilaTarefasDeOutros struct {
	UsuarioID             int    `db:"usuario_id"`
	SituacaoEmAndamentoID int    `db:"situacao_em_andamento_id"`
	ProjetoID             *int   `db:"projeto_id"`
	OrdenarPor            string `db:"ordenar_por"`
}

type ConclusaoHoje struct {
	ID          int32      `json:"id" db:"id"`
	Titulo      string     `json:"titulo" db:"titulo"`
	ProjetoID   int        `json:"projetoId" db:"projeto_id"`
	ProjetoNome string     `json:"projetoNome" db:"projeto_nome"`
	ConcluidaEm *time.Time `json:"concluidaEm" db:"concluida_em"`
}

type DadosListarHistoricoConclusoesHoje struct {
	UsuarioID           int `db:"usuario_id"`
	SituacaoConclusaoID int `db:"situacao_conclusao_id"`
}

type DadosListarTarefasAtuaisDoUsuario struct {
	UsuarioID             int `db:"usuario_id"`
	SituacaoEmAndamentoID int `db:"situacao_em_andamento_id"`
}

type DadosAtualizarFilaConfiguracao struct {
	SituacaoEmAndamentoID *int `db:"situacao_em_andamento_id"`
	SituacaoDisponivelID  *int `db:"situacao_disponivel_id"`
	SituacaoConclusaoID   *int `db:"situacao_conclusao_id"`
}
