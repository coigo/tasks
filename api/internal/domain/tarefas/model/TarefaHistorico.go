package model

import "time"

// TarefaHistorico espelha a tabela tarefas_historico.
type TarefaHistorico struct {
	ID            int32      `json:"id" db:"id"`
	TarefaID      int        `json:"tarefaId" db:"tarefa_id"`
	Campo         string     `json:"campo" db:"campo"`
	ValorAnterior *string    `json:"valorAnterior" db:"valor_anterior"`
	ValorNovo     *string    `json:"valorNovo" db:"valor_novo"`
	CriadoPorID   int        `json:"criadoPorId" db:"criado_por_id"`
	CriadoEm      *time.Time `json:"criadoEm" db:"criado_em"`
	AtualizadoEm  *time.Time `json:"atualizadoEm" db:"atualizado_em"`
	Motivo        *string    `json:"motivo" db:"motivo"`
}

// HistoricoListagem é o histórico com o nome de quem alterou.
type HistoricoListagem struct {
	TarefaHistorico
	CriadoPorNome string `json:"criadoPorNome" db:"criado_por_nome"`
}
