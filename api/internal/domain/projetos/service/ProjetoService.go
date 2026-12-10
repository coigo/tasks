package service

import (
	"context"
	"fmt"

	"tasks/internal/domain/projetos/contratos"
	"tasks/internal/llm"
	"tasks/internal/utils"

)

type ProjetoService struct {
	projetoRepository contratos.ProjetoRepositorio
	llmProvider llm.OpenAiProvider
}

func NewProjetoService(repo contratos.ProjetoRepositorio, llm llm.OpenAiProvider) *ProjetoService {
	return &ProjetoService{
		projetoRepository: repo,
		llmProvider: llm,
		
	}
}

func (s *ProjetoService) Criar(ctx context.Context, nome string) (*contratos.ProjetoCriado, error) {
	if nome == "" {
		return nil, fmt.Errorf("nome do projeto e obrigatorio")
	}
	projeto, err := s.projetoRepository.CreateProjeto(ctx, nome)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar projeto: %w", err)
	}
	return &projeto, nil
}

func (s *ProjetoService) BuscarPorId(ctx context.Context, id int32) (*contratos.ProjetoDetalhado, error) {
	projeto, err := s.projetoRepository.GetProjetoById(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("projeto nao encontrado: %w", err)
	}
	return &projeto, nil
}

func (s *ProjetoService) Listar(ctx context.Context) ([]contratos.ProjetoListado, error) {
	return s.projetoRepository.ListProjetos(ctx)
}

func (s *ProjetoService) Atualizar(ctx context.Context, id int32, nome string) (*contratos.ProjetoAtualizado, error) {
	if nome == "" {
		return nil, fmt.Errorf("nome do projeto e obrigatorio")
	}
	projeto, err := s.projetoRepository.UpdateProjeto(ctx, contratos.DadosAtualizarProjeto{
		ID:   id,
		Nome: nome,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao atualizar projeto: %w", err)
	}
	return &projeto, nil
}

func (s *ProjetoService) Remover(ctx context.Context, id int32) error {
	return s.projetoRepository.DeleteProjeto(ctx, id)
}

func (s *ProjetoService) AtualizarDetalhes(ctx context.Context, id int32, detalhes string) error {
	var detalhesPtr *string
	if detalhes != "" {
		detalhesPtr = &detalhes
	}
	err := s.projetoRepository.UpdateProjetoDetalhes(ctx, contratos.DadosAtualizarProjetoDetalhes{
		ID:       id,
		Detalhes: detalhesPtr,
	})
	if err != nil {
		return fmt.Errorf("erro ao atualizar os detalhes: %w", err)
	}

	chunks, err := utils.GenerateTextChunks(detalhes)
	if err != nil {
		return fmt.Errorf("erro ao gerar novos chunks: %w", err)
	}
	
	err = s.projetoRepository.DeleteProjetoDetalhesChunksByProjeto(ctx, int(id))
	if err != nil {
		return fmt.Errorf("erro ao apagar chunks antigos: %w", err)
	}
	
	for i, chunk := range chunks {
		_, err := s.projetoRepository.CreateProjetoDetalhesChunk(ctx, contratos.DadosCriarProjetoDetalhesChunk{
			ProjetoID: int(id),
			Content:   chunk,
			Ordem:     i,
		})
		if err != nil {
			return fmt.Errorf("erro ao criar chunk: %w", err)
		}
	}

	err = s.projetoRepository.UpdateProjetoDetalhesChunksPesquisa(ctx, int(id))
	if err != nil {
		return fmt.Errorf("erro ao atualizar pesquisa dos chunks: %w", err)
	}

	return nil
}

func (s *ProjetoService) ProjetoDetalheRAG(ctx context.Context, id int32, prompt string) (chan llm.ResponseChunk, error) {
	// TODO: medida provisoria - o prompt e enviado diretamente para a query,
	// que converte espacos em OR. Reavaliar quando houver parser de prompt.
	fmt.Printf("prompt projeto %v -> %v\n", id, prompt)
	result, err := s.projetoRepository.SearchProjetoDetalhesChunks(ctx, contratos.DadosBuscarProjetoDetalhesChunks{
		Prompt:    prompt,
		ProjetoID: int(id),
		Limite:    3,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar chunks relevantes: %w", err)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("nenhum conteudo relevante encontrado")
	}

	chunkTotal := min(3, len(result))
	respostas := []string{}
	for i := range chunkTotal {
		respostas = append(respostas, result[i].Content)
	}

	ch, err := s.llmProvider.Generate(ctx, llm.GenerateInput{
		DocChunk: respostas,
		Prompt:   prompt,
	})

	if err != nil {
		return nil, fmt.Errorf("nenhum conteudo relevante encontrado")
	}
	return ch, nil
	
}
