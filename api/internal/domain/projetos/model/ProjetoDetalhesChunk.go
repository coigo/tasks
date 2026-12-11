package model

import "time"

// ProjetoDetalhesChunk espelha a tabela projetos_detalhes_chunks.
type ProjetoDetalhesChunk struct {
	ID           int32       `json:"id" db:"id"`
	ProjetoID    int         `json:"projetoId" db:"projeto_id"`
	Content      string      `json:"content" db:"content"`
	HeaderPath   *string     `json:"headerPath" db:"header_path"`
	Ordem        int         `json:"ordem" db:"ordem"`
	Pesquisa     interface{} `json:"-" db:"pesquisa"`
	CriadoEm     *time.Time  `json:"criadoEm" db:"criado_em"`
	AtualizadoEm *time.Time  `json:"atualizadoEm" db:"atualizado_em"`
}

// TrechoEncontrado é um trecho do projeto com a relevância da busca.
type TrechoEncontrado struct {
	ProjetoDetalhesChunk
	Rank float32 `json:"rank" db:"rank"`
}
