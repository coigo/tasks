package service

import (
	"context"
	"fmt"

	"tasks/internal/domain/tarefas/contratos"
)

type TarefaSituacaoService struct {
	repository contratos.TarefaSituacaoRepositorio
}

func NewTarefaSituacaoService(repo contratos.TarefaSituacaoRepositorio) *TarefaSituacaoService {
	return &TarefaSituacaoService{repository: repo}
}

func (s *TarefaSituacaoService) Criar(ctx context.Context, descricao string, encerraTarefa bool, cor string) (*contratos.ResultadoCriarTarefaSituacao, error) {
	if descricao == "" {
		return nil, fmt.Errorf("descricao e obrigatoria")
	}
	if cor == "" {
		cor = "gray"
	}
	situacao, err := s.repository.CreateTarefaSituacao(ctx, contratos.DadosCriarTarefaSituacao{
		Descricao:     descricao,
		EncerraTarefa: &encerraTarefa,
		Cor:           &cor,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao criar situacao: %w", err)
	}
	return &situacao, nil
}

func (s *TarefaSituacaoService) BuscarPorId(ctx context.Context, id int32) (*contratos.ResultadoBuscarTarefaSituacaoPorID, error) {
	situacao, err := s.repository.GetTarefaSituacaoById(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("situacao nao encontrada: %w", err)
	}
	return &situacao, nil
}

func (s *TarefaSituacaoService) Listar(ctx context.Context) ([]contratos.ResultadoListarTarefaSituacoes, error) {
	return s.repository.ListTarefaSituacoes(ctx)
}

func (s *TarefaSituacaoService) Atualizar(ctx context.Context, id int32, descricao string, encerraTarefa bool, cor string) (*contratos.ResultadoAtualizarTarefaSituacao, error) {
	if descricao == "" {
		return nil, fmt.Errorf("descricao e obrigatoria")
	}
	situacao, err := s.repository.UpdateTarefaSituacao(ctx, contratos.DadosAtualizarTarefaSituacao{
		ID:            id,
		Descricao:     descricao,
		EncerraTarefa: &encerraTarefa,
		Cor:           &cor,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao atualizar situacao: %w", err)
	}
	return &situacao, nil
}

func (s *TarefaSituacaoService) Remover(ctx context.Context, id int32) error {
	return s.repository.DeleteTarefaSituacao(ctx, id)
}
