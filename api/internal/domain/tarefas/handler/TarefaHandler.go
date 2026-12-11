package handler

import (
	"net/http"
	"strconv"
	authservice "tasks/internal/domain/auth/service"
	"tasks/internal/domain/tarefas/model"
	"tasks/internal/domain/tarefas/service"
	usuarioservice "tasks/internal/domain/usuarios/service"
	"tasks/internal/middleware"
	usuariomodel "tasks/internal/domain/usuarios/model"
	"tasks/internal/utils"

	"github.com/gin-gonic/gin"
)

type TarefaHandler struct {
	service      *service.TarefaService
	anexoService *service.TarefaAnexoService
	usuarioService *usuarioservice.UsuarioService
	
}

type TarefaHandlerConfig struct {
	Router         gin.IRouter
	Service        *service.TarefaService
	UsuarioService *usuarioservice.UsuarioService
	AnexoService   *service.TarefaAnexoService
	Auth           *authservice.AuthService
}

func NewTarefaHandler(cfg TarefaHandlerConfig) *TarefaHandler {
	handler := &TarefaHandler{
		service:        cfg.Service,
		anexoService:   cfg.AnexoService,
		usuarioService: cfg.UsuarioService,
	}
	group := cfg.Router.Group("/tarefas")
	group.Use(middleware.AuthMiddleware(cfg.Auth))

	group.GET("", handler.Listar)
	group.POST("", handler.Criar)
	group.GET("/:id", handler.BuscarPorId)
	group.GET("/:id/subtarefas", handler.ListarSubtarefas)
	group.PUT("/:id", handler.Atualizar)
	group.PUT("/:id/mover", handler.Mover)
	group.DELETE("/:id", handler.Remover)

	return handler
}

type CriarTarefaRequest struct {
	Titulo        string   `json:"titulo" binding:"required"`
	Descricao     string   `json:"descricao"`
	ProjetoID     int      `json:"projetoId" binding:"required"`
	ResponsavelID int      `json:"responsavelId"`
	Prioridade        *string `json:"prioridade"`
	Complexidade      *string `json:"complexidade"`
	SituacaoID    int      `json:"situacaoId" binding:"required"`
	TipoID        int      `json:"tipoId" binding:"required"`
	InicioPrevisto *string `json:"inicioPrevisto"`
	Prazo         *string  `json:"prazo"`
	TarefaPaiID   *int     `json:"tarefaPaiId"`
	Anexos        []string `json:"anexos"`
}

type AtualizarTarefaRequest struct {
	Titulo        string  `json:"titulo" binding:"required"`
	Descricao     string  `json:"descricao"`
	ProjetoID     int     `json:"projetoId" binding:"required"`
	ResponsavelID int     `json:"responsavelId"`
	Prioridade        *string `json:"prioridade"`
	Complexidade      *string `json:"complexidade"`
	SituacaoID    int     `json:"situacaoId" binding:"required"`
	TipoID        int     `json:"tipoId" binding:"required"`
	InicioPrevisto *string `json:"inicioPrevisto"`
	Prazo         *string  `json:"prazo"`
	TarefaPaiID   *int    `json:"tarefaPaiId"`
}

type MoverTarefaRequest struct {
	SituacaoID int32 `json:"situacaoId" binding:"required"`
}

func (h *TarefaHandler) Listar(ctx *gin.Context) {
	responsavelID := parseQueryInt(ctx, "responsavel_id")
	situacaoID := parseQueryInt(ctx, "situacao_id")
	tipoID := parseQueryInt(ctx, "tipo_id")
	projetoID := parseQueryInt(ctx, "projeto_id")
	busca := ctx.Query("busca")
	incluirEncerradas := ctx.Query("incluir_encerradas") == "true"

	tarefas, err := h.service.Listar(ctx.Request.Context(), model.FiltroListagem{
		ResponsavelID:     responsavelID,
		SituacaoID:        situacaoID,
		TipoID:            tipoID,
		ProjetoID:         projetoID,
		Busca:             busca,
		IncluirEncerradas: incluirEncerradas,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, utils.EnsureList(tarefas))
}

func (h *TarefaHandler) BuscarPorId(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return
	}

	tarefa, err := h.service.BuscarPorId(ctx.Request.Context(), int32(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, tarefa)
}

func (h *TarefaHandler) ListarSubtarefas(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return
	}

	subtarefas, err := h.service.ListarSubtarefas(ctx.Request.Context(), int32(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, utils.EnsureList(subtarefas))
}

func (h *TarefaHandler) Criar(ctx *gin.Context) {
	var req CriarTarefaRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "dados invalidos"})
		return
	}

	criadoPorID := middleware.GetUsuarioID(ctx)
	tarefa, err := h.service.Criar(ctx.Request.Context(), service.CriarTarefaInput{
		Titulo:         req.Titulo,
		Descricao:      &req.Descricao,
		ProjetoID:      req.ProjetoID,
		CriadoPorID:    int(criadoPorID),
		ResponsavelID:  req.ResponsavelID,
		SituacaoID:     &req.SituacaoID,
		TipoID:         &req.TipoID,
		InicioPrevisto: req.InicioPrevisto,
		Prazo:          req.Prazo,
		TarefaPaiID:    req.TarefaPaiID,
		AtributosFila:  service.AtributosFila{Prioridade: req.Prioridade, Complexidade: req.Complexidade},
	})
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if len(req.Anexos) > 0 && h.anexoService != nil {
		if _, err := h.anexoService.ConfirmarAnexos(ctx.Request.Context(), tarefa.ID, req.Anexos); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
	}

	if tarefa.ResponsavelID != nil {
		_ = h.usuarioService.NotificarUsuario(ctx, usuariomodel.CriarUsuarioNotificacao{
			ResponsavelId:       criadoPorID,
			TarefaId:            tarefa.ID,
			ProjetoId:           int32(tarefa.ProjetoID),
			UsuarioNotificadoId: int32(*tarefa.ResponsavelID),
		})
	}

	ctx.JSON(http.StatusCreated, tarefa)
}

func (h *TarefaHandler) Atualizar(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return
	}

	var req AtualizarTarefaRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "dados invalidos"})
		return
	}

	tarefa, err := h.service.Atualizar(ctx.Request.Context(), service.AtualizarTarefaInput{
		Id:             id,
		Titulo:         req.Titulo,
		Descricao:      req.Descricao,
		ProjetoID:      req.ProjetoID,
		ResponsavelID:  req.ResponsavelID,
		SituacaoID:     req.SituacaoID,
		TipoID:         req.TipoID,
		InicioPrevisto: req.InicioPrevisto,
		Prazo:          req.Prazo,
		TarefaPaiID:    req.TarefaPaiID,
		CriadoPorID:    int(middleware.GetUsuarioID(ctx)),
		Atributos:      service.AtributosFila{Prioridade: req.Prioridade, Complexidade: req.Complexidade},
	})
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, tarefa)
}

func (h *TarefaHandler) Remover(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return
	}

	if err := h.service.Remover(ctx.Request.Context(), int32(id)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "tarefa removida"})
}

func (h *TarefaHandler) Mover(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "id invalido"})
		return
	}

	var req MoverTarefaRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "situacao_id é obrigatório"})
		return
	}

	if err := h.service.Mover(ctx.Request.Context(), int32(id), req.SituacaoID, middleware.GetUsuarioID(ctx)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "tarefa movida"})
}

func parseQueryInt(ctx *gin.Context, key string) int {
	value := ctx.Query(key)
	if value == "" {
		return 0
	}
	v, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return v
}
