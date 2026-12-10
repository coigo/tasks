package service

import (
	"context"
	"fmt"

	"tasks/internal/domain/tarefas/contratos"
)

type TarefaTipoService struct {
	repository contratos.TarefaTipoRepositorio
}

func NewTarefaTipoService(repo contratos.TarefaTipoRepositorio) *TarefaTipoService {
	return &TarefaTipoService{repository: repo}
}

func (s *TarefaTipoService) Criar(ctx context.Context, descricao string) (*contratos.TipoTarefa, error) {
	if descricao == "" {
		return nil, fmt.Errorf("descricao e obrigatoria")
	}
	tipo, err := s.repository.CreateTarefaTipo(ctx, descricao)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar tipo: %w", err)
	}
	return &tipo, nil
}

func (s *TarefaTipoService) BuscarPorId(ctx context.Context, id int32) (*contratos.TipoTarefa, error) {
	tipo, err := s.repository.GetTarefaTipoById(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("tipo nao encontrado: %w", err)
	}
	return &tipo, nil
}

func (s *TarefaTipoService) Listar(ctx context.Context) ([]contratos.TipoTarefa, error) {
	return s.repository.ListTarefaTipos(ctx)
}

func (s *TarefaTipoService) Atualizar(ctx context.Context, id int32, descricao string) (*contratos.TipoTarefa, error) {
	if descricao == "" {
		return nil, fmt.Errorf("descricao e obrigatoria")
	}
	tipo, err := s.repository.UpdateTarefaTipo(ctx, contratos.DadosAtualizarTarefaTipo{
		ID:        id,
		Descricao: descricao,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao atualizar tipo: %w", err)
	}
	return &tipo, nil
}

func (s *TarefaTipoService) Remover(ctx context.Context, id int32) error {
	return s.repository.DeleteTarefaTipo(ctx, id)
}
