package repository

import (
	"context"
	_ "embed"

	"tasks/internal/database"
	"tasks/internal/domain/tarefas/model"
)

//go:embed queries.sql
var consultasSQL string

type Repositorio struct {
	consultas database.Consultas
}

func (r *Repositorio) AtualizarTarefaAgente(ctx context.Context, dados model.DadosAtualizarTarefaAgente) (model.Tarefa, error) {
	return database.Buscar[model.Tarefa](r.consultas, ctx, "AtualizarTarefaAgente", dados)
}

var (
	_ model.TarefaRepositorio          = (*Repositorio)(nil)
	_ model.TarefaSituacaoRepositorio  = (*Repositorio)(nil)
	_ model.TarefaTipoRepositorio      = (*Repositorio)(nil)
	_ model.TarefaHistoricoRepositorio = (*Repositorio)(nil)
	_ model.TarefaAnexoRepositorio     = (*Repositorio)(nil)
	_ model.ProjetoRepositorio         = (*Repositorio)(nil)
	_ model.UsuarioRepositorio         = (*Repositorio)(nil)
)

func New(banco database.Banco) (*Repositorio, error) {
	consultas, err := database.NewConsultas(banco, consultasSQL, model.ErrNaoEncontrado)
	if err != nil {
		return nil, err
	}
	return &Repositorio{consultas: consultas}, nil
}

func (r *Repositorio) GetTarefaSituacaoById(ctx context.Context, id int32) (model.TarefaSituacao, error) {
	return database.Buscar[model.TarefaSituacao](r.consultas, ctx, "GetTarefaSituacaoById", id)
}

func (r *Repositorio) ListTarefaSituacoes(ctx context.Context) ([]model.TarefaSituacao, error) {
	return database.Listar[model.TarefaSituacao](r.consultas, ctx, "ListTarefaSituacoes")
}

func (r *Repositorio) CreateTarefaSituacao(ctx context.Context, arg model.DadosCriarTarefaSituacao) (model.TarefaSituacao, error) {
	return database.Buscar[model.TarefaSituacao](r.consultas, ctx, "CreateTarefaSituacao", arg)
}

func (r *Repositorio) UpdateTarefaSituacao(ctx context.Context, arg model.DadosAtualizarTarefaSituacao) (model.TarefaSituacao, error) {
	return database.Buscar[model.TarefaSituacao](r.consultas, ctx, "UpdateTarefaSituacao", arg)
}

func (r *Repositorio) DeleteTarefaSituacao(ctx context.Context, id int32) error {
	return r.consultas.Executar(ctx, "DeleteTarefaSituacao", id)
}

func (r *Repositorio) GetTarefaTipoById(ctx context.Context, id int32) (model.TarefaTipo, error) {
	return database.Buscar[model.TarefaTipo](r.consultas, ctx, "GetTarefaTipoById", id)
}

func (r *Repositorio) ListTarefaTipos(ctx context.Context) ([]model.TarefaTipo, error) {
	return database.Listar[model.TarefaTipo](r.consultas, ctx, "ListTarefaTipos")
}

func (r *Repositorio) CreateTarefaTipo(ctx context.Context, descricao string) (model.TarefaTipo, error) {
	return database.Buscar[model.TarefaTipo](r.consultas, ctx, "CreateTarefaTipo", descricao)
}

func (r *Repositorio) UpdateTarefaTipo(ctx context.Context, arg model.DadosAtualizarTarefaTipo) (model.TarefaTipo, error) {
	return database.Buscar[model.TarefaTipo](r.consultas, ctx, "UpdateTarefaTipo", arg)
}

func (r *Repositorio) DeleteTarefaTipo(ctx context.Context, id int32) error {
	return r.consultas.Executar(ctx, "DeleteTarefaTipo", id)
}

func (r *Repositorio) GetMaxNumeroTarefaByAno(ctx context.Context, ano int) (int, error) {
	return database.Buscar[int](r.consultas, ctx, "GetMaxNumeroTarefaByAno", ano)
}

func (r *Repositorio) CreateTarefa(ctx context.Context, arg model.DadosCriarTarefa) (model.Tarefa, error) {
	return database.Buscar[model.Tarefa](r.consultas, ctx, "CreateTarefa", arg)
}

func (r *Repositorio) GetTarefaById(ctx context.Context, id int32) (model.TarefaDetalhada, error) {
	return database.Buscar[model.TarefaDetalhada](r.consultas, ctx, "GetTarefaById", id)
}

func (r *Repositorio) Listar(ctx context.Context, filtro model.FiltroListagem) ([]model.TarefaDetalhada, error) {
	return database.Listar[model.TarefaDetalhada](r.consultas, ctx, "ListarTarefas", filtro)
}

func (r *Repositorio) UpdateTarefa(ctx context.Context, arg model.DadosAtualizarTarefa) (model.Tarefa, error) {
	return database.Buscar[model.Tarefa](r.consultas, ctx, "UpdateTarefa", arg)
}

func (r *Repositorio) UpdateSituacaoTarefa(ctx context.Context, arg model.DadosAtualizarSituacaoTarefa) error {
	return r.consultas.Executar(ctx, "UpdateSituacaoTarefa", arg)
}

func (r *Repositorio) DeleteTarefa(ctx context.Context, id int32) error {
	return r.consultas.Executar(ctx, "DeleteTarefa", id)
}

func (r *Repositorio) CountTarefasBySituacao(ctx context.Context) ([]model.ResultadoContarTarefasPorSituacao, error) {
	return database.Listar[model.ResultadoContarTarefasPorSituacao](r.consultas, ctx, "CountTarefasBySituacao")
}

func (r *Repositorio) CountTarefasByTipo(ctx context.Context) ([]model.ResultadoContarTarefasPorTipo, error) {
	return database.Listar[model.ResultadoContarTarefasPorTipo](r.consultas, ctx, "CountTarefasByTipo")
}

func (r *Repositorio) CountTarefasResponsavel(ctx context.Context) ([]model.ResultadoContarTarefasResponsavel, error) {
	return database.Listar[model.ResultadoContarTarefasResponsavel](r.consultas, ctx, "CountTarefasResponsavel")
}

func (r *Repositorio) CreateTarefaHistorico(ctx context.Context, arg model.DadosCriarTarefaHistorico) (model.TarefaHistorico, error) {
	return database.Buscar[model.TarefaHistorico](r.consultas, ctx, "CreateTarefaHistorico", arg)
}

func (r *Repositorio) ListTarefaHistoricoByTarefa(ctx context.Context, tarefaID int) ([]model.HistoricoListagem, error) {
	return database.Listar[model.HistoricoListagem](r.consultas, ctx, "ListTarefaHistoricoByTarefa", tarefaID)
}

func (r *Repositorio) CreateTarefaAnexo(ctx context.Context, arg model.DadosCriarTarefaAnexo) (model.TarefaAnexo, error) {
	return database.Buscar[model.TarefaAnexo](r.consultas, ctx, "CreateTarefaAnexo", arg)
}

func (r *Repositorio) ListTarefaAnexosByTarefa(ctx context.Context, tarefaID int) ([]model.TarefaAnexo, error) {
	return database.Listar[model.TarefaAnexo](r.consultas, ctx, "ListTarefaAnexosByTarefa", tarefaID)
}

func (r *Repositorio) GetTarefaAnexoById(ctx context.Context, id int32) (model.TarefaAnexo, error) {
	return database.Buscar[model.TarefaAnexo](r.consultas, ctx, "GetTarefaAnexoById", id)
}

func (r *Repositorio) DeleteTarefaAnexo(ctx context.Context, id int32) error {
	return r.consultas.Executar(ctx, "DeleteTarefaAnexo", id)
}

func (r *Repositorio) ListTarefasMovimentadasNoPeriodo(ctx context.Context, arg model.DadosListarTarefasMovimentadasNoPeriodo) ([]model.TarefaDetalhada, error) {
	return database.Listar[model.TarefaDetalhada](r.consultas, ctx, "ListTarefasMovimentadasNoPeriodo", arg)
}

func (r *Repositorio) ListSubtarefasByTarefaPai(ctx context.Context, tarefaPaiID *int) ([]model.TarefaDetalhada, error) {
	return database.Listar[model.TarefaDetalhada](r.consultas, ctx, "ListSubtarefasByTarefaPai", tarefaPaiID)
}

func (r *Repositorio) CountProjetosCriadosNoPeriodo(ctx context.Context, arg model.DadosContarProjetosCriadosNoPeriodo) (int64, error) {
	return database.Buscar[int64](r.consultas, ctx, "CountProjetosCriadosNoPeriodo", arg)
}

func (r *Repositorio) CountTarefasAbertasNoPeriodo(ctx context.Context, arg model.DadosContarTarefasAbertasNoPeriodo) (int64, error) {
	return database.Buscar[int64](r.consultas, ctx, "CountTarefasAbertasNoPeriodo", arg)
}

func (r *Repositorio) CountTarefasEncerradasNoPeriodo(ctx context.Context, arg model.DadosContarTarefasEncerradasNoPeriodo) (int64, error) {
	return database.Buscar[int64](r.consultas, ctx, "CountTarefasEncerradasNoPeriodo", arg)
}

func (r *Repositorio) GetProjetoById(ctx context.Context, id int32) (model.Projeto, error) {
	return database.Buscar[model.Projeto](r.consultas, ctx, "GetProjetoById", id)
}

func (r *Repositorio) GetUsuarioById(ctx context.Context, id int32) (model.Usuario, error) {
	return database.Buscar[model.Usuario](r.consultas, ctx, "GetUsuarioById", id)
}
