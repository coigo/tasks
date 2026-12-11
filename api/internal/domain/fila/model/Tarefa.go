package model

import "time"

// Tarefa espelha a tabela tarefas.
type Tarefa struct {
	ID             int32       `json:"id" db:"id"`
	Numero         int         `json:"numero" db:"numero"`
	Ano            int         `json:"ano" db:"ano"`
	Titulo         string      `json:"titulo" db:"titulo"`
	Descricao      *string     `json:"descricao" db:"descricao"`
	ProjetoID      int         `json:"projetoId" db:"projeto_id"`
	CriadoPorID    int         `json:"criadoPorId" db:"criado_por_id"`
	ResponsavelID  *int        `json:"responsavelId" db:"responsavel_id"`
	SituacaoID     int         `json:"situacaoId" db:"situacao_id"`
	TipoID         int         `json:"tipoId" db:"tipo_id"`
	InicioPrevisto *time.Time  `json:"inicioPrevisto" db:"inicio_previsto"`
	Prazo          *time.Time  `json:"prazo" db:"prazo"`
	TarefaPaiID    *int        `json:"tarefaPaiId" db:"tarefa_pai_id"`
	Prioridade     string      `json:"prioridade" db:"prioridade"`
	Complexidade   *string     `json:"complexidade" db:"complexidade"`
	AssumidaEm     *time.Time  `json:"assumidaEm" db:"assumida_em"`
	CriadoEm       *time.Time  `json:"criadoEm" db:"criado_em"`
	AtualizadoEm   *time.Time  `json:"atualizadoEm" db:"atualizado_em"`
	Pesquisa       interface{} `json:"-" db:"pesquisa"`
}

// TarefaDetalhada é a tarefa com os nomes das tabelas relacionadas.
type TarefaDetalhada struct {
	Tarefa
	ProjetoNome           string  `json:"projetoNome" db:"projeto_nome"`
	CriadoPorNome         string  `json:"criadoPorNome" db:"criado_por_nome"`
	ResponsavelNome       *string `json:"responsavelNome" db:"responsavel_nome"`
	SituacaoDescricao     string  `json:"situacaoDescricao" db:"situacao_descricao"`
	SituacaoEncerraTarefa *bool   `json:"situacaoEncerraTarefa" db:"situacao_encerra_tarefa"`
	SituacaoCor           *string `json:"situacaoCor" db:"situacao_cor"`
	TipoDescricao         string  `json:"tipoDescricao" db:"tipo_descricao"`
}
