package contratos

import (
	"errors"
	"time"
)

var ErrNaoEncontrado = errors.New("registro não encontrado em usuarios")

type UsuarioCriado struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	Usuario      string     `json:"usuario"`
	CriadoEm     *time.Time `json:"criadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type DadosCriarUsuario struct {
	Nome    string
	Usuario string
	Senha   string
}

type UsuarioConsultado struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	Usuario      string     `json:"usuario"`
	Notificacoes []byte     `json:"notificacoes"`
	Senha        string     `json:"senha"`
	CriadoEm     *time.Time `json:"criadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type UsuarioPorLogin struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	Usuario      string     `json:"usuario"`
	Senha        string     `json:"senha"`
	CriadoEm     *time.Time `json:"criadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type UsuarioListado struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	Usuario      string     `json:"usuario"`
	CriadoEm     *time.Time `json:"criadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type UsuarioAtualizado struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	Usuario      string     `json:"usuario"`
	CriadoEm     *time.Time `json:"criadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type DadosAtualizarUsuario struct {
	Nome    string
	Usuario string
	Senha   interface{}
	ID      int32
}

type DadosAtualizarUsuarioNotificacoes struct {
	Notificacoes []byte
	ID           int32
}
