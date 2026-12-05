package handler

import (
	"fmt"
	"net/http"
	"strconv"
	authservice "tasks/internal/domain/auth/service"
	"tasks/internal/domain/fila/service"
	"tasks/internal/middleware"
	"tasks/internal/utils"

	"github.com/gin-gonic/gin"
)

type FilaHandler struct {
	service *service.FilaService
}

type FilaHandlerConfig struct {
	Router  gin.IRouter
	Service *service.FilaService
	Auth    *authservice.AuthService
}

// NewFilaHandler cria o handler. O registro das rotas é feito em RegistrarRotas
// (tarefa 4.2), portanto nenhuma rota é registrada aqui.
func NewFilaHandler(cfg FilaHandlerConfig) *FilaHandler {
	return &FilaHandler{service: cfg.Service}
}

// RegistrarRotas registra o grupo /fila protegido pela autenticação existente.
func (h *FilaHandler) RegistrarRotas(router gin.IRouter, auth *authservice.AuthService) {
	group := router.Group("/fila")
	group.Use(middleware.AuthMiddleware(auth))

	group.GET("", h.Listar)
	group.GET("/atuais", h.Atuais)
	group.GET("/historico", h.Historico)
	group.POST("/rapida", h.CriarRapida)
	group.POST("/:id/assumir", h.Assumir)
	group.POST("/:id/concluir", h.Concluir)
	group.POST("/:id/devolver", h.Devolver)
}

type CriarTarefaRapidaRequest struct {
	Titulo            string  `json:"titulo"`
	ProjetoID         int32   `json:"projetoId"`
	Descricao         string  `json:"descricao"`
	Prioridade        *string `json:"prioridade"`
	Complexidade      *string `json:"complexidade"`
}

type DevolverTarefaRequest struct {
	Motivo *string `json:"motivo"`
}

func responderErroFila(ctx *gin.Context, err error) {
	status, msg := utils.MapFilaError(err)
	ctx.JSON(status, gin.H{"message": msg})
}

func parseIDFila(ctx *gin.Context) (int32, bool) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)
	if err != nil || id <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return 0, false
	}
	return int32(id), true
}

func (h *FilaHandler) Listar(ctx *gin.Context) {
	var projetoID int32
	if v := ctx.Query("projetoId"); v != "" {
		n, err := strconv.ParseInt(v, 10, 32)
		if err != nil || n <= 0 {
			responderErroFila(ctx, fmt.Errorf("%w: projetoId invalido", utils.ErrParametroInvalido))
			return
		}
		projetoID = int32(n)
	}

	usuarioID := middleware.GetUsuarioID(ctx)
	ordenarPor := ctx.Query("ordenarPor")

	// escopo=outros lista, somente para consulta, as tarefas em andamento de outros usuários.
	switch escopo := ctx.Query("escopo"); escopo {
	case "", "disponiveis":
		itens, err := h.service.Listar(ctx.Request.Context(), projetoID, ordenarPor, usuarioID)
		if err != nil {
			responderErroFila(ctx, err)
			return
		}
		ctx.JSON(http.StatusOK, utils.EnsureList(itens))
	case "outros":
		itens, err := h.service.ListarDeOutros(ctx.Request.Context(), projetoID, ordenarPor, usuarioID)
		if err != nil {
			responderErroFila(ctx, err)
			return
		}
		ctx.JSON(http.StatusOK, utils.EnsureList(itens))
	default:
		responderErroFila(ctx, fmt.Errorf("%w: escopo %q nao suportado (use disponiveis ou outros)", utils.ErrParametroInvalido, escopo))
	}
}

// Atuais responde 200 com a lista das tarefas em andamento do usuário (vazia quando não há).
func (h *FilaHandler) Atuais(ctx *gin.Context) {
	tarefas, err := h.service.TarefasAtuais(ctx.Request.Context(), middleware.GetUsuarioID(ctx))
	if err != nil {
		responderErroFila(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, tarefas)
}

func (h *FilaHandler) Historico(ctx *gin.Context) {
	itens, err := h.service.HistoricoHoje(ctx.Request.Context(), middleware.GetUsuarioID(ctx))
	if err != nil {
		responderErroFila(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, utils.EnsureList(itens))
}

func (h *FilaHandler) CriarRapida(ctx *gin.Context) {
	var req CriarTarefaRapidaRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "dados invalidos"})
		return
	}

	tarefa, err := h.service.CriarRapida(ctx.Request.Context(), req.Titulo, req.ProjetoID, service.CriarRapidaOpcionais{
		Descricao:         req.Descricao,
		Prioridade:        req.Prioridade,
		Complexidade:      req.Complexidade,
	}, middleware.GetUsuarioID(ctx))
	if err != nil {
		responderErroFila(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, tarefa)
}

func (h *FilaHandler) Assumir(ctx *gin.Context) {
	id, ok := parseIDFila(ctx)
	if !ok {
		return
	}
	tarefa, err := h.service.Assumir(ctx.Request.Context(), id, middleware.GetUsuarioID(ctx))
	if err != nil {
		responderErroFila(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, tarefa)
}

func (h *FilaHandler) Concluir(ctx *gin.Context) {
	id, ok := parseIDFila(ctx)
	if !ok {
		return
	}
	tarefa, err := h.service.Concluir(ctx.Request.Context(), id, middleware.GetUsuarioID(ctx))
	if err != nil {
		responderErroFila(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, tarefa)
}

func (h *FilaHandler) Devolver(ctx *gin.Context) {
	id, ok := parseIDFila(ctx)
	if !ok {
		return
	}
	// Corpo é opcional: ignora corpo vazio, mas rejeita JSON malformado.
	var req DevolverTarefaRequest
	if ctx.Request.ContentLength != 0 {
		if err := ctx.ShouldBindJSON(&req); err != nil && err.Error() != "EOF" {
			ctx.JSON(http.StatusBadRequest, gin.H{"message": "dados invalidos"})
			return
		}
	}
	tarefa, err := h.service.Devolver(ctx.Request.Context(), id, middleware.GetUsuarioID(ctx), req.Motivo)
	if err != nil {
		responderErroFila(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, tarefa)
}
