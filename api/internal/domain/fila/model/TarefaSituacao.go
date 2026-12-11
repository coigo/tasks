package model

import "time"

// TarefaSituacao espelha a tabela tarefas_situacoes.
type TarefaSituacao struct {
	ID            int32      `json:"id" db:"id"`
	Descricao     string     `json:"descricao" db:"descricao"`
	EncerraTarefa *bool      `json:"encerraTarefa" db:"encerra_tarefa"`
	Cor           *string    `json:"cor" db:"cor"`
	CriadoEm      *time.Time `json:"criadoEm" db:"criado_em"`
	AtualizadoEm  *time.Time `json:"atualizadoEm" db:"atualizado_em"`
}
