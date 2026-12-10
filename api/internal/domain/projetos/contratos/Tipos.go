package contratos

import (
	"errors"
	"time"
)

var ErrNaoEncontrado = errors.New("registro não encontrado em projetos")

type ProjetoCriado struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	CriadoEm     *time.Time `json:"criadoEm"`
	DeletadoEm   *time.Time `json:"deletadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type TrechoProjeto struct {
	ID           int32       `json:"id"`
	ProjetoID    int         `json:"projetoId"`
	Content      string      `json:"content"`
	HeaderPath   *string     `json:"headerPath"`
	Ordem        int         `json:"ordem"`
	Pesquisa     interface{} `json:"pesquisa"`
	CriadoEm     *time.Time  `json:"criadoEm"`
	AtualizadoEm *time.Time  `json:"atualizadoEm"`
}

type DadosCriarProjetoDetalhesChunk struct {
	ProjetoID  int
	Content    string
	HeaderPath *string
	Ordem      int
}

type ProjetoDetalhado struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	Detalhes     *string    `json:"detalhes"`
	CriadoEm     *time.Time `json:"criadoEm"`
	DeletadoEm   *time.Time `json:"deletadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type ProjetoListado struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	CriadoEm     *time.Time `json:"criadoEm"`
	DeletadoEm   *time.Time `json:"deletadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type TrechoEncontrado struct {
	ID           int32       `json:"id"`
	ProjetoID    int         `json:"projetoId"`
	Content      string      `json:"content"`
	HeaderPath   *string     `json:"headerPath"`
	Ordem        int         `json:"ordem"`
	Pesquisa     interface{} `json:"pesquisa"`
	CriadoEm     *time.Time  `json:"criadoEm"`
	AtualizadoEm *time.Time  `json:"atualizadoEm"`
	Rank         float32     `json:"rank"`
}

type DadosBuscarProjetoDetalhesChunks struct {
	Prompt    string
	ProjetoID int
	Limite    int32
}

type ProjetoAtualizado struct {
	ID           int32      `json:"id"`
	Nome         string     `json:"nome"`
	CriadoEm     *time.Time `json:"criadoEm"`
	DeletadoEm   *time.Time `json:"deletadoEm"`
	AtualizadoEm *time.Time `json:"atualizadoEm"`
}

type DadosAtualizarProjeto struct {
	ID   int32
	Nome string
}

type DadosAtualizarProjetoDetalhes struct {
	ID       int32
	Detalhes *string
}

type DadosTrechoEmLote struct {
	ProjetoID  int
	Content    string
	HeaderPath *string
	Ordem      int
}
