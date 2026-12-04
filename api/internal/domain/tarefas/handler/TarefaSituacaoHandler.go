package handler

import (
	"net/http"
	"strconv"
	authservice "tasks/internal/domain/auth/service"
	"tasks/internal/domain/tarefas/service"
	"tasks/internal/middleware"
	"tasks/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

type TarefaSituacaoHandler struct {
	service *service.TarefaSituacaoService
}

type TarefaSituacaoHandlerConfig struct {
	Router  gin.IRouter
	Service *service.TarefaSituacaoService
	Auth    *authservice.AuthService
}

func NewTarefaSituacaoHandler(cfg TarefaSituacaoHandlerConfig) *TarefaSituacaoHandler {
	handler := &TarefaSituacaoHandler{service: cfg.Service}
	group := cfg.Router.Group("/tarefas-situacoes")
	group.Use(middleware.AuthMiddleware(cfg.Auth))

	group.GET("", handler.Listar)
	group.POST("", handler.Criar)
	group.GET("/:id", handler.BuscarPorId)
	group.PUT("/:id", handler.Atualizar)
	group.DELETE("/:id", handler.Remover)

	return handler
}

type CriarTarefaSituacaoRequest struct {
	Descricao     string `json:"descricao" binding:"required"`
	EncerraTarefa bool   `json:"encerra_tarefa"`
	Cor           string `json:"cor"`
}

type AtualizarTarefaSituacaoRequest struct {
	Descricao     string `json:"descricao" binding:"required"`
	EncerraTarefa bool   `json:"encerra_tarefa"`
	Cor           string `json:"cor"`
}

type TarefaSituacaoResponse struct {
	ID            int32            `json:"id"`
	Descricao     string           `json:"descricao"`
	EncerraTarefa pgtype.Bool      `json:"encerra_tarefa"`
	Cor           pgtype.Text      `json:"cor"`
	CriadoEm      pgtype.Timestamp `json:"criado_em"`
	AtualizadoEm  pgtype.Timestamp `json:"atualizado_em"`
}

func paraTarefaSituacaoResponse(id int32, descricao string, encerraTarefa pgtype.Bool, cor pgtype.Text, criadoEm, atualizadoEm pgtype.Timestamp) TarefaSituacaoResponse {
	return TarefaSituacaoResponse{
		ID:            id,
		Descricao:     descricao,
		EncerraTarefa: encerraTarefa,
		Cor:           cor,
		CriadoEm:      criadoEm,
		AtualizadoEm:  atualizadoEm,
	}
}

func (h *TarefaSituacaoHandler) Listar(ctx *gin.Context) {
	situacoes, err := h.service.Listar(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	respostas := make([]TarefaSituacaoResponse, 0, len(situacoes))
	for _, s := range situacoes {
		respostas = append(respostas, paraTarefaSituacaoResponse(s.ID, s.Descricao, s.EncerraTarefa, s.Cor, s.CriadoEm, s.AtualizadoEm))
	}
	ctx.JSON(http.StatusOK, utils.EnsureList(respostas))
}

func (h *TarefaSituacaoHandler) BuscarPorId(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return
	}

	situacao, err := h.service.BuscarPorId(ctx.Request.Context(), int32(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, paraTarefaSituacaoResponse(situacao.ID, situacao.Descricao, situacao.EncerraTarefa, situacao.Cor, situacao.CriadoEm, situacao.AtualizadoEm))
}

func (h *TarefaSituacaoHandler) Criar(ctx *gin.Context) {
	var req CriarTarefaSituacaoRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "dados invalidos"})
		return
	}

	situacao, err := h.service.Criar(ctx.Request.Context(), req.Descricao, req.EncerraTarefa, req.Cor)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, paraTarefaSituacaoResponse(situacao.ID, situacao.Descricao, situacao.EncerraTarefa, situacao.Cor, situacao.CriadoEm, situacao.AtualizadoEm))
}

func (h *TarefaSituacaoHandler) Atualizar(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return
	}

	var req AtualizarTarefaSituacaoRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "dados invalidos"})
		return
	}

	situacao, err := h.service.Atualizar(ctx.Request.Context(), int32(id), req.Descricao, req.EncerraTarefa, req.Cor)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, paraTarefaSituacaoResponse(situacao.ID, situacao.Descricao, situacao.EncerraTarefa, situacao.Cor, situacao.CriadoEm, situacao.AtualizadoEm))
}

func (h *TarefaSituacaoHandler) Remover(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return
	}

	if err := h.service.Remover(ctx.Request.Context(), int32(id)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "situacao removida"})
}
