package handler

import (
	"io"
	"net/http"
	"strconv"
	authservice "tasks/internal/domain/auth/service"
	"tasks/internal/domain/projetos/service"
	"tasks/internal/middleware"
	"tasks/internal/utils"

	"github.com/gin-gonic/gin"
)

type ProjetoHandler struct {
	service *service.ProjetoService
}

type ProjetoHandlerConfig struct {
	Router  gin.IRouter
	Service *service.ProjetoService
	Auth    *authservice.AuthService
}

func NewProjetoHandler(cfg ProjetoHandlerConfig) *ProjetoHandler {
	handler := &ProjetoHandler{service: cfg.Service}
	group := cfg.Router.Group("/projetos")
	group.Use(middleware.AuthMiddleware(cfg.Auth))

	group.GET("", handler.Listar)
	group.POST("", handler.Criar)
	group.GET("/:id", handler.BuscarPorId)
	group.PUT("/:id", handler.Atualizar)
	group.DELETE("/:id", handler.Remover)
	group.PATCH("/:id/detalhes", handler.AtualizarDetalhes)
	group.POST("/:id/detalhes", handler.ProjetoDetalheRAG)
	

	return handler
}

type CriarProjetoRequest struct {
	Nome string `json:"nome" binding:"required"`
}

type AtualizarProjetoRequest struct {
	Nome string `json:"nome" binding:"required"`
}

type AtualizarDetalhesRequest struct {
	Detalhes string `json:"detalhes"`
}

type ProjetoPromptRAGRequest struct {
	Prompt string `json:"prompt"`
}

func (h *ProjetoHandler) Listar(ctx *gin.Context) {
	projetos, err := h.service.Listar(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, utils.EnsureList(projetos))
}

func (h *ProjetoHandler) BuscarPorId(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return
	}

	projeto, err := h.service.BuscarPorId(ctx.Request.Context(), int32(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, projeto)
}

func (h *ProjetoHandler) Criar(ctx *gin.Context) {
	var req CriarProjetoRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "dados invalidos"})
		return
	}

	projeto, err := h.service.Criar(ctx.Request.Context(), req.Nome)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, projeto)
}

func (h *ProjetoHandler) Atualizar(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return
	}

	var req AtualizarProjetoRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "dados invalidos"})
		return
	}

	projeto, err := h.service.Atualizar(ctx.Request.Context(), int32(id), req.Nome)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, projeto)
}

func (h *ProjetoHandler) Remover(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return
	}

	if err := h.service.Remover(ctx.Request.Context(), int32(id)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "projeto removido"})
}

func (h *ProjetoHandler) AtualizarDetalhes(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return
	}

	var req AtualizarDetalhesRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "dados invalidos"})
		return
	}

	if err := h.service.AtualizarDetalhes(ctx.Request.Context(), int32(id), req.Detalhes); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "detalhes atualizados"})
}

func (h *ProjetoHandler) ProjetoDetalheRAG(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return
	}

	var req ProjetoPromptRAGRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "dados invalidos"})
		return
	}

	ch, err := h.service.ProjetoDetalheRAG(ctx.Request.Context(), int32(id), req.Prompt)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	
	ctx.Stream(func (w io.Writer) bool {
		event, ok := <- ch 
		if !ok {
			return false
		}
		if event.Err != nil {
			ctx.SSEvent("error", event.Err.Error())
			return false
		}
		ctx.SSEvent("data", event.Token)
		return true
		
	})
}
