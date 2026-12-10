package service

import (
	"context"
	"fmt"

	"tasks/internal/domain/tarefas/contratos"
	"tasks/internal/utils"
	"time"

)

type RelatorioService struct {
	tarefaRepository contratos.TarefaRepositorio
}

func NewRelatorioService(repo contratos.TarefaRepositorio) *RelatorioService {
	return &RelatorioService{tarefaRepository: repo}
}

func (s *RelatorioService) TarefasMovimentadasNoPeriodo(ctx context.Context, dataInicio, dataFim time.Time, responsavelID int32) ([]contratos.TarefaMovimentada, error) {
	if dataInicio.IsZero() || dataFim.IsZero() {
		return nil, fmt.Errorf("data inicio e data fim sao obrigatorias")
	}

	params := contratos.DadosListarTarefasMovimentadasNoPeriodo{
		DataInicio:    &dataInicio,
		DataFim:       &dataFim,
		ResponsavelID: responsavelID,
	}

	return s.tarefaRepository.ListTarefasMovimentadasNoPeriodo(ctx, params)
}

func (s *RelatorioService) Home(ctx context.Context) (map[string]interface{}, error) {
	porSituacao, err := s.tarefaRepository.CountTarefasBySituacao(ctx)
	if err != nil {
		return nil, err
	}
	porTipo, err := s.tarefaRepository.CountTarefasByTipo(ctx)
	if err != nil {
		return nil, err
	}
	porResponsavel, err := s.tarefaRepository.CountTarefasResponsavel(ctx)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"por_situacao":    utils.EnsureList(porSituacao),
		"por_tipo":        utils.EnsureList(porTipo),
		"por_responsavel": utils.EnsureList(porResponsavel),
	}, nil
}
