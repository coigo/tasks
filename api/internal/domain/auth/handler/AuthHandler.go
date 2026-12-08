package handler

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"tasks/internal/domain/auth/service"
	"tasks/internal/middleware"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

type AuthHandlerConfig struct {
	Router      gin.IRouter
	AuthService *service.AuthService
}

func NewAuthHandler(cfg AuthHandlerConfig) *AuthHandler {
	handler := &AuthHandler{
		authService: cfg.AuthService,
	}

	group := cfg.Router.Group("/auth")
	group.POST("/login", handler.Login)
	group.POST("/refresh", handler.Refresh)
	group.POST("/agente-token", middleware.AuthMiddleware(cfg.AuthService), handler.GerarTokenAgente)

	return handler
}

type LoginRequest struct {
	Usuario string `json:"usuario" binding:"required"`
	Senha string `json:"senha" binding:"required"`
}

func (h *AuthHandler) Login(ctx *gin.Context) {
	bodyBytes, _ := io.ReadAll(ctx.Request.Body)
	fmt.Println("> login body cru:", string(bodyBytes))

	// devolve o body pro request, senão ShouldBindJSON não vai conseguir ler nada
	ctx.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var req LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "dados invalidos"})
		return
	}
	tokens, usuario, err := h.authService.Login(ctx.Request.Context(), req.Usuario, req.Senha)
	fmt.Println(err)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"tokens": tokens,
		"usuario": gin.H{
			"id":    usuario.ID,
			"nome":  usuario.Nome,
			"usuario": usuario.Usuario,
		},
	})
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (h *AuthHandler) Refresh(ctx *gin.Context) {
	var req RefreshRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "refresh token obrigatorio"})
		return
	}

	tokens, err := h.authService.Refresh(ctx.Request.Context(), req.RefreshToken)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, tokens)
}

// GerarTokenAgente emite o JWT que o usuário autenticado configura no agente (MCP).
func (h *AuthHandler) GerarTokenAgente(ctx *gin.Context) {
	usuarioID := middleware.GetUsuarioID(ctx)
	usuario, _ := ctx.Get("usuario")
	nome, _ := usuario.(string)

	token, expiraEm, err := h.authService.GerarTokenAgente(usuarioID, nome)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"token":     token,
		"expira_em": expiraEm.Unix(),
	})
}
