package repository

import (
	"context"
)

type ITarefaRepository interface {
	ListTarefas(ctx context.Context, arg ListTarefasParams) ([]ListTarefasRow, error)
}

// Garante em tempo de compilação que o código gerado pelo sqlc implementa as interfaces do domínio.
var (
	_ ITarefaRepository = (*Queries)(nil)
)
