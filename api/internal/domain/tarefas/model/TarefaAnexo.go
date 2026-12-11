package model

import "time"

// TarefaAnexo espelha a tabela tarefas_anexos.
type TarefaAnexo struct {
	ID           int32      `json:"id" db:"id"`
	TarefaID     int        `json:"tarefaId" db:"tarefa_id"`
	Uuid         string     `json:"uuid" db:"uuid"`
	Nome         string     `json:"nome" db:"nome"`
	Local        string     `json:"local" db:"local"`
	Tamanho      *int64     `json:"tamanho" db:"tamanho"`
	CriadoEm     *time.Time `json:"criadoEm" db:"criado_em"`
	AtualizadoEm *time.Time `json:"atualizadoEm" db:"atualizado_em"`
}
