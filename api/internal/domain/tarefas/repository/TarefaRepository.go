package repository

import (
	"context"
	_ "embed"

	"tasks/internal/database"
	"tasks/internal/domain/tarefas/contratos"

	"github.com/jackc/pgx/v5"
)

//go:embed queries.sql
var consultasSQL string

type Repositorio struct {
	consultas database.Consultas
}

func (r *Repositorio) AtualizarTarefaAgente(ctx context.Context, dados contratos.DadosAtualizarTarefaAgente) (contratos.TarefaAtualizada, error) {
	return database.Buscar(r.consultas, ctx, "AtualizarTarefaAgente", pgx.RowToStructByName[contratos.TarefaAtualizada], pgx.StrictStructArgs(dados))
}

var (
	_ contratos.TarefaRepositorio          = (*Repositorio)(nil)
	_ contratos.TarefaSituacaoRepositorio  = (*Repositorio)(nil)
	_ contratos.TarefaTipoRepositorio      = (*Repositorio)(nil)
	_ contratos.TarefaHistoricoRepositorio = (*Repositorio)(nil)
	_ contratos.TarefaAnexoRepositorio     = (*Repositorio)(nil)
	_ contratos.ProjetoRepositorio         = (*Repositorio)(nil)
	_ contratos.UsuarioRepositorio         = (*Repositorio)(nil)
)

func New(banco database.Banco) (*Repositorio, error) {
	consultas, err := database.NewConsultas(banco, consultasSQL, contratos.ErrNaoEncontrado)
	if err != nil {
		return nil, err
	}
	return &Repositorio{consultas: consultas}, nil
}

func (r *Repositorio) GetTarefaSituacaoById(ctx context.Context, id int32) (contratos.ResultadoBuscarTarefaSituacaoPorID, error) {
	return database.Buscar(r.consultas, ctx, "GetTarefaSituacaoById", pgx.RowToStructByPos[contratos.ResultadoBuscarTarefaSituacaoPorID], id)
}

func (r *Repositorio) ListTarefaSituacoes(ctx context.Context) ([]contratos.ResultadoListarTarefaSituacoes, error) {
	return database.Listar(r.consultas, ctx, "ListTarefaSituacoes", pgx.RowToStructByPos[contratos.ResultadoListarTarefaSituacoes])
}

func (r *Repositorio) CreateTarefaSituacao(ctx context.Context, arg contratos.DadosCriarTarefaSituacao) (contratos.ResultadoCriarTarefaSituacao, error) {
	return database.Buscar(r.consultas, ctx, "CreateTarefaSituacao", pgx.RowToStructByPos[contratos.ResultadoCriarTarefaSituacao], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) UpdateTarefaSituacao(ctx context.Context, arg contratos.DadosAtualizarTarefaSituacao) (contratos.ResultadoAtualizarTarefaSituacao, error) {
	return database.Buscar(r.consultas, ctx, "UpdateTarefaSituacao", pgx.RowToStructByPos[contratos.ResultadoAtualizarTarefaSituacao], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) DeleteTarefaSituacao(ctx context.Context, id int32) error {
	return r.consultas.Executar(ctx, "DeleteTarefaSituacao", id)
}

func (r *Repositorio) GetTarefaTipoById(ctx context.Context, id int32) (contratos.TipoTarefa, error) {
	return database.Buscar(r.consultas, ctx, "GetTarefaTipoById", pgx.RowToStructByPos[contratos.TipoTarefa], id)
}

func (r *Repositorio) ListTarefaTipos(ctx context.Context) ([]contratos.TipoTarefa, error) {
	return database.Listar(r.consultas, ctx, "ListTarefaTipos", pgx.RowToStructByPos[contratos.TipoTarefa])
}

func (r *Repositorio) CreateTarefaTipo(ctx context.Context, descricao string) (contratos.TipoTarefa, error) {
	return database.Buscar(r.consultas, ctx, "CreateTarefaTipo", pgx.RowToStructByPos[contratos.TipoTarefa], descricao)
}

func (r *Repositorio) UpdateTarefaTipo(ctx context.Context, arg contratos.DadosAtualizarTarefaTipo) (contratos.TipoTarefa, error) {
	return database.Buscar(r.consultas, ctx, "UpdateTarefaTipo", pgx.RowToStructByPos[contratos.TipoTarefa], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) DeleteTarefaTipo(ctx context.Context, id int32) error {
	return r.consultas.Executar(ctx, "DeleteTarefaTipo", id)
}

func (r *Repositorio) GetMaxNumeroTarefaByAno(ctx context.Context, ano int) (int, error) {
	return database.Buscar(r.consultas, ctx, "GetMaxNumeroTarefaByAno", pgx.RowTo[int], ano)
}

func (r *Repositorio) CreateTarefa(ctx context.Context, arg contratos.DadosCriarTarefa) (contratos.TarefaGravada, error) {
	return database.Buscar(r.consultas, ctx, "CreateTarefa", pgx.RowToStructByPos[contratos.TarefaGravada], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) GetTarefaById(ctx context.Context, id int32) (contratos.TarefaDetalhada, error) {
	return database.Buscar(r.consultas, ctx, "GetTarefaById", pgx.RowToStructByPos[contratos.TarefaDetalhada], id)
}

func (r *Repositorio) Listar(ctx context.Context, filtro contratos.FiltroListagem) ([]contratos.TarefaListada, error) {
	return database.Listar(r.consultas, ctx, "ListarTarefas", pgx.RowToStructByName[contratos.TarefaListada], pgx.StrictStructArgs(filtro))
}

func (r *Repositorio) UpdateTarefa(ctx context.Context, arg contratos.DadosAtualizarTarefa) (contratos.TarefaAtualizada, error) {
	return database.Buscar(r.consultas, ctx, "UpdateTarefa", pgx.RowToStructByPos[contratos.TarefaAtualizada], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) UpdateSituacaoTarefa(ctx context.Context, arg contratos.DadosAtualizarSituacaoTarefa) error {
	return r.consultas.Executar(ctx, "UpdateSituacaoTarefa", pgx.StrictStructArgs(arg))
}

func (r *Repositorio) DeleteTarefa(ctx context.Context, id int32) error {
	return r.consultas.Executar(ctx, "DeleteTarefa", id)
}

func (r *Repositorio) CountTarefasBySituacao(ctx context.Context) ([]contratos.ResultadoContarTarefasPorSituacao, error) {
	return database.Listar(r.consultas, ctx, "CountTarefasBySituacao", pgx.RowToStructByPos[contratos.ResultadoContarTarefasPorSituacao])
}

func (r *Repositorio) CountTarefasByTipo(ctx context.Context) ([]contratos.ResultadoContarTarefasPorTipo, error) {
	return database.Listar(r.consultas, ctx, "CountTarefasByTipo", pgx.RowToStructByPos[contratos.ResultadoContarTarefasPorTipo])
}

func (r *Repositorio) CountTarefasResponsavel(ctx context.Context) ([]contratos.ResultadoContarTarefasResponsavel, error) {
	return database.Listar(r.consultas, ctx, "CountTarefasResponsavel", pgx.RowToStructByPos[contratos.ResultadoContarTarefasResponsavel])
}

func (r *Repositorio) CreateTarefaHistorico(ctx context.Context, arg contratos.DadosCriarTarefaHistorico) (contratos.ItemHistorico, error) {
	return database.Buscar(r.consultas, ctx, "CreateTarefaHistorico", pgx.RowToStructByPos[contratos.ItemHistorico], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) ListTarefaHistoricoByTarefa(ctx context.Context, tarefaID int) ([]contratos.HistoricoListagem, error) {
	return database.Listar(r.consultas, ctx, "ListTarefaHistoricoByTarefa", pgx.RowToStructByPos[contratos.HistoricoListagem], tarefaID)
}

func (r *Repositorio) CreateTarefaAnexo(ctx context.Context, arg contratos.DadosCriarTarefaAnexo) (contratos.Anexo, error) {
	return database.Buscar(r.consultas, ctx, "CreateTarefaAnexo", pgx.RowToStructByPos[contratos.Anexo], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) ListTarefaAnexosByTarefa(ctx context.Context, tarefaID int) ([]contratos.Anexo, error) {
	return database.Listar(r.consultas, ctx, "ListTarefaAnexosByTarefa", pgx.RowToStructByPos[contratos.Anexo], tarefaID)
}

func (r *Repositorio) GetTarefaAnexoById(ctx context.Context, id int32) (contratos.Anexo, error) {
	return database.Buscar(r.consultas, ctx, "GetTarefaAnexoById", pgx.RowToStructByPos[contratos.Anexo], id)
}

func (r *Repositorio) DeleteTarefaAnexo(ctx context.Context, id int32) error {
	return r.consultas.Executar(ctx, "DeleteTarefaAnexo", id)
}

func (r *Repositorio) ListTarefasMovimentadasNoPeriodo(ctx context.Context, arg contratos.DadosListarTarefasMovimentadasNoPeriodo) ([]contratos.TarefaMovimentada, error) {
	return database.Listar(r.consultas, ctx, "ListTarefasMovimentadasNoPeriodo", pgx.RowToStructByPos[contratos.TarefaMovimentada], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) ListSubtarefasByTarefaPai(ctx context.Context, tarefaPaiID *int) ([]contratos.TarefaDetalhada, error) {
	return database.Listar(r.consultas, ctx, "ListSubtarefasByTarefaPai", pgx.RowToStructByPos[contratos.TarefaDetalhada], tarefaPaiID)
}

func (r *Repositorio) CountProjetosCriadosNoPeriodo(ctx context.Context, arg contratos.DadosContarProjetosCriadosNoPeriodo) (int64, error) {
	return database.Buscar(r.consultas, ctx, "CountProjetosCriadosNoPeriodo", pgx.RowTo[int64], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) CountTarefasAbertasNoPeriodo(ctx context.Context, arg contratos.DadosContarTarefasAbertasNoPeriodo) (int64, error) {
	return database.Buscar(r.consultas, ctx, "CountTarefasAbertasNoPeriodo", pgx.RowTo[int64], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) CountTarefasEncerradasNoPeriodo(ctx context.Context, arg contratos.DadosContarTarefasEncerradasNoPeriodo) (int64, error) {
	return database.Buscar(r.consultas, ctx, "CountTarefasEncerradasNoPeriodo", pgx.RowTo[int64], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) GetProjetoById(ctx context.Context, id int32) (contratos.ProjetoConsultado, error) {
	return database.Buscar(r.consultas, ctx, "GetProjetoById", pgx.RowToStructByPos[contratos.ProjetoConsultado], id)
}

func (r *Repositorio) GetUsuarioById(ctx context.Context, id int32) (contratos.UsuarioConsultado, error) {
	return database.Buscar(r.consultas, ctx, "GetUsuarioById", pgx.RowToStructByPos[contratos.UsuarioConsultado], id)
}
