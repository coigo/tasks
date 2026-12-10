package contratos

import (
	"errors"
	"time"
)

var ErrNaoEncontrado = errors.New("registro não encontrado em auth")

type UsuarioAutenticado struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	Usuario      string     `json:"usuario"`
	Notificacoes []byte     `json:"notificacoes"`
	Senha        string     `json:"senha"`
	CriadoEm     *time.Time `json:"criadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type CredenciaisUsuario struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	Usuario      string     `json:"usuario"`
	Senha        string     `json:"senha"`
	CriadoEm     *time.Time `json:"criadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}
