package contratos

import "time"

// FiltroListagem usa zero nos IDs e texto vazio para filtros ausentes.
type FiltroListagem struct {
	ResponsavelID     int
	SituacaoID        int
	TipoID            int
	ProjetoID         int
	Busca             string
	IncluirEncerradas bool
}

type TarefaListada struct {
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
