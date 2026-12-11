package model

import "time"

// Usuario espelha a tabela usuarios. A senha nunca é serializada.
type Usuario struct {
	ID           int32      `json:"id" db:"id"`
	Nome         string     `json:"nome" db:"nome"`
	Usuario      string     `json:"usuario" db:"usuario"`
	Notificacoes []byte     `json:"notificacoes" db:"notificacoes"`
	Senha        string     `json:"-" db:"senha"`
	CriadoEm     *time.Time `json:"criadoEm" db:"criado_em"`
	AtualizadoEm *time.Time `json:"atualizadoEm" db:"atualizado_em"`
}
