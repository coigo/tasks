package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	authservice "tasks/internal/domain/auth/service"
	tarefaService "tasks/internal/domain/tarefas/service"
	projetosService "tasks/internal/domain/projetos/service"
	filaService "tasks/internal/domain/fila/service"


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
	tarefaService   *tarefaService.TarefaService
	projetosService *projetosService.ProjetoService
	filaService     *filaService.FilaService
	authService 	*authservice.AuthService
	server      	*mcp.Server
}

type ToolHandlerConfig struct {
	// Router deve ser a raiz do servidor: o MCP fica em /mcp, fora do grupo /api.
	Router      gin.IRouter
	Service     *service.ToolService
	AuthService *authservice.AuthService
}

func NewToolHandler(cfg ToolHandlerConfig) *ToolHandler {
	h := &ToolHandler{
		service:     cfg.Service,
		authService: cfg.AuthService,
	}
	h.server = h.novoServidor()

	streamable := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return h.server
	}, nil)
	protegido := auth.RequireBearerToken(h.verificarToken, nil)(streamable)

	// Any: o protocolo usa POST, GET e DELETE.
	cfg.Router.Any("/mcp", gin.WrapH(protegido))
	return h
}

// verificarToken aceita apenas o JWT de agente emitido por POST /api/auth/agente-token.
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

// usuarioID lê o usuário do token validado. Tools nunca recebem o usuário como argumento.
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

// erroTool devolve mensagens de negócio ao agente e esconde detalhes de erros internos.
func erroTool(err error) error {
	status, msg := utils.MapFilaError(err)
	if status == http.StatusInternalServerError {
		log.Printf("mcp: erro interno: %v", err)
		return errors.New("erro interno ao processar a requisicao")
	}
	return errors.New(msg)
}

type vazio struct{}

type listarProjetosSaida struct {
	Projetos []service.ToolProjeto `json:"projetos"`
}

type listarTarefasEntrada struct {
	Status    string `json:"status,omitempty" jsonschema:"disponiveis (padrao): tarefas livres na fila; minhas: tarefas atribuidas a voce que nao foram encerradas; abertas: todas as nao encerradas"`
	ProjetoID int32  `json:"projetoId,omitempty" jsonschema:"filtra por projeto (id de listar_projetos)"`
	Busca     string `json:"busca,omitempty" jsonschema:"texto para busca no titulo, descricao e projeto"`
	Limite    int32  `json:"limite,omitempty" jsonschema:"maximo de tarefas retornadas (padrao 20, maximo 50)"`
}

type listarTarefasSaida struct {
	Tarefas []service.ToolTarefaResumo `json:"tarefas"`
}

type tarefaIDEntrada struct {
	ID int32 `json:"id" jsonschema:"id da tarefa"`
}

type criarTarefaEntrada struct {
	Titulo       string `json:"titulo" jsonschema:"titulo curto e objetivo (ate 255 caracteres)"`
	ProjetoID    int32  `json:"projetoId" jsonschema:"id do projeto (use listar_projetos)"`
	Descricao    string `json:"descricao,omitempty" jsonschema:"texto puro com o que deve ser feito e o criterio de pronto; linha em branco separa paragrafos"`
	Prioridade   string `json:"prioridade,omitempty" jsonschema:"baixa, media (padrao) ou alta"`
	Complexidade string `json:"complexidade,omitempty" jsonschema:"baixa, media ou alta"`
}

type atualizarTarefaEntrada struct {
	ID           int32  `json:"id" jsonschema:"id da tarefa"`
	Titulo       string `json:"titulo,omitempty" jsonschema:"novo titulo; omita para manter"`
	Descricao    string `json:"descricao,omitempty" jsonschema:"nova descricao em texto puro (substitui a atual); omita para manter"`
	Tipo   string `json:"descricao,omitempty" jsonschema:"nova descricao em texto puro (substitui a atual); omita para manter"`
	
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

func criarTarefa (ctx context.Context, req *mcp.CallToolRequest, in criarTarefaEntrada) (*mcp.CallToolResult, interface{}, error) {
	uid, err := usuarioID(req)
	if err != nil {
		return nil, ToolResultado{}, err
	}

 	data := tarefaService.CriarTarefaInput{
		Titulo: in.Titulo, 
		Descricao: in.Descricao, 
		ProjetoID: in.ProjetoID,
		Prioridade: &in.Prioridade, 
		Complexidade: &in.Complexidade,
		CriadoPorID: int(uid),
		ResponsavelID: int(uid),
		SituacaoID: nil,
		TipoID: nil,
		InicioPrevisto: nil,
		Prazo: nil,
		TarefaPaiID: nil,
	}
	
	res, err := h.tarefaService.Criar(ctx, data)
	if err != nil {
		return nil, ToolResultado{}, erroTool(err)
	}
	return nil, *res, nil
}

func (h *ToolHandler) listarTarefas (ctx context.Context, req *mcp.CallToolRequest, in listarTarefasEntrada) (*mcp.CallToolResult, interface{}, error) {
	uid, err := usuarioID(req)
	if err != nil {
		return nil, listarTarefasSaida{}, err
	}
	tarefas, err := h.tarefaService.Listar(ctx, uid, service.ListarTarefasInput{
		ProjetoID: in.ProjetoID, Status: in.Status, Busca: in.Busca, Limite: in.Limite,
	})
	if err != nil {
		return nil, listarTarefasSaida{}, erroTool(err)
	}
	return nil, listarTarefasSaida{Tarefas: tarefas}, nil
}

func (h *ToolHandler) buscarTarefa (ctx context.Context, req *mcp.CallToolRequest, in tarefaIDEntrada) (*mcp.CallToolResult, interface{}, error) {

	tarefa, err := h.tarefaService.BuscarPorId(ctx, in.ID)
	if err != nil {
		return nil, ToolTarefa{}, erroTool(err)
	}
	return nil, *tarefa, nil
}

func (h *ToolHandler) criarTarefa (ctx context.Context, req *mcp.CallToolRequest, in criarTarefaEntrada) (*mcp.CallToolResult, interface{}, error) {
		uid, err := usuarioID(req)
		if err != nil {
			return nil, ToolResultado{}, err
		}

	 	data := tarefaService.CriarTarefaInput{
			Titulo: in.Titulo, 
			Descricao: in.Descricao, 
			ProjetoID: in.ProjetoID,
			Prioridade: &in.Prioridade, 
			Complexidade: &in.Complexidade,
			CriadoPorID: int(uid),
			ResponsavelID: int(uid),
			SituacaoID: nil,
			TipoID: nil,
			InicioPrevisto: nil,
			Prazo: nil,
			TarefaPaiID: nil,
		}
		
		res, err := h.tarefaService.Criar(ctx, data)
		if err != nil {
			return nil, ToolResultado{}, erroTool(err)
		}
		return nil, *res, nil
	}

func (h *ToolHandler) atualizarTarefa (ctx context.Context, req *mcp.CallToolRequest, in atualizarTarefaEntrada) (*mcp.CallToolResult, interface{}, error) {
	uid, err := usuarioID(req)
	if err != nil {
		return nil, ToolResultado{}, err
	}
	res, err := h.service.AtualizarTarefa(ctx, uid, service.AtualizarTarefaInput{
		ID: in.ID, Titulo: in.Titulo, Descricao: in.Descricao,
		Prioridade: in.Prioridade, Complexidade: in.Complexidade,
	})
	if err != nil {
		return nil, ToolResultado{}, erroTool(err)
	}
	return nil, *res, nil
}

func (h *ToolHandler) assumirTarefa (ctx context.Context, req *mcp.CallToolRequest, in tarefaIDEntrada) (*mcp.CallToolResult, interface{}, error) {
		uid, err := usuarioID(req)
		if err != nil {
			return nil, ToolResultado{}, err
		}
		res, err := h.service.AssumirTarefa(ctx, uid, in.ID)
		if err != nil {
			return nil, ToolResultado{}, erroTool(err)
		}
		return nil, *res, nil
	}

func (h *ToolHandler) concluirTarefa(ctx context.Context, req *mcp.CallToolRequest, in concluirTarefaEntrada) (*mcp.CallToolResult, interface{}, error) {
	uid, err := usuarioID(req)
	if err != nil {
		return nil, ToolResultado{}, err
	}
	res, err := h.service.ConcluirTarefa(ctx, uid, in.ID, in.Resumo)
	if err != nil {
		return nil, ToolResultado{}, erroTool(err)
	}
	return nil, *res, nil
}

func (h *ToolHandler) devolverTarefa (ctx context.Context, req *mcp.CallToolRequest, in devolverTarefaEntrada) (*mcp.CallToolResult, interface{}, error) {
	uid, err := usuarioID(req)
	if err != nil {
		return nil, ToolResultado{}, err
	}
	res, err := h.filaService.Devolver(ctx, uid, in.ID, &in.Motivo)
	if err != nil {
		return nil, ToolResultado{}, erroTool(err)
	}
	return nil, *res, nil
}

func (h *ToolHandler) listarProjetos (ctx context.Context, req *mcp.CallToolRequest, _ vazio) (*mcp.CallToolResult, interface{}, error) {
	projetos, err := h.service.ListarProjetos(ctx)
	if err != nil {
		return nil, listarProjetosSaida{}, erroTool(err)
	}
	return nil, listarProjetosSaida{Projetos: projetos}, nil
}

	
func (h *ToolHandler) novoServidor() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "tasks", Version: "v0.1.0"}, &mcp.ServerOptions{
		Instructions: "Gerenciador de tarefas em fila. Fluxo: listar_tarefas (disponiveis) -> buscar_tarefa -> " +
			"assumir_tarefa -> executar o trabalho -> concluir_tarefa com um resumo. " +
			"Se nao for possivel concluir, use devolver_tarefa com o motivo. " +
			"Para registrar trabalho novo, use listar_projetos e criar_tarefa.",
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
