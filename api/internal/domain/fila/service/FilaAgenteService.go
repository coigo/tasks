package service

import (
	"context"
	"fmt"
	"strings"

	"tasks/internal/domain/fila/contratos"
	"tasks/internal/utils"
)

func (s *FilaService) ListarParaAgente(ctx context.Context, usuarioID, projetoID int32, status, busca string, limite int32) ([]contratos.TarefaAgente, error) {
	if limite <= 0 {
		limite = 20
	}
	filtro := contratos.FiltroTarefasAgente{
		ProjetoID: ptrProjeto(projetoID),
		Busca:     strings.TrimSpace(busca),
		Limite:    min(limite, 50),
	}
	switch strings.TrimSpace(status) {
	case "", "disponiveis":
		cfg, err := s.carregarConfiguracao(ctx)
		if err != nil {
			return nil, err
		}
		filtro.SituacaoID = &cfg.DisponivelID
	case "minhas":
		filtro.ResponsavelID = &usuarioID
	case "abertas":
	default:
		return nil, fmt.Errorf("%w: status deve ser disponiveis, minhas ou abertas", utils.ErrParametroInvalido)
	}
	return s.tarefaRepository.ListarTarefasAgente(ctx, filtro)
}
