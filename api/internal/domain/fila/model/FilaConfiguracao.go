package model

// FilaConfiguracao espelha a tabela fila_configuracao.
type FilaConfiguracao struct {
	ID                    int16 `json:"id" db:"id"`
	SituacaoEmAndamentoID *int  `json:"situacaoEmAndamentoId" db:"situacao_em_andamento_id"`
	SituacaoDisponivelID  *int  `json:"situacaoDisponivelId" db:"situacao_disponivel_id"`
	SituacaoConclusaoID   *int  `json:"situacaoConclusaoId" db:"situacao_conclusao_id"`
}
