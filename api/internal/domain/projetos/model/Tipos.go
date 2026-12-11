package model

import (
	"errors"
)

var ErrNaoEncontrado = errors.New("registro não encontrado em projetos")

type DadosCriarProjetoDetalhesChunk struct {
	ProjetoID  int     `db:"projeto_id"`
	Content    string  `db:"content"`
	HeaderPath *string `db:"header_path"`
	Ordem      int     `db:"ordem"`
}

type DadosBuscarProjetoDetalhesChunks struct {
	Prompt    string `db:"prompt"`
	ProjetoID int    `db:"projeto_id"`
	Limite    int32  `db:"limite"`
}

type DadosAtualizarProjeto struct {
	ID   int32  `db:"id"`
	Nome string `db:"nome"`
}

type DadosAtualizarProjetoDetalhes struct {
	ID       int32   `db:"id"`
	Detalhes *string `db:"detalhes"`
}

type DadosTrechoEmLote struct {
	ProjetoID  int     `db:"projeto_id"`
	Content    string  `db:"content"`
	HeaderPath *string `db:"header_path"`
	Ordem      int     `db:"ordem"`
}
