package service

import (
	"context"
	"fmt"
	"tasks/internal/domain/tarefas/repository"
	"tasks/internal/utils"
	"time"
)

type TarefaService struct {
	tarefaRepository   repository.ITarefaRepository
	projetoRepository repository.IProjetoRepository
	situacaoRepository repository.ITarefaSituacaoRepository
	usuarioRepository repository.IUsuarioRepository
	historicoService  *TarefaHistoricoService
}

type AtributosFila struct {
	Prioridade     *string
	Complexidade   *string	
}

type CriarTarefaInput struct {
	Titulo 			string
	Descricao 		*string  
	ProjetoID 		int 
	CriadoPorID 	int 
	ResponsavelID 	int 
	SituacaoID 		*int 
	TipoID 			*int
	InicioPrevisto *string
	Prazo 			*string
	TarefaPaiID 	*int
	AtributosFila
}

type AtualizarTarefaInput struct {
	Id 				int
	Titulo 			string
	Descricao 		string
	ProjetoID 		int
	ResponsavelID 	int
	SituacaoID 		int
	TipoID 			int
	InicioPrevisto *string
	Prazo 			*string
	TarefaPaiID 	*int
	CriadoPorID 	int
	Atributos 		AtributosFila
}

type ListarFiltroInput struct {
	ResponsavelID 		int
 	SituacaoID			int
 	TipoID				int
 	ProjetoID 			int
 	Busca 				string
 	IncluirEncerradas bool
}

const prioridadePadrao = "baixa"

func nivelValido(v string) bool {
	return v == "baixa" || v == "media" || v == "alta"
}

// parseData converte "AAAA-MM-DD" em *time.Time. Retorna nil se vazio ou invalido.
func parseData(valor *string) *time.Time {
	if valor == nil {
		return nil
	}
	t, err := time.Parse("2006-01-02", *valor)
	if err != nil {
		return nil
	}
	return &t
}

// ptrPositivo retorna nil para valores <= 0 (equivale a NULL no banco).
func ptrPositivo(v int) *int {
	if v <= 0 {
		return nil
	}
	return &v
}

// ptrNaoZero retorna nil para zero (filtro nao informado).
func ptrNaoZero(v int) *int {
	if v == 0 {
		return nil
	}
	return &v
}

// ptrNaoVazio retorna nil para strings vazias (equivale a NULL no banco).
func ptrNaoVazio(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func valorOuVazio(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func ValidarAtributosFila(a AtributosFila, aplicarPadrao bool) (string, string, error) {
	var prioridade, complexidade string
	prioridade = prioridadePadrao

	if a.Prioridade != nil && *a.Prioridade != "" {
		if !nivelValido(*a.Prioridade) {
			return prioridade, complexidade, fmt.Errorf("prioridade invalida: use baixa, media ou alta")
		}
		prioridade = *a.Prioridade
	}

	if a.Complexidade != nil && *a.Complexidade != "" {
		if !nivelValido(*a.Complexidade) {
			return prioridade, complexidade, fmt.Errorf("complexidade invalida: use baixa, media ou alta")
		}
		complexidade = *a.Complexidade
	}

	return prioridade, complexidade, nil
}

func NewTarefaService(
	repo repository.ITarefaRepository, 
	projeto repository.IProjetoRepository,
	situacao repository.ITarefaSituacaoRepository,
	usuario repository.IUsuarioRepository,
	historico *TarefaHistoricoService,
	) *TarefaService {
	return &TarefaService{
		tarefaRepository:   repo,
		projetoRepository:  projeto,
		situacaoRepository: situacao,
		usuarioRepository:  usuario,
		historicoService:   historico,
	}
}

func (s *TarefaService) Criar(ctx context.Context, in CriarTarefaInput) (*repository.CreateTarefaRow, error) {

	prioridadeParam, complexidadeParam, err := ValidarAtributosFila(AtributosFila{
		Prioridade: in.Prioridade,
		Complexidade: in.Complexidade,
	}, true)
	if err != nil {
		return nil, err
	}

	if in.SituacaoID == nil {
		return nil, fmt.Errorf("situacao e obrigatoria")
	}
	if in.TipoID == nil {
		return nil, fmt.Errorf("tipo e obrigatorio")
	}

	projeto, err := s.projetoRepository.GetProjetoById(ctx, int32(in.ProjetoID))
	if (err != nil) {
		return nil, fmt.Errorf("projeto nao encontrado")
	}

	situacao, err := s.situacaoRepository.GetTarefaSituacaoById(ctx, int32(*in.SituacaoID))
	if (err != nil) {
		return nil, fmt.Errorf("situacao nao encontrada")
	}
	
	if in.Titulo == "" {
		return nil, fmt.Errorf("titulo e obrigatorio")
	}

	if in.Prazo != nil && in.InicioPrevisto != nil {
		prazoDate, _ := time.Parse("2006-01-02", *in.Prazo)
		inicioDate, _ := time.Parse("2006-01-02", *in.InicioPrevisto)
		if prazoDate.Before(inicioDate) {
			return nil, fmt.Errorf("prazo deve ser maior ou igual ao inicio previsto")
		}
	}

	if in.TarefaPaiID != nil && *in.TarefaPaiID <= 0 {
		in.TarefaPaiID = nil
	}

	if in.TarefaPaiID != nil {
		if _, err := s.tarefaRepository.GetTarefaById(ctx, int32(*in.TarefaPaiID)); err != nil {
			return nil, fmt.Errorf("tarefa pai nao encontrada")
		}
	}

	ano := time.Now().Year()
	maxNumeroRaw, err := s.tarefaRepository.GetMaxNumeroTarefaByAno(ctx, ano)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar proximo numero: %w", err)
	}

	var maxNumero int
	switch v := maxNumeroRaw.(type) {
	case int32:
		maxNumero = int(v)
	case int64:
		maxNumero = int(v)
	case int:
		maxNumero = v
	}
	numero := maxNumero + 1

	descricaoText := in.Descricao
	if descricaoText != nil && *descricaoText == "" {
		descricaoText = nil
	}

	textoPesquisa := fmt.Sprintf("%v %v %v %v",
		projeto.Nome,
		situacao.Descricao,
		in.Titulo,
		utils.ClearHtml(valorOuVazio(in.Descricao)),
	)

	tarefa, err := s.tarefaRepository.CreateTarefa(ctx, repository.CreateTarefaParams{
		Numero:         numero,
		Ano:            ano,
		Titulo:         in.Titulo,
		Descricao:      descricaoText,
		ProjetoID:      in.ProjetoID,
		CriadoPorID:    in.CriadoPorID,
		ResponsavelID:  ptrPositivo(in.ResponsavelID),
		SituacaoID:     *in.SituacaoID,
		TipoID:         *in.TipoID,
		InicioPrevisto: parseData(in.InicioPrevisto),
		Prazo:          parseData(in.Prazo),
		TarefaPaiID:    in.TarefaPaiID,
		Pesquisa:       textoPesquisa,
		Prioridade:     &prioridadeParam,
		Complexidade:   &complexidadeParam,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao criar tarefa: %w", err)
	}
	return &tarefa, nil
}

func (s *TarefaService) BuscarPorId(ctx context.Context, id int32) (*repository.GetTarefaByIdRow, error) {
	tarefa, err := s.tarefaRepository.GetTarefaById(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("tarefa nao encontrada: %w", err)
	}
	return &tarefa, nil
}

func (s *TarefaService) Listar(ctx context.Context, in ListarFiltroInput) ([]repository.ListTarefasRow, error) {
	params := repository.ListTarefasParams{
		ResponsavelID:     ptrNaoZero(in.ResponsavelID),
		SituacaoID:        ptrNaoZero(in.SituacaoID),
		TipoID:            ptrNaoZero(in.TipoID),
		ProjetoID:         ptrNaoZero(in.ProjetoID),
		Busca:             ptrNaoVazio(in.Busca),
		IncluirEncerradas: in.IncluirEncerradas,
	}
	return s.tarefaRepository.ListTarefas(ctx, params)
}

func (s *TarefaService) ListarSubtarefas(ctx context.Context, tarefaPaiID int32) ([]repository.ListSubtarefasByTarefaPaiRow, error) {
	pai := int(tarefaPaiID)
	return s.tarefaRepository.ListSubtarefasByTarefaPai(ctx, &pai)
}

func (s *TarefaService) Atualizar(ctx context.Context, in AtualizarTarefaInput) (*repository.UpdateTarefaRow, error) {
	if in.Titulo == "" {
		return nil, fmt.Errorf("titulo e obrigatorio")
	}

	prioridadeParam, complexidadeParam, err := ValidarAtributosFila(in.Atributos, false)
	if err != nil {
		return nil, err
	}

	if in.Prazo != nil && in.InicioPrevisto != nil {
		prazoDate, _ := time.Parse("2006-01-02", *in.Prazo)
		inicioDate, _ := time.Parse("2006-01-02", *in.InicioPrevisto)
		if prazoDate.Before(inicioDate) {
			return nil, fmt.Errorf("prazo deve ser maior ou igual ao inicio previsto")
		}
	}

	if in.TarefaPaiID != nil && *in.TarefaPaiID <= 0 {
		in.TarefaPaiID = nil
	}

	if in.TarefaPaiID != nil {
		if *in.TarefaPaiID == in.Id {
			return nil, fmt.Errorf("tarefa nao pode ser pai dela mesma")
		}
		if err := s.validarCiclo(ctx, int32(in.Id), int32(*in.TarefaPaiID)); err != nil {
			return nil, err
		}
	}

	tarefaAtual, err := s.tarefaRepository.GetTarefaById(ctx, int32(in.Id))
	if err != nil {
		return nil, fmt.Errorf("tarefa nao encontrada: %w", err)
	}

	descricaoAnterior := valorOuVazio(tarefaAtual.Descricao)
	descricaoChanged := descricaoAnterior != in.Descricao
	situacaoChanged := tarefaAtual.SituacaoID != in.SituacaoID
	var responsavelAtualID int
	if tarefaAtual.ResponsavelID != nil {
		responsavelAtualID = *tarefaAtual.ResponsavelID
	}
	responsavelChanged := responsavelAtualID != in.ResponsavelID

	tarefa, err := s.tarefaRepository.UpdateTarefa(ctx, repository.UpdateTarefaParams{
		ID:             int32(in.Id),
		Titulo:         in.Titulo,
		Descricao:      ptrNaoVazio(in.Descricao),
		ProjetoID:      in.ProjetoID,
		ResponsavelID:  ptrPositivo(in.ResponsavelID),
		SituacaoID:     in.SituacaoID,
		TipoID:         in.TipoID,
		InicioPrevisto: parseData(in.InicioPrevisto),
		Prazo:          parseData(in.Prazo),
		TarefaPaiID:    in.TarefaPaiID,
		Prioridade:     &prioridadeParam,
		Complexidade:   &complexidadeParam,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao atualizar tarefa: %w", err)
	}

	registrar := func(campo string, anterior, novo *string) {
		s.historicoService.Registrar(ctx, HistoricoTarefa{
			TarefaID:      int32(in.Id),
			CriadoPorID:   int32(in.CriadoPorID),
			Campo:         campo,
			ValorAnterior: anterior,
			ValorNovo:     novo,
		})
	}

	if descricaoChanged {
		registrar("descricao", &descricaoAnterior, &in.Descricao)
	}
	if situacaoChanged {
		situacaoAnterior, _ := s.situacaoRepository.GetTarefaSituacaoById(ctx, int32(tarefaAtual.SituacaoID))
		situacaoNova, _ := s.situacaoRepository.GetTarefaSituacaoById(ctx, int32(in.SituacaoID))
		registrar("situacao", &situacaoAnterior.Descricao, &situacaoNova.Descricao)
	}
	if responsavelChanged {
		var nomeAnterior *string
		if tarefaAtual.ResponsavelID != nil {
			responsavelAnterior, _ := s.usuarioRepository.GetUsuarioById(ctx, int32(*tarefaAtual.ResponsavelID))
			nomeAnterior = &responsavelAnterior.Nome
		}
		var nomeNovo *string
		if in.ResponsavelID > 0 {
			responsavelNovo, _ := s.usuarioRepository.GetUsuarioById(ctx, int32(in.ResponsavelID))
			nomeNovo = &responsavelNovo.Nome
		}
		registrar("responsavel", nomeAnterior, nomeNovo)
	}

	return &tarefa, nil
}

func (s *TarefaService) Remover(ctx context.Context, id int32) error {
	return s.tarefaRepository.DeleteTarefa(ctx, id)
}

func (s *TarefaService) Mover(ctx context.Context, tarefaID, novaSituacaoID, criadoPorID int32) error {
	tarefaAtual, err := s.tarefaRepository.GetTarefaById(ctx, tarefaID)
	if err != nil {
		return fmt.Errorf("tarefa nao encontrada: %w", err)
	}

	if tarefaAtual.SituacaoID == int(novaSituacaoID) {
		return nil
	}

	if err := s.tarefaRepository.UpdateSituacaoTarefa(ctx, repository.UpdateSituacaoTarefaParams{
		ID:         tarefaID,
		SituacaoID: int(novaSituacaoID),
	}); err != nil {
		return fmt.Errorf("erro ao mover tarefa: %w", err)
	}

	situacaoAnterior, _ := s.situacaoRepository.GetTarefaSituacaoById(ctx, int32(tarefaAtual.SituacaoID))
	situacaoNova, _ := s.situacaoRepository.GetTarefaSituacaoById(ctx, novaSituacaoID)
	s.historicoService.Registrar(ctx, HistoricoTarefa{
		TarefaID:      tarefaID,
		CriadoPorID:   criadoPorID,
		Campo:         "situacao",
		ValorAnterior: &situacaoAnterior.Descricao,
		ValorNovo:     &situacaoNova.Descricao,
	})

	return nil
}

func (s *TarefaService) validarCiclo(ctx context.Context, tarefaID, novoPaiID int32) error {
	atual := novoPaiID
	visitados := map[int32]bool{}
	for atual > 0 {
		if visitados[atual] {
			return fmt.Errorf("ciclo detectado na hierarquia de tarefas")
		}
		visitados[atual] = true
		if atual == tarefaID {
			return fmt.Errorf("tarefa nao pode ser filha de sua propria descendencia")
		}
		pai, err := s.tarefaRepository.GetTarefaById(ctx, atual)
		if err != nil {
			return fmt.Errorf("erro ao validar hierarquia: %w", err)
		}
		if pai.TarefaPaiID == nil {
			return nil
		}
		atual = int32(*pai.TarefaPaiID)
	}
	return nil
}

func (s *TarefaService) Metricas(ctx context.Context, dataInicio, dataFim time.Time) (map[string]interface{}, error) {
	totalProjetos, err := s.tarefaRepository.CountProjetosCriadosNoPeriodo(ctx, repository.CountProjetosCriadosNoPeriodoParams{
		DataInicio: &dataInicio,
		DataFim:    &dataFim,
	})
	if err != nil {
		return nil, err
	}

	tarefasAbertas, err := s.tarefaRepository.CountTarefasAbertasNoPeriodo(ctx, repository.CountTarefasAbertasNoPeriodoParams{
		DataInicio: &dataInicio,
		DataFim:    &dataFim,
	})
	if err != nil {
		return nil, err
	}

	tarefasEncerradas, err := s.tarefaRepository.CountTarefasEncerradasNoPeriodo(ctx, repository.CountTarefasEncerradasNoPeriodoParams{
		DataInicio: &dataInicio,
		DataFim:    &dataFim,
	})
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_projetos":     totalProjetos,
		"tarefas_abertas":    tarefasAbertas,
		"tarefas_encerradas": tarefasEncerradas,
	}, nil
}
