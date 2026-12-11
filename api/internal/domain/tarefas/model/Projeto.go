package model

import "time"

// Projeto espelha a tabela projetos.
type Projeto struct {
	ID           int32      `json:"id" db:"id"`
	Nome         string     `json:"nome" db:"nome"`
	Detalhes     *string    `json:"detalhes" db:"detalhes"`
	CriadoEm     *time.Time `json:"criadoEm" db:"criado_em"`
	DeletadoEm   *time.Time `json:"deletadoEm" db:"deletado_em"`
	AtualizadoEm *time.Time `json:"atualizadoEm" db:"atualizado_em"`
}
