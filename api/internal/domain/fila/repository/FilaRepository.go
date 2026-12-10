package repository

import (
	"context"
	_ "embed"

	"tasks/internal/database"
	"tasks/internal/domain/fila/contratos"

	"github.com/jackc/pgx/v5"
)

//go:embed queries.sql
var consultasSQL string

type Repositorio struct {
	consultas database.Consultas
}

func (r *Repositorio) ListarTarefasAgente(ctx context.Context, filtro contratos.FiltroTarefasAgente) ([]contratos.TarefaAgente, error) {
	return database.Listar(r.consultas, ctx, "ListarTarefasAgente", pgx.RowToStructByName[contratos.TarefaAgente], pgx.StrictStructArgs(filtro))
}

var (
	_ contratos.TarefaRepositorio           = (*Repositorio)(nil)
	_ contratos.FilaConfiguracaoRepositorio = (*Repositorio)(nil)
	_ contratos.TarefaSituacaoRepositorio   = (*Repositorio)(nil)
	_ contratos.TarefaTipoRepositorio       = (*Repositorio)(nil)
	_ contratos.ProjetoRepositorio          = (*Repositorio)(nil)
	_ contratos.UsuarioRepositorio          = (*Repositorio)(nil)
)

func New(banco database.Banco) (*Repositorio, error) {
	consultas, err := database.NewConsultas(banco, consultasSQL, contratos.ErrNaoEncontrado)
	if err != nil {
		return nil, err
	}
	return &Repositorio{consultas: consultas}, nil
}

func (r *Repositorio) GetFilaConfiguracao(ctx context.Context) (contratos.Configuracao, error) {
	return database.Buscar(r.consultas, ctx, "GetFilaConfiguracao", pgx.RowToStructByPos[contratos.Configuracao])
}

func (r *Repositorio) UpdateFilaConfiguracao(ctx context.Context, arg contratos.DadosAtualizarFilaConfiguracao) (contratos.Configuracao, error) {
	return database.Buscar(r.consultas, ctx, "UpdateFilaConfiguracao", pgx.RowToStructByPos[contratos.Configuracao], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) ListFilaTarefas(ctx context.Context, arg contratos.DadosListarFilaTarefas) ([]contratos.TarefaDisponivel, error) {
	return database.Listar(r.consultas, ctx, "ListFilaTarefas", pgx.RowToStructByPos[contratos.TarefaDisponivel], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) ListFilaTarefasDeOutros(ctx context.Context, arg contratos.DadosListarFilaTarefasDeOutros) ([]contratos.TarefaDeOutroUsuario, error) {
	return database.Listar(r.consultas, ctx, "ListFilaTarefasDeOutros", pgx.RowToStructByPos[contratos.TarefaDeOutroUsuario], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) ListTarefasAtuaisDoUsuario(ctx context.Context, arg contratos.DadosListarTarefasAtuaisDoUsuario) ([]contratos.TarefaAtual, error) {
	return database.Listar(r.consultas, ctx, "ListTarefasAtuaisDoUsuario", pgx.RowToStructByPos[contratos.TarefaAtual], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) AssumirTarefa(ctx context.Context, arg contratos.DadosAssumirTarefa) (contratos.ResultadoAssumirTarefa, error) {
	return database.Buscar(r.consultas, ctx, "AssumirTarefa", pgx.RowToStructByPos[contratos.ResultadoAssumirTarefa], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) DevolverTarefa(ctx context.Context, arg contratos.DadosDevolverTarefa) (contratos.ResultadoDevolverTarefa, error) {
	return database.Buscar(r.consultas, ctx, "DevolverTarefa", pgx.RowToStructByPos[contratos.ResultadoDevolverTarefa], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) ConcluirTarefa(ctx context.Context, arg contratos.DadosConcluirTarefa) (contratos.ResultadoConcluirTarefa, error) {
	return database.Buscar(r.consultas, ctx, "ConcluirTarefa", pgx.RowToStructByPos[contratos.ResultadoConcluirTarefa], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) ListHistoricoConclusoesHoje(ctx context.Context, arg contratos.DadosListarHistoricoConclusoesHoje) ([]contratos.ConclusaoHoje, error) {
	return database.Listar(r.consultas, ctx, "ListHistoricoConclusoesHoje", pgx.RowToStructByPos[contratos.ConclusaoHoje], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) CreateTarefaRapida(ctx context.Context, arg contratos.DadosCriarTarefaRapida) (contratos.TarefaRapida, error) {
	return database.Buscar(r.consultas, ctx, "CreateTarefaRapida", pgx.RowToStructByPos[contratos.TarefaRapida], pgx.StrictStructArgs(arg))
}

func (r *Repositorio) GetTarefaById(ctx context.Context, id int32) (contratos.TarefaConsultada, error) {
	return database.Buscar(r.consultas, ctx, "GetTarefaById", pgx.RowToStructByPos[contratos.TarefaConsultada], id)
}

func (r *Repositorio) GetMaxNumeroTarefaByAno(ctx context.Context, ano int) (int, error) {
	return database.Buscar(r.consultas, ctx, "GetMaxNumeroTarefaByAno", pgx.RowTo[int], ano)
}

func (r *Repositorio) GetTarefaSituacaoById(ctx context.Context, id int32) (contratos.SituacaoConsultada, error) {
	return database.Buscar(r.consultas, ctx, "GetTarefaSituacaoById", pgx.RowToStructByPos[contratos.SituacaoConsultada], id)
}

func (r *Repositorio) ListTarefaTipos(ctx context.Context) ([]contratos.TipoTarefa, error) {
	return database.Listar(r.consultas, ctx, "ListTarefaTipos", pgx.RowToStructByPos[contratos.TipoTarefa])
}

func (r *Repositorio) GetProjetoById(ctx context.Context, id int32) (contratos.ProjetoConsultado, error) {
	return database.Buscar(r.consultas, ctx, "GetProjetoById", pgx.RowToStructByPos[contratos.ProjetoConsultado], id)
}

func (r *Repositorio) GetUsuarioById(ctx context.Context, id int32) (contratos.UsuarioConsultado, error) {
	return database.Buscar(r.consultas, ctx, "GetUsuarioById", pgx.RowToStructByPos[contratos.UsuarioConsultado], id)
}
