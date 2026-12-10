package service

import (
	"context"
	"fmt"
	"io"

	"tasks/internal/domain/tarefas/contratos"
	"tasks/internal/storage"
	"time"

)

type TarefaAnexoService struct {
	anexoRepository contratos.TarefaAnexoRepositorio
	storage         storage.ArquivoStorage
}

func NewTarefaAnexoService(repo contratos.TarefaAnexoRepositorio, st storage.ArquivoStorage) *TarefaAnexoService {
	return &TarefaAnexoService{
		anexoRepository: repo,
		storage:         st,
	}
}

func (s *TarefaAnexoService) UploadTemp(ctx context.Context, nome string, conteudo io.Reader) (string, error) {
	return s.storage.UploadTemp(ctx, nome, conteudo)
}

func (s *TarefaAnexoService) ConfirmarAnexos(ctx context.Context, tarefaID int32, uuids []string) ([]contratos.Anexo, error) {
	var anexos []contratos.Anexo
	for _, uuid := range uuids {
		local, err := s.storage.MoverTempParaTarefa(ctx, uuid, tarefaID)
		if err != nil {
			return nil, err
		}

		anexo, err := s.anexoRepository.CreateTarefaAnexo(ctx, contratos.DadosCriarTarefaAnexo{
			TarefaID: int(tarefaID),
			Uuid:     uuid,
			Nome:     uuid,
			Local:    local,
			Tamanho:  nil,
		})
		if err != nil {
			return nil, fmt.Errorf("erro ao salvar anexo no banco: %w", err)
		}
		anexos = append(anexos, anexo)
	}
	return anexos, nil
}

func (s *TarefaAnexoService) FinalizarAnexos(ctx context.Context, tarefaID int32, uuids []string, nomes []string) error {
	for i, uuid := range uuids {
		local, err := s.storage.MoverTempParaTarefa(ctx, uuid, tarefaID)
		if err != nil {
			return err
		}

		nome := uuid
		if i < len(nomes) && nomes[i] != "" {
			nome = nomes[i]
		}

		_, err = s.anexoRepository.CreateTarefaAnexo(ctx, contratos.DadosCriarTarefaAnexo{
			TarefaID: int(tarefaID),
			Uuid:     uuid,
			Nome:     nome,
			Local:    local,
			Tamanho:  nil,
		})
		if err != nil {
			return fmt.Errorf("erro ao salvar anexo no banco: %w", err)
		}
	}
	return nil
}

func (s *TarefaAnexoService) ListarPorTarefa(ctx context.Context, tarefaID int32) ([]contratos.Anexo, error) {
	return s.anexoRepository.ListTarefaAnexosByTarefa(ctx, int(tarefaID))
}

func (s *TarefaAnexoService) GerarURL(ctx context.Context, anexoID int32) (string, *contratos.Anexo, error) {
	anexo, err := s.anexoRepository.GetTarefaAnexoById(ctx, anexoID)
	if err != nil {
		return "", nil, fmt.Errorf("anexo nao encontrado: %w", err)
	}

	url, err := s.storage.GerarURLAssinada(ctx, anexo.Local, time.Minute * 15)
	if err != nil {
		return "", nil, err
	}
	return url, &anexo, nil
}

func (s *TarefaAnexoService) Remover(ctx context.Context, anexoID int32) error {
	anexo, err := s.anexoRepository.GetTarefaAnexoById(ctx, anexoID)
	if err != nil {
		return err
	}

	if remover, ok := s.storage.(interface{ RemoverArquivo(context.Context, string) error }); ok {
		if err := remover.RemoverArquivo(ctx, anexo.Local); err != nil {
			return err
		}
	}

	return s.anexoRepository.DeleteTarefaAnexo(ctx, anexoID)
}
