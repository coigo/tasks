package handler

import (
	"errors"
	"net/http"
	authservice "tasks/internal/domain/auth/service"
	"tasks/internal/domain/fila/service"
	"tasks/internal/middleware"

	"github.com/gin-gonic/gin"
)

type FilaConfiguracaoHandler struct {
	service *service.FilaConfiguracaoService
}

type FilaConfiguracaoHandlerConfig struct {
	Router  gin.IRouter
	Service *service.FilaConfiguracaoService
	Auth    *authservice.AuthService
}

func NewFilaConfiguracaoHandler(cfg FilaConfiguracaoHandlerConfig) *FilaConfiguracaoHandler {
	handler := &FilaConfiguracaoHandler{service: cfg.Service}
	group := cfg.Router.Group("/fila-configuracao")
	group.Use(middleware.AuthMiddleware(cfg.Auth))

	group.GET("", handler.Buscar)
	group.PUT("", handler.Atualizar)

	return handler
}

type AtualizarFilaConfiguracaoRequest struct {
	SituacaoEmAndamentoID *int32 `json:"situacaoEmAndamentoId" binding:"required"`
	SituacaoDisponivelID  *int32 `json:"situacaoDisponivelId" binding:"required"`
	SituacaoConclusaoID   *int32 `json:"situacaoConclusaoId" binding:"required"`
}

func (h *FilaConfiguracaoHandler) Buscar(ctx *gin.Context) {
	cfg, err := h.service.Buscar(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, cfg)
}

func (h *FilaConfiguracaoHandler) Atualizar(ctx *gin.Context) {
	var req AtualizarFilaConfiguracaoRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "dados invalidos: informe as tres situacoes da fila"})
		return
	}

	cfg, err := h.service.Atualizar(ctx.Request.Context(), *req.SituacaoEmAndamentoID, *req.SituacaoDisponivelID, *req.SituacaoConclusaoID)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrFilaConfiguracaoInvalida) {
			status = http.StatusBadRequest
		}
		ctx.JSON(status, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, cfg)
}
