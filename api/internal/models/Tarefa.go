package models

import "time"

type Tarefa struct {
	Id                uint `gorm:"primaryKey"`
	Numero            int
	Ano               int
	Descricao         string
	CriadoPor         Usuario
	Responsavel       *Usuario   `json:"responsavel,omitempty"` // opcional: tarefa pode estar sem responsável
	ResponsavelID     *int       `json:"responsavelId"`
	Prioridade        string     `json:"prioridade"`
	Complexidade      *string    `json:"complexidade"`
	AssumidaEm        *time.Time `json:"assumidaEm"`
	Situacao          TarefaSituacao
	Tipo              TarefaTipo
	TarefaPaiID       *int
	CriadoEm          time.Time //date
}

func (Tarefa) TableName() string {
	return "tarefas"
}
