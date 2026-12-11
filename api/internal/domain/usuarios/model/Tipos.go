package model

import (
	"errors"
)

var ErrNaoEncontrado = errors.New("registro não encontrado em usuarios")

type DadosCriarUsuario struct {
	Nome    string `db:"nome"`
	Usuario string `db:"usuario"`
	Senha   string `db:"senha"`
}

type DadosAtualizarUsuario struct {
	Nome    string      `db:"nome"`
	Usuario string      `db:"usuario"`
	Senha   interface{} `db:"senha"`
	ID      int32       `db:"id"`
}

type DadosAtualizarUsuarioNotificacoes struct {
	Notificacoes []byte `db:"notificacoes"`
	ID           int32  `db:"id"`
}
