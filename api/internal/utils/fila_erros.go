package utils

import (
	"errors"
	"net/http"
)

// Erros sentinela das operações de fila. Os serviços devem retorná-los
// (diretamente ou embrulhados com fmt.Errorf("...: %w", err)).
var (
	ErrConfiguracaoFilaIncompleta = errors.New("a configuração da fila está incompleta: designe as situações Em Andamento, Disponível e Conclusão")
	ErrUsuarioJaPossuiTarefaAtual = errors.New("o usuário já possui uma tarefa atual")
	ErrTarefaNaoEncontrada        = errors.New("tarefa não encontrada")
	ErrTarefaNaoPertenceAoUsuario = errors.New("a tarefa não pertence ao usuário")
	ErrTarefaJaAssumida           = errors.New("a tarefa já foi assumida por outro usuário")
	ErrTarefaJaEncerrada          = errors.New("a tarefa já está em uma situação de encerramento")
	ErrSituacaoInesperada         = errors.New("a tarefa não está na situação esperada para esta operação")
	ErrParametroInvalido          = errors.New("parâmetro inválido")
)

// MapFilaError converte um erro de negócio da fila em status HTTP e mensagem.
// Erros desconhecidos retornam 500.
func MapFilaError(err error) (int, string) {
	switch {
	case err == nil:
		return http.StatusOK, ""
	case errors.Is(err, ErrConfiguracaoFilaIncompleta):
		return http.StatusUnprocessableEntity, err.Error()
	case errors.Is(err, ErrTarefaNaoEncontrada):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, ErrTarefaNaoPertenceAoUsuario):
		return http.StatusForbidden, err.Error()
	case errors.Is(err, ErrUsuarioJaPossuiTarefaAtual),
		errors.Is(err, ErrTarefaJaAssumida),
		errors.Is(err, ErrTarefaJaEncerrada),
		errors.Is(err, ErrSituacaoInesperada):
		return http.StatusConflict, err.Error()
	case errors.Is(err, ErrParametroInvalido):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, err.Error()
	}
}
