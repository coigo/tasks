package repository

import (
	"context"
	_ "embed"

	"tasks/internal/database"
	"tasks/internal/domain/fila/model"
)

//go:embed queries.sql
var consultasSQL string

type Repositorio struct {
	consultas database.Consultas
}

func (r *Repositorio) ListarTarefasAgente(ctx context.Context, filtro model.FiltroTarefasAgente) ([]model.TarefaAgente, error) {
	return database.Listar[model.TarefaAgente](r.consultas, ctx, "ListarTarefasAgente", filtro)
}

var (
	_ model.TarefaRepositorio           = (*Repositorio)(nil)
	_ model.FilaConfiguracaoRepositorio = (*Repositorio)(nil)
	_ model.TarefaSituacaoRepositorio   = (*Repositorio)(nil)
	_ model.TarefaTipoRepositorio       = (*Repositorio)(nil)
	_ model.ProjetoRepositorio          = (*Repositorio)(nil)
	_ model.UsuarioRepositorio          = (*Repositorio)(nil)
)

func New(banco database.Banco) (*Repositorio, error) {
	consultas, err := database.NewConsultas(banco, consultasSQL, model.ErrNaoEncontrado)
	if err != nil {
		return nil, err
	}
	return &Repositorio{consultas: consultas}, nil
}

func (r *Repositorio) GetFilaConfiguracao(ctx context.Context) (model.FilaConfiguracao, error) {
	return database.Buscar[model.FilaConfiguracao](r.consultas, ctx, "GetFilaConfiguracao")
}

func (r *Repositorio) UpdateFilaConfiguracao(ctx context.Context, arg model.DadosAtualizarFilaConfiguracao) (model.FilaConfiguracao, error) {
	return database.Buscar[model.FilaConfiguracao](r.consultas, ctx, "UpdateFilaConfiguracao", arg)
}

func (r *Repositorio) ListFilaTarefas(ctx context.Context, arg model.DadosListarFilaTarefas) ([]model.TarefaDetalhada, error) {
	return database.Listar[model.TarefaDetalhada](r.consultas, ctx, "ListFilaTarefas", arg)
}

func (r *Repositorio) ListFilaTarefasDeOutros(ctx context.Context, arg model.DadosListarFilaTarefasDeOutros) ([]model.TarefaDetalhada, error) {
	return database.Listar[model.TarefaDetalhada](r.consultas, ctx, "ListFilaTarefasDeOutros", arg)
}

func (r *Repositorio) ListTarefasAtuaisDoUsuario(ctx context.Context, arg model.DadosListarTarefasAtuaisDoUsuario) ([]model.TarefaDetalhada, error) {
	return database.Listar[model.TarefaDetalhada](r.consultas, ctx, "ListTarefasAtuaisDoUsuario", arg)
}

func (r *Repositorio) AssumirTarefa(ctx context.Context, arg model.DadosAssumirTarefa) (model.Tarefa, error) {
	return database.Buscar[model.Tarefa](r.consultas, ctx, "AssumirTarefa", arg)
}

func (r *Repositorio) DevolverTarefa(ctx context.Context, arg model.DadosDevolverTarefa) (model.Tarefa, error) {
	return database.Buscar[model.Tarefa](r.consultas, ctx, "DevolverTarefa", arg)
}

func (r *Repositorio) ConcluirTarefa(ctx context.Context, arg model.DadosConcluirTarefa) (model.Tarefa, error) {
	return database.Buscar[model.Tarefa](r.consultas, ctx, "ConcluirTarefa", arg)
}

func (r *Repositorio) ListHistoricoConclusoesHoje(ctx context.Context, arg model.DadosListarHistoricoConclusoesHoje) ([]model.ConclusaoHoje, error) {
	return database.Listar[model.ConclusaoHoje](r.consultas, ctx, "ListHistoricoConclusoesHoje", arg)
}

func (r *Repositorio) CreateTarefaRapida(ctx context.Context, arg model.DadosCriarTarefaRapida) (model.Tarefa, error) {
	return database.Buscar[model.Tarefa](r.consultas, ctx, "CreateTarefaRapida", arg)
}

func (r *Repositorio) GetTarefaById(ctx context.Context, id int32) (model.TarefaDetalhada, error) {
	return database.Buscar[model.TarefaDetalhada](r.consultas, ctx, "GetTarefaById", id)
}

func (r *Repositorio) GetMaxNumeroTarefaByAno(ctx context.Context, ano int) (int, error) {
	return database.Buscar[int](r.consultas, ctx, "GetMaxNumeroTarefaByAno", ano)
}

func (r *Repositorio) GetTarefaSituacaoById(ctx context.Context, id int32) (model.TarefaSituacao, error) {
	return database.Buscar[model.TarefaSituacao](r.consultas, ctx, "GetTarefaSituacaoById", id)
}

func (r *Repositorio) ListTarefaTipos(ctx context.Context) ([]model.TarefaTipo, error) {
	return database.Listar[model.TarefaTipo](r.consultas, ctx, "ListTarefaTipos")
}

func (r *Repositorio) GetProjetoById(ctx context.Context, id int32) (model.Projeto, error) {
	return database.Buscar[model.Projeto](r.consultas, ctx, "GetProjetoById", id)
}

func (r *Repositorio) GetUsuarioById(ctx context.Context, id int32) (model.Usuario, error) {
	return database.Buscar[model.Usuario](r.consultas, ctx, "GetUsuarioById", id)
}
