package service

import (
	"context"
	"tasks/internal/domain/tarefas/repository"

	"github.com/jackc/pgx/v5/pgtype"
)

type HistoricoTarefa struct {
	TarefaID 		int32
	CriadoPorID 	int32
	Campo 			string 
	ValorAnterior 	*string
	ValorNovo 		*string
	Motivo 			*string
}

type TarefaHistoricoService struct {
	historicoRepository repository.ITarefaHistoricoRepository
}

func NewTarefaHistoricoService(historicoRepo repository.ITarefaHistoricoRepository) *TarefaHistoricoService {
	return &TarefaHistoricoService{
		historicoRepository: historicoRepo,
	}
}

func (s *TarefaHistoricoService) ListarPorTarefa(ctx context.Context, tarefaID int32) ([]repository.ListTarefaHistoricoByTarefaRow, error) {
	return s.historicoRepository.ListTarefaHistoricoByTarefa(ctx, tarefaID)
}

func (s *TarefaHistoricoService) Registrar(ctx context.Context, in HistoricoTarefa) error {
	return s.RegistrarComMotivo(ctx, in.TarefaID, in.CriadoPorID, in.Campo, in.ValorAnterior, in.ValorNovo, nil)
}

// RegistrarComMotivo registra o histórico com um motivo opcional (nil = sem motivo).
func (s *TarefaHistoricoService) RegistrarComMotivo(ctx context.Context, in HistoricoTarefa) error {
	var anterior, novo, motivoTexto pgtype.Text
	if in.Motivo != nil {
		motivoTexto = pgtype.Text{String: *in.Motivo, Valid: true}
	}

	if in.ValorAnterior != nil {
		anterior = pgtype.Text{String: *in.ValorAnterior, Valid: true}
	}
	if in.ValorNovo != nil {
		novo = pgtype.Text{String: *in.ValorNovo, Valid: true}
	}

	_, err := s.historicoRepository.CreateTarefaHistorico(ctx, repository.CreateTarefaHistoricoParams{
		TarefaID:      in.TarefaID,
		Campo:         in.Campo,
		ValorAnterior: in.Anterior,
		ValorNovo:     in.Novo,
		CriadoPorID:   in.CriadoPorID,
		Motivo:        in.MotivoTexto,
	})
	return err
}
