package model

// FiltroListagem usa zero nos IDs e texto vazio para filtros ausentes.
type FiltroListagem struct {
	ResponsavelID     int    `db:"responsavel_id"`
	SituacaoID        int    `db:"situacao_id"`
	TipoID            int    `db:"tipo_id"`
	ProjetoID         int    `db:"projeto_id"`
	Busca             string `db:"busca"`
	IncluirEncerradas bool   `db:"incluir_encerradas"`
}
