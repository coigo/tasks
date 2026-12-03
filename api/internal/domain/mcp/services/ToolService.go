package services

import (
	"context"
	"tasks/internal/repository"
	"tasks/internal/repository/ports"

	"github.com/jackc/pgx/v5/pgtype"
)

type ToolTask struct {
	ID         int32  `json:"id"`
	Numero     int32  `json:"numero"`
	Ano        int32  `json:"ano"`
	Titulo     string `json:"titulo"`
	Descricao  string `json:"descricao"`
	SituacaoID int32  `json:"situacaoId"`
	TipoID     int32  `json:"tipoId"`
	Prioridade string `json:"prioridade"`
}

type ToolService struct {
	tarefaRepository   ports.ITarefaRepository


}

func NewToolService( repo ports.ITarefaRepository ) *ToolService {
	return &ToolService{
		tarefaRepository: repo,
	}
}

type GetAllInput struct {
	ProjetoID int
}

type GetInput struct {
	TarefaID int
}


func (t *ToolService) GetAll(ctx context.Context, in GetAllInput) (ToolTask, error) {
	params := repository.ListTarefasParams{
		ProjetoID:         pgtype.Int4{Int32: int32(in.ProjetoID)},
	}
	
	task, err := t.tarefaRepository.ListTarefas(ctx, params)
	if err != nil {
		return ToolTask{}, err 
	}

	return ToolTask{
	
	}
	
}

func (t *ToolService) Get(ctx context.Context, in ToolTask) ([]ToolTask, error) {

}

func (t *ToolService) Create(ctx context.Context, in ToolTask) (ToolTask, error) {

}

func (t *ToolService) Update(ctx context.Context, in ToolTask) (ToolTask, error) {

}