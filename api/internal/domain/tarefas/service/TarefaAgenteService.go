package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"tasks/internal/domain/tarefas/model"
	"tasks/internal/utils"
)

func (s *TarefaService) AtualizarComoAgente(ctx context.Context, id, usuarioID int32, titulo, descricao, prioridade, complexidade string) (model.Tarefa, error) {
	var zero model.Tarefa
	if id <= 0 {
		return zero, fmt.Errorf("%w: id é obrigatório", utils.ErrParametroInvalido)
	}
	titulo = strings.TrimSpace(titulo)
	if utf8.RuneCountInString(titulo) > 255 {
		return zero, fmt.Errorf("%w: título deve ter no máximo 255 caracteres", utils.ErrParametroInvalido)
	}
	dados := model.DadosAtualizarTarefaAgente{
		ID:           id,
		UsuarioID:    usuarioID,
		Titulo:       ptrNaoVazio(titulo),
		Descricao:    ptrNaoVazio(utils.NormalizarDescricaoHtml(descricao)),
		Prioridade:   ptrNaoVazio(strings.TrimSpace(prioridade)),
		Complexidade: ptrNaoVazio(strings.TrimSpace(complexidade)),
	}
	if _, _, err := ValidarAtributosFila(AtributosFila{Prioridade: dados.Prioridade, Complexidade: dados.Complexidade}, false); err != nil {
		return zero, fmt.Errorf("%w: %s", utils.ErrParametroInvalido, err)
	}
	if dados.Titulo == nil && dados.Descricao == nil && dados.Prioridade == nil && dados.Complexidade == nil {
		return zero, fmt.Errorf("%w: informe ao menos um campo para atualizar", utils.ErrParametroInvalido)
	}
	tarefa, err := s.tarefaRepository.AtualizarTarefaAgente(ctx, dados)
	if !errors.Is(err, model.ErrNaoEncontrado) {
		return tarefa, err
	}
	if _, err := s.tarefaRepository.GetTarefaById(ctx, id); err != nil {
		if errors.Is(err, model.ErrNaoEncontrado) {
			return zero, utils.ErrTarefaNaoEncontrada
		}
		return zero, err
	}
	return zero, utils.ErrTarefaJaAssumida
}
