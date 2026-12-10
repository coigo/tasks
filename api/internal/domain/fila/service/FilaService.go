package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"tasks/internal/domain/fila/contratos"
	tarefaservice "tasks/internal/domain/tarefas/service"
	"tasks/internal/utils"
	"time"

)

// Critérios de ordenação aceitos pela fila.
const (
	OrdenacaoPrioridade  = "prioridade"
	OrdenacaoAntiguidade = "antiguidade"
	OrdenacaoProjeto     = "projeto"
)

// FilaService concentra a lógica da fila de tarefas (pull-based).
// As dependências de histórico e usuário já estão presentes para as operações
// Assumir/Devolver/Concluir (tarefa 3.3).
type FilaService struct {
	tarefaRepository   contratos.TarefaRepositorio
	configRepository   contratos.FilaConfiguracaoRepositorio
	situacaoRepository contratos.TarefaSituacaoRepositorio
	tipoRepository     contratos.TarefaTipoRepositorio
	projetoRepository  contratos.ProjetoRepositorio
	usuarioRepository  contratos.UsuarioRepositorio
	historicoService   *tarefaservice.TarefaHistoricoService
}

func NewFilaService(
	tarefaRepo contratos.TarefaRepositorio,
	configRepo contratos.FilaConfiguracaoRepositorio,
	situacaoRepo contratos.TarefaSituacaoRepositorio,
	tipoRepo contratos.TarefaTipoRepositorio,
	projetoRepo contratos.ProjetoRepositorio,
	usuarioRepo contratos.UsuarioRepositorio,
	historico *tarefaservice.TarefaHistoricoService,
) *FilaService {
	return &FilaService{
		tarefaRepository:   tarefaRepo,
		configRepository:   configRepo,
		situacaoRepository: situacaoRepo,
		tipoRepository:     tipoRepo,
		projetoRepository:  projetoRepo,
		usuarioRepository:  usuarioRepo,
		historicoService:   historico,
	}
}

// ConfiguracaoFila contém os três papéis de situação já resolvidos (todos obrigatórios).
type ConfiguracaoFila struct {
	EmAndamentoID int32
	DisponivelID  int32
	ConclusaoID   int32
}

// CriarRapidaOpcionais agrupa os campos opcionais da criação rápida.
type CriarRapidaOpcionais struct {
	Descricao         string
	Prioridade        *string
	Complexidade      *string
}

// carregarConfiguracao lê a configuração a cada chamada (sem cache) e retorna
// utils.ErrConfiguracaoFilaIncompleta se qualquer situação não estiver designada.
func (s *FilaService) carregarConfiguracao(ctx context.Context) (*ConfiguracaoFila, error) {
	cfg, err := s.configRepository.GetFilaConfiguracao(ctx)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar configuracao da fila: %w", err)
	}
	if cfg.SituacaoEmAndamentoID == nil || cfg.SituacaoDisponivelID == nil || cfg.SituacaoConclusaoID == nil {
		return nil, utils.ErrConfiguracaoFilaIncompleta
	}
	return &ConfiguracaoFila{
		EmAndamentoID: int32(*cfg.SituacaoEmAndamentoID),
		DisponivelID:  int32(*cfg.SituacaoDisponivelID),
		ConclusaoID:   int32(*cfg.SituacaoConclusaoID),
	}, nil
}

// ptrProjeto retorna nil quando projetoID <= 0 (sem filtro de projeto).
func ptrProjeto(projetoID int32) *int {
	if projetoID <= 0 {
		return nil
	}
	p := int(projetoID)
	return &p
}

// ptrNaoVazio retorna nil para string vazia (NULL no banco).
func ptrNaoVazio(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

// normalizarOrdenacao aplica o padrão "prioridade" e rejeita critérios desconhecidos.
func normalizarOrdenacao(ordenarPor string) (string, error) {
	if ordenarPor == "" {
		return OrdenacaoPrioridade, nil
	}
	switch ordenarPor {
	case OrdenacaoPrioridade, OrdenacaoAntiguidade, OrdenacaoProjeto:
		return ordenarPor, nil
	}
	return "", fmt.Errorf("%w: criterio de ordenacao %q nao suportado (use prioridade, antiguidade ou projeto)", utils.ErrParametroInvalido, ordenarPor)
}

// Listar retorna as tarefas disponíveis. ordenarPor vazio equivale a "prioridade";
// projetoID <= 0 significa sem filtro de projeto. Inclui também as tarefas já atribuídas a usuarioID.
func (s *FilaService) Listar(ctx context.Context, projetoID int32, ordenarPor string, usuarioID int32) ([]contratos.TarefaDisponivel, error) {
	ordenarPor, err := normalizarOrdenacao(ordenarPor)
	if err != nil {
		return nil, err
	}

	cfg, err := s.carregarConfiguracao(ctx)
	if err != nil {
		return nil, err
	}

	tarefas, err := s.tarefaRepository.ListFilaTarefas(ctx, contratos.DadosListarFilaTarefas{
		SituacaoDisponivelID: int(cfg.DisponivelID),
		ProjetoID:            ptrProjeto(projetoID),
		OrdenarPor:           ordenarPor,
		UsuarioID:            int(usuarioID),
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao listar fila: %w", err)
	}
	return tarefas, nil
}

// ListarDeOutros retorna, somente para consulta, as tarefas em andamento de outros usuários.
// Mesmos parâmetros de Listar.
func (s *FilaService) ListarDeOutros(ctx context.Context, projetoID int32, ordenarPor string, usuarioID int32) ([]contratos.TarefaDeOutroUsuario, error) {
	ordenarPor, err := normalizarOrdenacao(ordenarPor)
	if err != nil {
		return nil, err
	}

	cfg, err := s.carregarConfiguracao(ctx)
	if err != nil {
		return nil, err
	}

	tarefas, err := s.tarefaRepository.ListFilaTarefasDeOutros(ctx, contratos.DadosListarFilaTarefasDeOutros{
		UsuarioID:             int(usuarioID),
		SituacaoEmAndamentoID: int(cfg.EmAndamentoID),
		ProjetoID:             ptrProjeto(projetoID),
		OrdenarPor:            ordenarPor,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao listar tarefas de outros usuarios: %w", err)
	}
	return tarefas, nil
}

// TarefasAtuais retorna as tarefas em andamento do usuário, da mais antiga para a mais recente (nunca nil).
func (s *FilaService) TarefasAtuais(ctx context.Context, usuarioID int32) ([]contratos.TarefaAtual, error) {
	cfg, err := s.carregarConfiguracao(ctx)
	if err != nil {
		return nil, err
	}
	tarefas, err := s.tarefaRepository.ListTarefasAtuaisDoUsuario(ctx, contratos.DadosListarTarefasAtuaisDoUsuario{
		UsuarioID:             int(usuarioID),
		SituacaoEmAndamentoID: int(cfg.EmAndamentoID),
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar tarefas atuais: %w", err)
	}
	if tarefas == nil {
		tarefas = []contratos.TarefaAtual{}
	}
	return tarefas, nil
}

// HistoricoHoje retorna as tarefas concluídas hoje pelo usuário (nunca nil).
func (s *FilaService) HistoricoHoje(ctx context.Context, usuarioID int32) ([]contratos.ConclusaoHoje, error) {
	cfg, err := s.carregarConfiguracao(ctx)
	if err != nil {
		return nil, err
	}
	itens, err := s.tarefaRepository.ListHistoricoConclusoesHoje(ctx, contratos.DadosListarHistoricoConclusoesHoje{
		UsuarioID:           int(usuarioID),
		SituacaoConclusaoID: int(cfg.ConclusaoID),
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao listar historico de conclusoes: %w", err)
	}
	if itens == nil {
		itens = []contratos.ConclusaoHoje{}
	}
	return itens, nil
}

// CriarRapida cria uma tarefa sem responsável na Situacao_Disponivel.
// Exige título não vazio (após trim) e projeto. Como tipo_id é NOT NULL e a
// criação rápida não o solicita, usa-se o primeiro tipo cadastrado (menor id,
// conforme a ordenação de ListTarefaTipos); sem nenhum tipo, retorna erro claro.
func (s *FilaService) CriarRapida(ctx context.Context, titulo string, projetoID int32, opcionais CriarRapidaOpcionais, criadoPorID int32) (*contratos.TarefaRapida, error) {
	titulo = strings.TrimSpace(titulo)
	if titulo == "" {
		return nil, fmt.Errorf("%w: titulo e obrigatorio", utils.ErrParametroInvalido)
	}
	if projetoID <= 0 {
		return nil, fmt.Errorf("%w: projeto e obrigatorio", utils.ErrParametroInvalido)
	}

	prioridade, complexidade, err := tarefaservice.ValidarAtributosFila(tarefaservice.AtributosFila{
		Prioridade:        opcionais.Prioridade,
		Complexidade:      opcionais.Complexidade,
	}, true)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", utils.ErrParametroInvalido, err.Error())
	}

	cfg, err := s.carregarConfiguracao(ctx)
	if err != nil {
		return nil, err
	}

	projeto, err := s.projetoRepository.GetProjetoById(ctx, projetoID)
	if err != nil {
		if errors.Is(err, contratos.ErrNaoEncontrado) {
			return nil, fmt.Errorf("%w: projeto nao encontrado", utils.ErrParametroInvalido)
		}
		return nil, fmt.Errorf("erro ao buscar projeto: %w", err)
	}

	situacao, err := s.situacaoRepository.GetTarefaSituacaoById(ctx, cfg.DisponivelID)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar situacao disponivel: %w", err)
	}

	tipos, err := s.tipoRepository.ListTarefaTipos(ctx)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar tipos de tarefa: %w", err)
	}
	if len(tipos) == 0 {
		return nil, errors.New("nenhum tipo de tarefa cadastrado: cadastre ao menos um tipo antes de criar tarefas")
	}
	tipoID := tipos[0].ID

	ano := time.Now().Year()
	maxNumero, err := s.tarefaRepository.GetMaxNumeroTarefaByAno(ctx, ano)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar proximo numero: %w", err)
	}

	descricao := opcionais.Descricao
	textoPesquisa := fmt.Sprintf("%v %v %v %v",
		projeto.Nome,
		situacao.Descricao,
		titulo,
		utils.ClearHtml(descricao),
	)

	tarefa, err := s.tarefaRepository.CreateTarefaRapida(ctx, contratos.DadosCriarTarefaRapida{
		Numero:               maxNumero + 1,
		Ano:                  ano,
		Titulo:               titulo,
		Descricao:            ptrNaoVazio(descricao),
		ProjetoID:            int(projetoID),
		CriadoPorID:          int(criadoPorID),
		SituacaoDisponivelID: int(cfg.DisponivelID),
		TipoID:               int(tipoID),
		Prioridade:           &prioridade,
		Complexidade:         &complexidade,
		Pesquisa:             textoPesquisa,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao criar tarefa rapida: %w", err)
	}
	return &tarefa, nil
}

// registrarMudancaSituacao grava no histórico a mudança de situação no mesmo
// formato de TarefaService.Mover (campo "situacao", descrições anterior/nova).
// Como em Mover, falhas de histórico não desfazem a operação. Mover não dispara
// notificações, portanto as operações da fila também não disparam (Req. 13.3).
func (s *FilaService) registrarMudancaSituacao(ctx context.Context, tarefaID, usuarioID, anteriorID, novaID int32, motivo *string) {
	anterior, _ := s.situacaoRepository.GetTarefaSituacaoById(ctx, anteriorID)
	nova, _ := s.situacaoRepository.GetTarefaSituacaoById(ctx, novaID)
	_ = s.historicoService.RegistrarComMotivo(ctx, tarefaservice.HistoricoTarefa{
		TarefaID:      tarefaID,
		CriadoPorID:   usuarioID,
		Campo:         "situacao",
		ValorAnterior: &anterior.Descricao,
		ValorNovo:     &nova.Descricao,
		Motivo:        motivo,
	})
}

// Assumir atribui atomicamente uma tarefa disponível ao usuário. O usuário pode ter várias tarefas em andamento.
func (s *FilaService) Assumir(ctx context.Context, tarefaID, usuarioID int32) (*contratos.ResultadoAssumirTarefa, error) {
	cfg, err := s.carregarConfiguracao(ctx)
	if err != nil {
		return nil, err
	}

	tarefa, err := s.tarefaRepository.AssumirTarefa(ctx, contratos.DadosAssumirTarefa{
		UsuarioID:             int(usuarioID),
		SituacaoEmAndamentoID: int(cfg.EmAndamentoID),
		ID:                    tarefaID,
		SituacaoDisponivelID:  int(cfg.DisponivelID),
	})
	if err != nil {
		if !errors.Is(err, contratos.ErrNaoEncontrado) {
			return nil, fmt.Errorf("erro ao assumir tarefa: %w", err)
		}
		// Diagnóstico apenas para compor o erro; a decisão já foi tomada no UPDATE.
		existente, errLeitura := s.tarefaRepository.GetTarefaById(ctx, tarefaID)
		if errLeitura != nil {
			if errors.Is(errLeitura, contratos.ErrNaoEncontrado) {
				return nil, utils.ErrTarefaNaoEncontrada
			}
			return nil, fmt.Errorf("erro ao diagnosticar tarefa: %w", errLeitura)
		}
		if existente.ResponsavelID != nil {
			return nil, utils.ErrTarefaJaAssumida
		}
		return nil, utils.ErrSituacaoInesperada
	}

	s.registrarMudancaSituacao(ctx, tarefa.ID, usuarioID, cfg.DisponivelID, cfg.EmAndamentoID, nil)
	return &tarefa, nil
}

// diagnosticarPosse traduz um UPDATE sem linhas afetadas de Devolver/Concluir em 404, 403 ou 409.
func (s *FilaService) diagnosticarPosse(ctx context.Context, tarefaID, usuarioID int32) error {
	existente, err := s.tarefaRepository.GetTarefaById(ctx, tarefaID)
	if err != nil {
		if errors.Is(err, contratos.ErrNaoEncontrado) {
			return utils.ErrTarefaNaoEncontrada
		}
		return fmt.Errorf("erro ao diagnosticar tarefa: %w", err)
	}
	if existente.ResponsavelID == nil {
		return utils.ErrSituacaoInesperada
	}
	if *existente.ResponsavelID != int(usuarioID) {
		return utils.ErrTarefaNaoPertenceAoUsuario
	}
	situacao, err := s.situacaoRepository.GetTarefaSituacaoById(ctx, int32(existente.SituacaoID))
	if err == nil && situacao.EncerraTarefa != nil && *situacao.EncerraTarefa {
		return utils.ErrTarefaJaEncerrada
	}
	return utils.ErrSituacaoInesperada
}

// Devolver remove o responsável e devolve a tarefa à fila. motivo é opcional.
func (s *FilaService) Devolver(ctx context.Context, tarefaID, usuarioID int32, motivo *string) (*contratos.ResultadoDevolverTarefa, error) {
	cfg, err := s.carregarConfiguracao(ctx)
	if err != nil {
		return nil, err
	}

	tarefa, err := s.tarefaRepository.DevolverTarefa(ctx, contratos.DadosDevolverTarefa{
		SituacaoDisponivelID:  int(cfg.DisponivelID),
		ID:                    tarefaID,
		UsuarioID:             int(usuarioID),
		SituacaoEmAndamentoID: int(cfg.EmAndamentoID),
	})
	if err != nil {
		if !errors.Is(err, contratos.ErrNaoEncontrado) {
			return nil, fmt.Errorf("erro ao devolver tarefa: %w", err)
		}
		return nil, s.diagnosticarPosse(ctx, tarefaID, usuarioID)
	}

	var motivoPtr *string
	if motivo != nil {
		if m := strings.TrimSpace(*motivo); m != "" {
			motivoPtr = &m
		}
	}
	s.registrarMudancaSituacao(ctx, tarefa.ID, usuarioID, cfg.EmAndamentoID, cfg.DisponivelID, motivoPtr)
	return &tarefa, nil
}

// Concluir move a tarefa em andamento do usuário para a situação de conclusão.
func (s *FilaService) Concluir(ctx context.Context, tarefaID, usuarioID int32) (*contratos.ResultadoConcluirTarefa, error) {
	return s.ConcluirComResumo(ctx, tarefaID, usuarioID, "")
}

func (s *FilaService) ConcluirComResumo(ctx context.Context, tarefaID, usuarioID int32, resumo string) (*contratos.ResultadoConcluirTarefa, error) {
	cfg, err := s.carregarConfiguracao(ctx)
	if err != nil {
		return nil, err
	}

	tarefa, err := s.tarefaRepository.ConcluirTarefa(ctx, contratos.DadosConcluirTarefa{
		SituacaoConclusaoID:   int(cfg.ConclusaoID),
		ID:                    tarefaID,
		UsuarioID:             int(usuarioID),
		SituacaoEmAndamentoID: int(cfg.EmAndamentoID),
	})
	if err != nil {
		if !errors.Is(err, contratos.ErrNaoEncontrado) {
			return nil, fmt.Errorf("erro ao concluir tarefa: %w", err)
		}
		return nil, s.diagnosticarPosse(ctx, tarefaID, usuarioID)
	}

	s.registrarMudancaSituacao(ctx, tarefa.ID, usuarioID, cfg.EmAndamentoID, cfg.ConclusaoID, ptrNaoVazio(strings.TrimSpace(resumo)))
	return &tarefa, nil
}
