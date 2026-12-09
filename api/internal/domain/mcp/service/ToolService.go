package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"tasks/internal/domain/mcp/repository"
	tarefaservice "tasks/internal/domain/tarefas/service"
	"tasks/internal/utils"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	limitePadrao = 20
	limiteMaximo = 50

	tituloMaxRunas          = 255
	projetoDetalhesMaxRunas = 8000

	StatusDisponiveis = "disponiveis"
	StatusMinhas      = "minhas"
	StatusAbertas     = "abertas"

	responsavelNinguem = "ninguem"
	responsavelVoce    = "voce"
	responsavelOutro   = "outro"
)

// ToolProjeto é o projeto como o agente o enxerga.
type ToolProjeto struct {
	ID   int32  `json:"id"`
	Nome string `json:"nome"`
}

// ToolTarefaResumo é a tarefa em listagens (sem descrição, para economizar contexto).
type ToolTarefaResumo struct {
	ID           int32  `json:"id"`
	Referencia   string `json:"referencia"`
	Titulo       string `json:"titulo"`
	Prioridade   string `json:"prioridade"`
	Complexidade string `json:"complexidade,omitempty"`
	ProjetoID    int32  `json:"projetoId"`
	ProjetoNome  string `json:"projetoNome"`
	Situacao     string `json:"situacao"`
	// Responsavel é "ninguem", "voce" ou "outro".
	Responsavel string `json:"responsavel"`
}

// ToolTarefa é a tarefa completa, com o contexto necessário para executá-la.
type ToolTarefa struct {
	ID              int32  `json:"id"`
	Referencia      string `json:"referencia"`
	Titulo          string `json:"titulo"`
	Descricao       string `json:"descricao,omitempty"`
	Prioridade      string `json:"prioridade"`
	Complexidade    string `json:"complexidade,omitempty"`
	Prazo           string `json:"prazo,omitempty"`
	ProjetoID       int32  `json:"projetoId"`
	ProjetoNome     string `json:"projetoNome"`
	ProjetoDetalhes string `json:"projetoDetalhes,omitempty"`
	Situacao        string `json:"situacao"`
	Encerrada       bool   `json:"encerrada"`
	Responsavel     string `json:"responsavel"`
}

// ToolResultado confirma uma escrita.
type ToolResultado struct {
	ID           int32  `json:"id"`
	Referencia   string `json:"referencia"`
	Titulo       string `json:"titulo"`
	Prioridade   string `json:"prioridade"`
	Complexidade string `json:"complexidade,omitempty"`
	Mensagem     string `json:"mensagem"`
}

type ListarTarefasInput struct {
	ProjetoID int32
	// Status: "disponiveis" (padrão), "minhas" ou "abertas".
	Status string
	Busca  string
	Limite int32
}

type CriarTarefaInput struct {
	Titulo       string
	Descricao    string
	ProjetoID    int32
	Prioridade   string
	Complexidade string
}

// AtualizarTarefaInput: campos vazios mantêm o valor atual.
type AtualizarTarefaInput struct {
	ID           int32
	Titulo       string
	Descricao    string
	Prioridade   string
	Complexidade string
}

type ToolService struct {
	repository repository.IToolRepository
}

func NewToolService(repo repository.IToolRepository) *ToolService {
	return &ToolService{repository: repo}
}

type configFila struct {
	disponivelID  int32
	emAndamentoID int32
	conclusaoID   int32
}

func (t *ToolService) carregarFila(ctx context.Context) (configFila, error) {
	c, err := t.repository.GetFilaConfiguracao(ctx)
	if err != nil {
		return configFila{}, fmt.Errorf("erro ao buscar configuracao da fila: %w", err)
	}
	if !c.SituacaoDisponivelID.Valid || !c.SituacaoEmAndamentoID.Valid || !c.SituacaoConclusaoID.Valid {
		return configFila{}, utils.ErrConfiguracaoFilaIncompleta
	}
	return configFila{
		disponivelID:  c.SituacaoDisponivelID.Int32,
		emAndamentoID: c.SituacaoEmAndamentoID.Int32,
		conclusaoID:   c.SituacaoConclusaoID.Int32,
	}, nil
}

func (t *ToolService) ListarProjetos(ctx context.Context) ([]ToolProjeto, error) {
	rows, err := t.repository.ListProjetos(ctx)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar projetos: %w", err)
	}
	projetos := make([]ToolProjeto, 0, len(rows))
	for _, l := range rows {
		projetos = append(projetos, ToolProjeto{ID: l.ID, Nome: l.Nome})
	}
	return projetos, nil
}

func (t *ToolService) ListarTarefas(ctx context.Context, usuarioID int32, in ListarTarefasInput) ([]ToolTarefaResumo, error) {
	params := repository.ListTarefasParams{Limite: limiteNormalizado(in.Limite)}

	if in.ProjetoID > 0 {
		params.ProjetoID = pgtype.Int4{Int32: in.ProjetoID, Valid: true}
	}
	if busca := strings.TrimSpace(in.Busca); busca != "" {
		params.Busca = pgtype.Text{String: busca, Valid: true}
	}

	switch strings.TrimSpace(in.Status) {
	case "", StatusDisponiveis:
		fila, err := t.carregarFila(ctx)
		if err != nil {
			return nil, err
		}
		params.SituacaoID = pgtype.Int4{Int32: fila.disponivelID, Valid: true}
	case StatusMinhas:
		params.ResponsavelID = pgtype.Int4{Int32: usuarioID, Valid: true}
	case StatusAbertas:
	default:
		return nil, fmt.Errorf("%w: status deve ser %q, %q ou %q", utils.ErrParametroInvalido, StatusDisponiveis, StatusMinhas, StatusAbertas)
	}

	linhas, err := t.repository.ListTarefas(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar tarefas: %w", err)
	}

	tarefas := make([]ToolTarefaResumo, 0, len(linhas))
	for _, l := range linhas {
		tarefas = append(tarefas, ToolTarefaResumo{
			ID:           l.ID,
			Referencia:   referencia(l.Numero, l.Ano),
			Titulo:       l.Titulo,
			Prioridade:   l.Prioridade,
			Complexidade: l.Complexidade.String,
			ProjetoID:    l.ProjetoID,
			ProjetoNome:  l.ProjetoNome,
			Situacao:     l.SituacaoDescricao,
			Responsavel:  responsavel(l.ResponsavelID, usuarioID),
		})
	}
	return tarefas, nil
}

func (t *ToolService) BuscarTarefa(ctx context.Context, usuarioID, id int32) (*ToolTarefa, error) {
	l, err := t.repository.GetTarefaById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, utils.ErrTarefaNaoEncontrada
		}
		return nil, fmt.Errorf("erro ao buscar tarefa: %w", err)
	}

	tarefa := &ToolTarefa{
		ID:              l.ID,
		Referencia:      referencia(l.Numero, l.Ano),
		Titulo:          l.Titulo,
		Descricao:       utils.HtmlParaTexto(l.Descricao.String),
		Prioridade:      l.Prioridade,
		Complexidade:    l.Complexidade.String,
		ProjetoID:       l.ProjetoID,
		ProjetoNome:     l.ProjetoNome,
		ProjetoDetalhes: truncar(l.ProjetoDetalhes.String, projetoDetalhesMaxRunas),
		Situacao:        l.SituacaoDescricao,
		Encerrada:       l.SituacaoEncerraTarefa.Valid && l.SituacaoEncerraTarefa.Bool,
		Responsavel:     responsavel(l.ResponsavelID, usuarioID),
	}
	if l.Prazo.Valid {
		tarefa.Prazo = l.Prazo.Time.Format("2006-01-02")
	}
	return tarefa, nil
}

// CriarTarefa cria uma tarefa disponível na fila, sem responsável.
func (t *ToolService) CriarTarefa(ctx context.Context, usuarioID int32, in CriarTarefaInput) (*ToolResultado, error) {
	titulo, err := validarTitulo(in.Titulo)
	if err != nil {
		return nil, err
	}
	if in.ProjetoID <= 0 {
		return nil, fmt.Errorf("%w: projetoId e obrigatorio (use listar_projetos)", utils.ErrParametroInvalido)
	}
	prioridade, complexidade, err := validarAtributos(in.Prioridade, in.Complexidade, true)
	if err != nil {
		return nil, err
	}

	fila, err := t.carregarFila(ctx)
	if err != nil {
		return nil, err
	}

	tipoID, err := t.repository.GetTipoPadrao(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("nenhum tipo de tarefa cadastrado: cadastre ao menos um tipo antes de criar tarefas")
		}
		return nil, fmt.Errorf("erro ao buscar tipo de tarefa: %w", err)
	}

	tarefa, err := t.repository.CriarTarefa(ctx, repository.CriarTarefaParams{
		Titulo:               titulo,
		Descricao:            descricaoParaGravar(in.Descricao),
		CriadoPorID:          usuarioID,
		TipoID:               tipoID,
		ProjetoID:            in.ProjetoID,
		SituacaoDisponivelID: fila.disponivelID,
		Prioridade:           prioridade,
		Complexidade:         complexidade,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: projeto nao encontrado (use listar_projetos)", utils.ErrParametroInvalido)
		}
		return nil, fmt.Errorf("erro ao criar tarefa: %w", err)
	}

	return resultado(tarefa.ID, tarefa.Numero, tarefa.Ano, tarefa.Titulo, tarefa.Prioridade, tarefa.Complexidade, "tarefa criada e disponivel na fila"), nil
}

// AtualizarTarefa altera título, descrição, prioridade e complexidade de uma tarefa livre ou do usuário.
func (t *ToolService) AtualizarTarefa(ctx context.Context, usuarioID int32, in AtualizarTarefaInput) (*ToolResultado, error) {
	if in.ID <= 0 {
		return nil, fmt.Errorf("%w: id e obrigatorio", utils.ErrParametroInvalido)
	}

	var titulo pgtype.Text
	if strings.TrimSpace(in.Titulo) != "" {
		valido, err := validarTitulo(in.Titulo)
		if err != nil {
			return nil, err
		}
		titulo = pgtype.Text{String: valido, Valid: true}
	}
	prioridade, complexidade, err := validarAtributos(in.Prioridade, in.Complexidade, false)
	if err != nil {
		return nil, err
	}
	descricao := descricaoParaGravar(in.Descricao)

	if !titulo.Valid && !descricao.Valid && !prioridade.Valid && !complexidade.Valid {
		return nil, fmt.Errorf("%w: informe ao menos um campo para atualizar", utils.ErrParametroInvalido)
	}

	tarefa, err := t.repository.AtualizarTarefa(ctx, repository.AtualizarTarefaParams{
		ID:           in.ID,
		UsuarioID:    usuarioID,
		Titulo:       titulo,
		Descricao:    descricao,
		Prioridade:   prioridade,
		Complexidade: complexidade,
	})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("erro ao atualizar tarefa: %w", err)
		}
		if _, errLeitura := t.repository.GetTarefaById(ctx, in.ID); errLeitura != nil {
			if errors.Is(errLeitura, pgx.ErrNoRows) {
				return nil, utils.ErrTarefaNaoEncontrada
			}
			return nil, fmt.Errorf("erro ao diagnosticar tarefa: %w", errLeitura)
		}
		return nil, utils.ErrTarefaJaAssumida
	}

	return resultado(tarefa.ID, tarefa.Numero, tarefa.Ano, tarefa.Titulo, tarefa.Prioridade, tarefa.Complexidade, "tarefa atualizada"), nil
}

// AssumirTarefa atribui atomicamente uma tarefa disponível ao usuário e a coloca em andamento.
func (t *ToolService) AssumirTarefa(ctx context.Context, usuarioID, id int32) (*ToolResultado, error) {
	fila, err := t.carregarFila(ctx)
	if err != nil {
		return nil, err
	}

	tarefa, err := t.repository.AssumirTarefa(ctx, repository.AssumirTarefaParams{
		ID:                    id,
		UsuarioID:             usuarioID,
		SituacaoEmAndamentoID: fila.emAndamentoID,
		SituacaoDisponivelID:  fila.disponivelID,
	})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("erro ao assumir tarefa: %w", err)
		}
		return nil, t.diagnosticarAssumir(ctx, id, usuarioID)
	}

	return resultado(tarefa.ID, tarefa.Numero, tarefa.Ano, tarefa.Titulo, tarefa.Prioridade, tarefa.Complexidade, "tarefa assumida e em andamento"), nil
}

// ConcluirTarefa conclui uma tarefa em andamento do usuário. O resumo do que foi feito é registrado no histórico.
func (t *ToolService) ConcluirTarefa(ctx context.Context, usuarioID, id int32, resumo string) (*ToolResultado, error) {
	fila, err := t.carregarFila(ctx)
	if err != nil {
		return nil, err
	}

	tarefa, err := t.repository.ConcluirTarefa(ctx, repository.ConcluirTarefaParams{
		ID:                    id,
		UsuarioID:             usuarioID,
		SituacaoEmAndamentoID: fila.emAndamentoID,
		SituacaoConclusaoID:   fila.conclusaoID,
		Resumo:                textoOpcional(resumo),
	})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("erro ao concluir tarefa: %w", err)
		}
		return nil, t.diagnosticarPosse(ctx, id, usuarioID)
	}

	return resultado(tarefa.ID, tarefa.Numero, tarefa.Ano, tarefa.Titulo, tarefa.Prioridade, tarefa.Complexidade, "tarefa concluida"), nil
}

// DevolverTarefa devolve à fila uma tarefa em andamento do usuário. O motivo é registrado no histórico.
func (t *ToolService) DevolverTarefa(ctx context.Context, usuarioID, id int32, motivo string) (*ToolResultado, error) {
	fila, err := t.carregarFila(ctx)
	if err != nil {
		return nil, err
	}

	tarefa, err := t.repository.DevolverTarefa(ctx, repository.DevolverTarefaParams{
		ID:                    id,
		UsuarioID:             usuarioID,
		SituacaoEmAndamentoID: fila.emAndamentoID,
		SituacaoDisponivelID:  fila.disponivelID,
		Motivo:                textoOpcional(motivo),
	})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("erro ao devolver tarefa: %w", err)
		}
		return nil, t.diagnosticarPosse(ctx, id, usuarioID)
	}

	return resultado(tarefa.ID, tarefa.Numero, tarefa.Ano, tarefa.Titulo, tarefa.Prioridade, tarefa.Complexidade, "tarefa devolvida para a fila"), nil
}

// diagnosticarAssumir explica por que um UPDATE de assumir não afetou nenhuma linha.
func (t *ToolService) diagnosticarAssumir(ctx context.Context, id, usuarioID int32) error {
	existente, err := t.repository.GetTarefaById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return utils.ErrTarefaNaoEncontrada
		}
		return fmt.Errorf("erro ao diagnosticar tarefa: %w", err)
	}
	if existente.SituacaoEncerraTarefa.Valid && existente.SituacaoEncerraTarefa.Bool {
		return utils.ErrTarefaJaEncerrada
	}
	if existente.ResponsavelID.Valid && existente.ResponsavelID.Int32 != usuarioID {
		return utils.ErrTarefaJaAssumida
	}
	return utils.ErrSituacaoInesperada
}

// diagnosticarPosse explica por que um UPDATE de concluir/devolver não afetou nenhuma linha.
func (t *ToolService) diagnosticarPosse(ctx context.Context, id, usuarioID int32) error {
	existente, err := t.repository.GetTarefaById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return utils.ErrTarefaNaoEncontrada
		}
		return fmt.Errorf("erro ao diagnosticar tarefa: %w", err)
	}
	if !existente.ResponsavelID.Valid {
		return fmt.Errorf("%w: a tarefa esta disponivel, use assumir_tarefa antes", utils.ErrSituacaoInesperada)
	}
	if existente.ResponsavelID.Int32 != usuarioID {
		return utils.ErrTarefaNaoPertenceAoUsuario
	}
	if existente.SituacaoEncerraTarefa.Valid && existente.SituacaoEncerraTarefa.Bool {
		return utils.ErrTarefaJaEncerrada
	}
	return utils.ErrSituacaoInesperada
}

func limiteNormalizado(limite int32) int32 {
	switch {
	case limite <= 0:
		return limitePadrao
	case limite > limiteMaximo:
		return limiteMaximo
	default:
		return limite
	}
}

func validarTitulo(titulo string) (string, error) {
	titulo = strings.TrimSpace(titulo)
	if titulo == "" {
		return "", fmt.Errorf("%w: titulo e obrigatorio", utils.ErrParametroInvalido)
	}
	if utf8.RuneCountInString(titulo) > tituloMaxRunas {
		return "", fmt.Errorf("%w: titulo deve ter no maximo %d caracteres", utils.ErrParametroInvalido, tituloMaxRunas)
	}
	return titulo, nil
}

func validarAtributos(prioridade, complexidade string, aplicarPadrao bool) (pgtype.Text, pgtype.Text, error) {
	p := strings.TrimSpace(prioridade)
	c := strings.TrimSpace(complexidade)
	prio, comp, err := tarefaservice.ValidarAtributosFila(tarefaservice.AtributosFila{Prioridade: &p, Complexidade: &c}, aplicarPadrao)
	if err != nil {
		return pgtype.Text{}, pgtype.Text{}, fmt.Errorf("%w: %s", utils.ErrParametroInvalido, err.Error())
	}
	return prio, comp, nil
}

// descricaoParaGravar converte o texto puro do agente em HTML, formato que a interface renderiza.
// Texto vazio resulta em NULL (campo omitido).
func descricaoParaGravar(texto string) pgtype.Text {
	html := utils.TextoParaHtml(texto)
	return pgtype.Text{String: html, Valid: html != ""}
}

func textoOpcional(texto string) pgtype.Text {
	texto = strings.TrimSpace(texto)
	return pgtype.Text{String: texto, Valid: texto != ""}
}

func referencia(numero, ano int32) string {
	return fmt.Sprintf("%d/%d", numero, ano)
}

func responsavel(id pgtype.Int4, usuarioID int32) string {
	switch {
	case !id.Valid:
		return responsavelNinguem
	case id.Int32 == usuarioID:
		return responsavelVoce
	default:
		return responsavelOutro
	}
}

func truncar(texto string, maxRunas int) string {
	if utf8.RuneCountInString(texto) <= maxRunas {
		return texto
	}
	return string([]rune(texto)[:maxRunas]) + "\n[... truncado]"
}

func resultado(id, numero, ano int32, titulo, prioridade string, complexidade pgtype.Text, mensagem string) *ToolResultado {
	return &ToolResultado{
		ID:           id,
		Referencia:   referencia(numero, ano),
		Titulo:       titulo,
		Prioridade:   prioridade,
		Complexidade: complexidade.String,
		Mensagem:     mensagem,
	}
}
