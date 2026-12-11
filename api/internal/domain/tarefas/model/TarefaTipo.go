package model

import "time"

// TarefaTipo espelha a tabela tarefas_tipo.
type TarefaTipo struct {
	ID           int32      `json:"id" db:"id"`
	Descricao    string     `json:"descricao" db:"descricao"`
	CriadoEm     *time.Time `json:"criadoEm" db:"criado_em"`
	AtualizadoEm *time.Time `json:"atualizadoEm" db:"atualizado_em"`
}
