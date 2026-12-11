package handler

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	authservice "tasks/internal/domain/auth/service"
	filaservice "tasks/internal/domain/fila/service"
	projetoservice "tasks/internal/domain/projetos/service"
	tarefamodel "tasks/internal/domain/tarefas/model"
	tarefaservice "tasks/internal/domain/tarefas/service"

	"tasks/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ToolResultado struct {
	ID           int32  `json:"id"`
	Referencia   string `json:"referencia"`
	Titulo       string `json:"titulo"`
	Prioridade   string `json:"prioridade"`
	Complexidade string `json:"complexidade,omitempty"`
	Mensagem     string `json:"mensagem"`
}

type ToolHandler struct {
	tarefaService   *tarefaservice.TarefaService
	projetosService *projetoservice.ProjetoService
	filaService     *filaservice.FilaService
	authService     *authservice.AuthService
	server          *mcp.Server
}

type ToolHandlerConfig struct {
	Router          gin.IRouter
	AuthService     *authservice.AuthService
	TarefaService   *tarefaservice.TarefaService
	FilaService     *filaservice.FilaService
	ProjetosService *projetoservice.ProjetoService
}

func NewToolHandler(cfg ToolHandlerConfig) *ToolHandler {
	h := &ToolHandler{
		authService:     cfg.AuthService,
		tarefaService:   cfg.TarefaService,
		projetosService: cfg.ProjetosService,
		filaService:     cfg.FilaService,
	}
	h.server = h.novoServidor()

	streamable := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return h.server
	}, nil)
	protegido := auth.RequireBearerToken(h.verificarToken, nil)(streamable)

	cfg.Router.Any("/mcp", gin.WrapH(protegido))
	return h
}

func (h *ToolHandler) verificarToken(_ context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
	claims, err := h.authService.ValidarTokenAgente(token)
	if err != nil || claims.ExpiresAt == nil {
		return nil, auth.ErrInvalidToken
	}
	return &auth.TokenInfo{
		UserID:     strconv.Itoa(int(claims.UsuarioID)),
		Expiration: claims.ExpiresAt.Time,
	}, nil
}

func usuarioID(req *mcp.CallToolRequest) (int32, error) {
	if req == nil || req.Extra == nil || req.Extra.TokenInfo == nil {
		return 0, errors.New("requisicao sem autenticacao")
	}
	id, err := strconv.ParseInt(req.Extra.TokenInfo.UserID, 10, 32)
	if err != nil || id <= 0 {
		return 0, errors.New("token sem usuario valido")
	}
	return int32(id), nil
}

func erroTool(err error) error {
	status, msg := utils.MapFilaError(err)
	if status == http.StatusInternalServerError {
		log.Printf("mcp: erro interno: %v", err)
		return errors.New("erro interno ao processar a requisicao")
	}
	return errors.New(msg)
}

type vazio struct{}

type ToolProjeto struct {
	ID   int32  `json:"id"`
	Nome string `json:"nome"`
}

type listarProjetosSaida struct {
	Projetos []ToolProjeto `json:"projetos"`
}

type listarTarefasEntrada struct {
	Status    string `json:"status,omitempty" jsonschema:"disponiveis (padrao): tarefas livres na fila; minhas: tarefas atribuidas a voce que nao foram encerradas; abertas: todas as nao encerradas"`
	ProjetoID int32  `json:"projetoId,omitempty" jsonschema:"filtra por projeto (id de listar_projetos)"`
	Busca     string `json:"busca,omitempty" jsonschema:"texto para busca no titulo, descricao e projeto"`
	Limite    int32  `json:"limite,omitempty" jsonschema:"maximo de tarefas retornadas (padrao 20, maximo 50)"`
}

type ToolTarefaResumo struct {
	ID           int32  `json:"id"`
	Referencia   string `json:"referencia"`
	Titulo       string `json:"titulo"`
	Prioridade   string `json:"prioridade"`
	Complexidade string `json:"complexidade,omitempty"`
	ProjetoID    int    `json:"projetoId"`
	ProjetoNome  string `json:"projetoNome"`
	Situacao     string `json:"situacao"`
	Responsavel  string `json:"responsavel"`
}

type ToolTarefa struct {
	ToolTarefaResumo
	Descricao       string `json:"descricao,omitempty"`
	Prazo           string `json:"prazo,omitempty"`
	ProjetoDetalhes string `json:"projetoDetalhes,omitempty"`
	Encerrada       bool   `json:"encerrada"`
}

type listarTarefasSaida struct {
	Tarefas []ToolTarefaResumo `json:"tarefas"`
}

type tarefaIDEntrada struct {
	ID int32 `json:"id" jsonschema:"id da tarefa"`
}

type criarTarefaEntrada struct {
	Titulo       string `json:"titulo" jsonschema:"titulo curto e objetivo (ate 255 caracteres)"`
	ProjetoID    int32  `json:"projetoId" jsonschema:"id do projeto (use listar_projetos)"`
	Descricao    string `json:"descricao,omitempty" jsonschema:"fragmento HTML com o que deve ser feito e o critério de pronto"`
	Prioridade   string `json:"prioridade,omitempty" jsonschema:"baixa, media (padrao) ou alta"`
	Complexidade string `json:"complexidade,omitempty" jsonschema:"baixa, media ou alta"`
}

type atualizarTarefaEntrada struct {
	ID           int32  `json:"id" jsonschema:"id da tarefa"`
	Titulo       string `json:"titulo,omitempty" jsonschema:"novo titulo; omita para manter"`
	Descricao    string `json:"descricao,omitempty" jsonschema:"nova descrição como fragmento HTML (substitui a atual). Omita para manter"`
	Prioridade   string `json:"prioridade,omitempty" jsonschema:"baixa, media ou alta; omita para manter"`
	Complexidade string `json:"complexidade,omitempty" jsonschema:"baixa, media ou alta; omita para manter"`
}

type concluirTarefaEntrada struct {
	ID     int32  `json:"id" jsonschema:"id da tarefa"`
	Resumo string `json:"resumo,omitempty" jsonschema:"o que foi feito e o resultado, registrado no historico da tarefa"`
}

type devolverTarefaEntrada struct {
	ID     int32  `json:"id" jsonschema:"id da tarefa"`
	Motivo string `json:"motivo,omitempty" jsonschema:"por que nao foi possivel concluir, registrado no historico da tarefa"`
}

func (h *ToolHandler) listarProjetos(ctx context.Context, _ *mcp.CallToolRequest, _ vazio) (*mcp.CallToolResult, listarProjetosSaida, error) {
	projetos, err := h.projetosService.Listar(ctx)
	if err != nil {
		return nil, listarProjetosSaida{}, erroTool(err)
	}
	saida := listarProjetosSaida{Projetos: make([]ToolProjeto, 0, len(projetos))}
	for _, p := range projetos {
		saida.Projetos = append(saida.Projetos, ToolProjeto{ID: p.ID, Nome: p.Nome})
	}
	return nil, saida, nil
}

func (h *ToolHandler) listarTarefas(ctx context.Context, req *mcp.CallToolRequest, in listarTarefasEntrada) (*mcp.CallToolResult, listarTarefasSaida, error) {
	uid, err := usuarioID(req)
	if err != nil {
		return nil, listarTarefasSaida{}, err
	}
	tarefas, err := h.filaService.ListarParaAgente(ctx, uid, in.ProjetoID, in.Status, in.Busca, in.Limite)
	if err != nil {
		return nil, listarTarefasSaida{}, erroTool(err)
	}
	saida := listarTarefasSaida{Tarefas: make([]ToolTarefaResumo, 0, len(tarefas))}
	for _, t := range tarefas {
		saida.Tarefas = append(saida.Tarefas, ToolTarefaResumo{
			ID: t.ID, Referencia: referencia(t.Numero, t.Ano), Titulo: t.Titulo,
			Prioridade: t.Prioridade, Complexidade: texto(t.Complexidade),
			ProjetoID: t.ProjetoID, ProjetoNome: t.ProjetoNome, Situacao: t.SituacaoDescricao,
			Responsavel: responsavel(t.ResponsavelID, uid),
		})
	}
	return nil, saida, nil
}

func (h *ToolHandler) buscarTarefa(ctx context.Context, req *mcp.CallToolRequest, in tarefaIDEntrada) (*mcp.CallToolResult, ToolTarefa, error) {
	uid, err := usuarioID(req)
	if err != nil {
		return nil, ToolTarefa{}, err
	}
	t, err := h.tarefaService.BuscarPorId(ctx, in.ID)
	if err != nil {
		if errors.Is(err, tarefamodel.ErrNaoEncontrado) {
			err = utils.ErrTarefaNaoEncontrada
		}
		return nil, ToolTarefa{}, erroTool(err)
	}
	projeto, err := h.projetosService.BuscarPorId(ctx, int32(t.ProjetoID))
	if err != nil {
		return nil, ToolTarefa{}, erroTool(err)
	}
	saida := ToolTarefa{
		ToolTarefaResumo: ToolTarefaResumo{
			ID: t.ID, Referencia: referencia(t.Numero, t.Ano), Titulo: t.Titulo,
			Prioridade: t.Prioridade, Complexidade: texto(t.Complexidade),
			ProjetoID: t.ProjetoID, ProjetoNome: t.ProjetoNome, Situacao: t.SituacaoDescricao,
			Responsavel: responsavel(t.ResponsavelID, uid),
		},
		Descricao:       utils.HtmlParaTexto(texto(t.Descricao)),
		ProjetoDetalhes: truncar(texto(projeto.Detalhes), 8000),
		Encerrada:       t.SituacaoEncerraTarefa != nil && *t.SituacaoEncerraTarefa,
	}
	if t.Prazo != nil {
		saida.Prazo = t.Prazo.Format("2006-01-02")
	}
	return nil, saida, nil
}

func (h *ToolHandler) criarTarefa(ctx context.Context, req *mcp.CallToolRequest, in criarTarefaEntrada) (*mcp.CallToolResult, ToolResultado, error) {
	uid, err := usuarioID(req)
	if err != nil {
		return nil, ToolResultado{}, err
	}
	titulo := strings.TrimSpace(in.Titulo)
	if utf8.RuneCountInString(titulo) > 255 {
		return nil, ToolResultado{}, erroTool(fmt.Errorf("%w: título deve ter no máximo 255 caracteres", utils.ErrParametroInvalido))
	}
	prioridade := strings.TrimSpace(in.Prioridade)
	if prioridade == "" {
		prioridade = "media"
	}
	complexidade := strings.TrimSpace(in.Complexidade)
	res, err := h.filaService.CriarRapida(ctx, titulo, in.ProjetoID, filaservice.CriarRapidaOpcionais{
		Descricao: utils.NormalizarDescricaoHtml(in.Descricao), Prioridade: &prioridade, Complexidade: &complexidade,
	}, uid)
	if err != nil {
		return nil, ToolResultado{}, erroTool(err)
	}
	return nil, resultado(res.ID, res.Numero, res.Ano, res.Titulo, res.Prioridade, res.Complexidade, "tarefa criada e disponivel na fila"), nil
}

func (h *ToolHandler) atualizarTarefa(ctx context.Context, req *mcp.CallToolRequest, in atualizarTarefaEntrada) (*mcp.CallToolResult, ToolResultado, error) {
	uid, err := usuarioID(req)
	if err != nil {
		return nil, ToolResultado{}, err
	}
	res, err := h.tarefaService.AtualizarComoAgente(ctx, in.ID, uid, in.Titulo, in.Descricao, in.Prioridade, in.Complexidade)
	if err != nil {
		return nil, ToolResultado{}, erroTool(err)
	}
	return nil, resultado(res.ID, res.Numero, res.Ano, res.Titulo, res.Prioridade, res.Complexidade, "tarefa atualizada"), nil
}

func (h *ToolHandler) assumirTarefa(ctx context.Context, req *mcp.CallToolRequest, in tarefaIDEntrada) (*mcp.CallToolResult, ToolResultado, error) {
	uid, err := usuarioID(req)
	if err != nil {
		return nil, ToolResultado{}, err
	}
	res, err := h.filaService.Assumir(ctx, in.ID, uid)
	if err != nil {
		return nil, ToolResultado{}, erroTool(err)
	}
	return nil, resultado(res.ID, res.Numero, res.Ano, res.Titulo, res.Prioridade, res.Complexidade, "tarefa assumida e em andamento"), nil
}

func (h *ToolHandler) concluirTarefa(ctx context.Context, req *mcp.CallToolRequest, in concluirTarefaEntrada) (*mcp.CallToolResult, ToolResultado, error) {
	uid, err := usuarioID(req)
	if err != nil {
		return nil, ToolResultado{}, err
	}
	res, err := h.filaService.ConcluirComResumo(ctx, in.ID, uid, in.Resumo)
	if err != nil {
		return nil, ToolResultado{}, erroTool(err)
	}
	return nil, resultado(res.ID, res.Numero, res.Ano, res.Titulo, res.Prioridade, res.Complexidade, "tarefa concluida"), nil
}

func (h *ToolHandler) devolverTarefa(ctx context.Context, req *mcp.CallToolRequest, in devolverTarefaEntrada) (*mcp.CallToolResult, ToolResultado, error) {
	uid, err := usuarioID(req)
	if err != nil {
		return nil, ToolResultado{}, err
	}
	res, err := h.filaService.Devolver(ctx, in.ID, uid, &in.Motivo)
	if err != nil {
		return nil, ToolResultado{}, erroTool(err)
	}
	return nil, resultado(res.ID, res.Numero, res.Ano, res.Titulo, res.Prioridade, res.Complexidade, "tarefa devolvida para a fila"), nil
}

func referencia(numero, ano int) string {
	return fmt.Sprintf("%d/%d", numero, ano)
}

func responsavel(id *int, usuarioID int32) string {
	switch {
	case id == nil:
		return "ninguem"
	case *id == int(usuarioID):
		return "voce"
	default:
		return "outro"
	}
}

func texto(valor *string) string {
	if valor == nil {
		return ""
	}
	return *valor
}

func truncar(texto string, maxRunas int) string {
	if utf8.RuneCountInString(texto) <= maxRunas {
		return texto
	}
	return string([]rune(texto)[:maxRunas]) + "\n[... truncado]"
}

func resultado(id int32, numero, ano int, titulo, prioridade string, complexidade *string, mensagem string) ToolResultado {
	return ToolResultado{
		ID: id, Referencia: referencia(numero, ano), Titulo: titulo,
		Prioridade: prioridade, Complexidade: texto(complexidade), Mensagem: mensagem,
	}
}

func (h *ToolHandler) novoServidor() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "tasks", Version: "v0.1.0"}, &mcp.ServerOptions{
		Instructions: "Gerenciador de tarefas em fila. Fluxo: listar_tarefas (disponiveis) -> buscar_tarefa -> " +
			"assumir_tarefa -> executar o trabalho -> concluir_tarefa com um resumo. " +
			"Se nao for possivel concluir, use devolver_tarefa com o motivo. " +
			"Para registrar trabalho novo, use listar_projetos e criar_tarefa. " +
			"Ao criar ou atualizar uma tarefa, envie o campo descricao como um fragmento HTML. " +
			"Use <p> para parágrafos, <br> para quebras de linha e <ul> com <li> para listas.",
	})

	somenteLeitura := &mcp.ToolAnnotations{ReadOnlyHint: true}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "listar_projetos",
		Description: "Lista os projetos (id e nome). Use o id para criar tarefas ou filtrar listagens.",
		Annotations: somenteLeitura,
	}, h.listarProjetos)

	mcp.AddTool(server, &mcp.Tool{
		Name: "listar_tarefas",
		Description: "Lista tarefas de forma resumida (sem descricao), da mais prioritaria para a menos, e entre iguais a mais antiga primeiro. " +
			"Por padrao mostra as disponiveis na fila. Use buscar_tarefa para ler uma tarefa completa.",
		Annotations: somenteLeitura,
	}, h.listarTarefas)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "buscar_tarefa",
		Description: "Retorna a tarefa completa: descricao, prazo, situacao, responsavel e os detalhes do projeto (contexto para executar o trabalho).",
		Annotations: somenteLeitura,
	}, h.buscarTarefa)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "criar_tarefa",
		Description: "Cria uma tarefa disponivel na fila, sem responsavel. Para trabalhar nela, use assumir_tarefa em seguida.",
	}, h.criarTarefa)

	mcp.AddTool(server, &mcp.Tool{
		Name: "atualizar_tarefa",
		Description: "Altera titulo, descricao, prioridade ou complexidade. So funciona em tarefa disponivel ou atribuida a voce. " +
			"Campos omitidos nao mudam. Para mudar a situacao use assumir, concluir ou devolver.",
	}, h.atualizarTarefa)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "assumir_tarefa",
		Description: "Atribui a tarefa disponivel a voce e a coloca em andamento. Falha se outra pessoa ja a assumiu.",
	}, h.assumirTarefa)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "concluir_tarefa",
		Description: "Conclui uma tarefa que voce assumiu. Informe um resumo do que foi feito: ele fica no historico da tarefa.",
	}, h.concluirTarefa)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "devolver_tarefa",
		Description: "Devolve a tarefa que voce assumiu para a fila, quando nao for possivel conclui-la. Informe o motivo.",
	}, h.devolverTarefa)

	return server
}
