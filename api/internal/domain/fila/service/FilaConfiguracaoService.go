package service

import (
	"context"
	"errors"
	"fmt"

	"tasks/internal/domain/fila/contratos"

)

// ErrFilaConfiguracaoInvalida indica que as situações informadas violam as regras da configuração da fila.
var ErrFilaConfiguracaoInvalida = errors.New("configuracao da fila invalida")

type FilaConfiguracaoService struct {
	repository         contratos.FilaConfiguracaoRepositorio
	situacaoRepository contratos.TarefaSituacaoRepositorio
}

func NewFilaConfiguracaoService(repo contratos.FilaConfiguracaoRepositorio, situacaoRepo contratos.TarefaSituacaoRepositorio) *FilaConfiguracaoService {
	return &FilaConfiguracaoService{repository: repo, situacaoRepository: situacaoRepo}
}

func (s *FilaConfiguracaoService) Buscar(ctx context.Context) (*contratos.Configuracao, error) {
	cfg, err := s.repository.GetFilaConfiguracao(ctx)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar configuracao da fila: %w", err)
	}
	return &cfg, nil
}

// Atualizar valida e persiste as situações da fila. Os três IDs são obrigatórios e distintos;
// a situação de conclusão deve encerrar a tarefa e as demais não.
func (s *FilaConfiguracaoService) Atualizar(ctx context.Context, emAndamentoID, disponivelID, conclusaoID int32) (*contratos.Configuracao, error) {
	if emAndamentoID == disponivelID || emAndamentoID == conclusaoID || disponivelID == conclusaoID {
		return nil, fmt.Errorf("%w: as tres situacoes devem ser distintas", ErrFilaConfiguracaoInvalida)
	}

	regras := []struct {
		nome    string
		id      int32
		encerra bool
	}{
		{"em andamento", emAndamentoID, false},
		{"disponivel", disponivelID, false},
		{"conclusao", conclusaoID, true},
	}
	for _, r := range regras {
		sit, err := s.situacaoRepository.GetTarefaSituacaoById(ctx, r.id)
		if err != nil {
			if errors.Is(err, contratos.ErrNaoEncontrado) {
				return nil, fmt.Errorf("%w: situacao de %s nao encontrada", ErrFilaConfiguracaoInvalida, r.nome)
			}
			return nil, fmt.Errorf("erro ao buscar situacao de %s: %w", r.nome, err)
		}
		if sit.EncerraTarefa == nil || *sit.EncerraTarefa != r.encerra {
			if r.encerra {
				return nil, fmt.Errorf("%w: a situacao de conclusao deve encerrar a tarefa", ErrFilaConfiguracaoInvalida)
			}
			return nil, fmt.Errorf("%w: a situacao %s nao pode encerrar a tarefa", ErrFilaConfiguracaoInvalida, r.nome)
		}
	}

	emAndamento, disponivel, conclusao := int(emAndamentoID), int(disponivelID), int(conclusaoID)
	cfg, err := s.repository.UpdateFilaConfiguracao(ctx, contratos.DadosAtualizarFilaConfiguracao{
		SituacaoEmAndamentoID: &emAndamento,
		SituacaoDisponivelID:  &disponivel,
		SituacaoConclusaoID:   &conclusao,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao atualizar configuracao da fila: %w", err)
	}
	return &cfg, nil
}
