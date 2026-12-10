package service

import (
	"context"

	"tasks/internal/domain/tarefas/contratos"
)

type HistoricoTarefa struct {
	TarefaID      int32
	CriadoPorID   int32
	Campo         string
	ValorAnterior *string
	ValorNovo     *string
	Motivo        *string
}

type TarefaHistoricoService struct {
	historicoRepository contratos.TarefaHistoricoRepositorio
}

func NewTarefaHistoricoService(historicoRepo contratos.TarefaHistoricoRepositorio) *TarefaHistoricoService {
	return &TarefaHistoricoService{
		historicoRepository: historicoRepo,
	}
}

func (s *TarefaHistoricoService) ListarPorTarefa(ctx context.Context, tarefaID int32) ([]contratos.HistoricoListagem, error) {
	return s.historicoRepository.ListTarefaHistoricoByTarefa(ctx, int(tarefaID))
}

// Registrar registra o histórico sem motivo, ignorando in.Motivo.
func (s *TarefaHistoricoService) Registrar(ctx context.Context, in HistoricoTarefa) error {
	in.Motivo = nil
	return s.RegistrarComMotivo(ctx, in)
}

// RegistrarComMotivo registra o histórico com um motivo opcional (nil = sem motivo).
func (s *TarefaHistoricoService) RegistrarComMotivo(ctx context.Context, in HistoricoTarefa) error {
	_, err := s.historicoRepository.CreateTarefaHistorico(ctx, contratos.DadosCriarTarefaHistorico{
		TarefaID:      int(in.TarefaID),
		Campo:         in.Campo,
		ValorAnterior: in.ValorAnterior,
		ValorNovo:     in.ValorNovo,
		CriadoPorID:   int(in.CriadoPorID),
		Motivo:        in.Motivo,
	})
	return err
}
