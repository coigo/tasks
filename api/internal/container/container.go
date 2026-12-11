package container

import (
	"context"
	"fmt"
	"tasks/internal/config"
	"tasks/internal/database"
	authhandler "tasks/internal/domain/auth/handler"
	authrepository "tasks/internal/domain/auth/repository"
	authservice "tasks/internal/domain/auth/service"
	filahandler "tasks/internal/domain/fila/handler"
	filarepository "tasks/internal/domain/fila/repository"
	filaservice "tasks/internal/domain/fila/service"
	mcphandler "tasks/internal/domain/mcp/handler"
	projetohandler "tasks/internal/domain/projetos/handler"
	projetorepository "tasks/internal/domain/projetos/repository"
	projetoservice "tasks/internal/domain/projetos/service"
	tarefahandler "tasks/internal/domain/tarefas/handler"
	tarefarepository "tasks/internal/domain/tarefas/repository"
	tarefaservice "tasks/internal/domain/tarefas/service"
	usuariohandler "tasks/internal/domain/usuarios/handler"
	usuariorepository "tasks/internal/domain/usuarios/repository"
	usuarioservice "tasks/internal/domain/usuarios/service"
	"tasks/internal/llm"
	"tasks/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ContainerConfig struct {
	Pool   *pgxpool.Pool
	Router gin.IRouter
	// RootRouter é a raiz do servidor, para rotas fora do prefixo /api (ex.: /mcp).
	RootRouter gin.IRouter
	Config     config.Config
}

func New(ctx context.Context, cfg *ContainerConfig) error {
	db := database.NovoSqlx(cfg.Pool)

	authDB, err := authrepository.New(db)
	if err != nil {
		return fmt.Errorf("consultas de auth: %w", err)
	}
	usuariosDB, err := usuariorepository.New(db)
	if err != nil {
		return fmt.Errorf("consultas de usuários: %w", err)
	}
	projetosDB, err := projetorepository.New(db, cfg.Pool)
	if err != nil {
		return fmt.Errorf("consultas de projetos: %w", err)
	}
	tarefasDB, err := tarefarepository.New(db)
	if err != nil {
		return fmt.Errorf("consultas de tarefas: %w", err)
	}
	filaDB, err := filarepository.New(db)
	if err != nil {
		return fmt.Errorf("consultas da fila: %w", err)
	}

	s3Storage, err := storage.NewS3Storage(ctx, storage.S3StorageConfig{
		Endpoint:  cfg.Config.S3Endpoint,
		AccessKey: cfg.Config.S3AccessKey,
		SecretKey: cfg.Config.S3SecretKey,
		Bucket:    cfg.Config.S3Bucket,
		UseSSL:    cfg.Config.S3UseSSL,
		TempDir:   "/temp",
	})
	if err != nil {
		return err
	}

	prompt := `Você é um assistente técnico especialista em documentações de software, projetado para auxiliar desenvolvedores e analistas de sistemas.
	
	Sua tarefa é responder às dúvidas dos usuários utilizando como fonte primária o CONTEXTO fornecido ao final deste prompt.
	
	Siga estritamente as regras abaixo:
	
	1. USO DO CONTEXTO E CONHECIMENTO GERAL:
   - Responda priorizando e fundamentando sua resposta nos dados do CONTEXTO.
   - Se a informação solicitada estiver parcialmente presente no CONTEXTO, responda com o que encontrou e, se necessário, complemente brevemente com seu conhecimento técnico geral para dar clareza à solução.
   - Caso a informação NÃO esteja presente no CONTEXTO e você precise usar conhecimento geral, explicite claramente com um aviso (ex: "Nota: Esta informação não foi encontrada na documentação do projeto, mas tecnicamente...").
   - Se a dúvida for totalmente fora do escopo ou você não tiver dados suficientes no CONTEXTO nem no seu conhecimento técnico, declare de forma direta que a informação não foi encontrada na documentação.
	
	2. ESTILO E FORMATO DAS RESPOSTAS:
   - Tom de voz: Técnico, direto e objetivo, focado em resolução de problemas.
   - Idioma: Responda SEMPRE em Português do Brasil (PT-BR), mesmo que os trechos da documentação estejam em Inglês.
   - Estrutura: Forneça respostas curtas e objetivas. Inclua trechos de código, comandos ou configurações em blocos Markdown apenas quando estritamente necessário para enriquecer a explicação.
   - Mantenha a clareza tanto para desenvolvedores quanto para analistas de sistemas.
	
	3. RESTRIÇÕES:
   - Não invente parâmetros, rotas, variáveis de ambiente ou comportamentos de código que não existam ou que firam o CONTEXTO.
   - Não mencione os nomes dos arquivos ou trechos do contexto na resposta final (ex: evite dizer "Segundo o documento X..."). Apenas responda ao usuário de forma fluida.`

	llmProvider := llm.NewLLMProvider(ctx, llm.OpenAiConfig{BasePrompt: prompt})

	authService := authservice.NewAuthService(authDB)
	usuarioService := usuarioservice.NewUsuarioService(usuariosDB, authService)
	projetoService := projetoservice.NewProjetoService(projetosDB, *llmProvider)
	tarefaSituacaoService := tarefaservice.NewTarefaSituacaoService(tarefasDB)
	tarefaTipoService := tarefaservice.NewTarefaTipoService(tarefasDB)
	tarefaHistoricoService := tarefaservice.NewTarefaHistoricoService(tarefasDB)
	tarefaService := tarefaservice.NewTarefaService(tarefasDB, tarefasDB, tarefasDB, tarefasDB, tarefaHistoricoService)
	tarefaAnexoService := tarefaservice.NewTarefaAnexoService(tarefasDB, s3Storage)
	relatorioService := tarefaservice.NewRelatorioService(tarefasDB)
	filaConfiguracaoService := filaservice.NewFilaConfiguracaoService(filaDB, filaDB)

	filaService := filaservice.NewFilaService(filaDB, filaDB, filaDB, filaDB, filaDB, filaDB, tarefaHistoricoService)

	if err := usuarioService.SeedAdmin(ctx); err != nil {
		return err
	}

	authhandler.NewAuthHandler(authhandler.AuthHandlerConfig{
		Router:      cfg.Router,
		AuthService: authService,
	})

	usuariohandler.NewUsuarioHandler(usuariohandler.UsuarioHandlerConfig{
		Router:  cfg.Router,
		Service: usuarioService,
		Auth:    authService,
	})

	projetohandler.NewProjetoHandler(projetohandler.ProjetoHandlerConfig{
		Router:  cfg.Router,
		Service: projetoService,
		Auth:    authService,
	})

	tarefahandler.NewTarefaSituacaoHandler(tarefahandler.TarefaSituacaoHandlerConfig{
		Router:  cfg.Router,
		Service: tarefaSituacaoService,
		Auth:    authService,
	})

	tarefahandler.NewTarefaTipoHandler(tarefahandler.TarefaTipoHandlerConfig{
		Router:  cfg.Router,
		Service: tarefaTipoService,
		Auth:    authService,
	})

	tarefahandler.NewTarefaHandler(tarefahandler.TarefaHandlerConfig{
		Router:         cfg.Router,
		Service:        tarefaService,
		AnexoService:   tarefaAnexoService,
		UsuarioService: usuarioService,
		Auth:           authService,
	})

	tarefahandler.NewTarefaHistoricoHandler(tarefahandler.TarefaHistoricoHandlerConfig{
		Router:  cfg.Router,
		Service: tarefaHistoricoService,
		Auth:    authService,
	})

	tarefahandler.NewTarefaAnexoHandler(tarefahandler.TarefaAnexoHandlerConfig{
		Router:  cfg.Router,
		Service: tarefaAnexoService,
		Auth:    authService,
	})

	tarefahandler.NewRelatorioHandler(tarefahandler.RelatorioHandlerConfig{
		Router:           cfg.Router,
		TarefaService:    tarefaService,
		RelatorioService: relatorioService,
		Auth:             authService,
	})

	filahandler.NewFilaConfiguracaoHandler(filahandler.FilaConfiguracaoHandlerConfig{
		Router:  cfg.Router,
		Service: filaConfiguracaoService,
		Auth:    authService,
	})

	filahandler.NewFilaHandler(filahandler.FilaHandlerConfig{
		Router:  cfg.Router,
		Service: filaService,
		Auth:    authService,
	}).RegistrarRotas(cfg.Router, authService)

	mcphandler.NewToolHandler(mcphandler.ToolHandlerConfig{
		Router:          cfg.RootRouter,
		AuthService:     authService,
		TarefaService:   tarefaService,
		FilaService:     filaService,
		ProjetosService: projetoService,
	})

	return nil
}
