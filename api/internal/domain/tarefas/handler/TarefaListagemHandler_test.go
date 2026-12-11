package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"tasks/internal/database"
	"tasks/internal/domain/tarefas/model"
	"tasks/internal/domain/tarefas/repository"
	"tasks/internal/domain/tarefas/service"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func TestListagemMantemFiltrosEJSON(t *testing.T) {
	nome := "Ana"
	const jsonAnterior = `[{"id":42,"numero":0,"ano":0,"titulo":"Revisar relatório","descricao":null,` +
		`"projetoId":0,"criadoPorId":0,"responsavelId":null,"situacaoId":0,"tipoId":0,"inicioPrevisto":null,` +
		`"prazo":null,"tarefaPaiId":null,"prioridade":"","complexidade":null,"assumidaEm":null,"criadoEm":null,` +
		`"atualizadoEm":null,"projetoNome":"","criadoPorNome":"","responsavelNome":"Ana","situacaoDescricao":"",` +
		`"situacaoEncerraTarefa":null,"situacaoCor":null,"tipoDescricao":""}]`

	for _, caso := range []struct {
		nome            string
		url             string
		argumentos      []any
		responsavelNome *string
		json            string
	}{
		{
			nome:            "filtros e resultado com nulos",
			url:             "/tarefas?responsavel_id=-1&projeto_id=7&busca=relat%C3%B3rio&incluir_encerradas=true",
			argumentos:      []any{-1, -1, 0, 0, 0, 0, 7, 7, "relatório", "relatório", true},
			responsavelNome: &nome,
			json:            jsonAnterior,
		},
		{
			nome:       "filtros ausentes ou inválidos e lista vazia",
			url:        "/tarefas?situacao_id=invalido&tipo_id=0",
			argumentos: []any{0, 0, 0, 0, 0, 0, 0, 0, "", "", false},
			json:       "[]",
		},
	} {
		t.Run(caso.nome, func(t *testing.T) {
			db := bancoListagemTeste{selecionar: func(destino any, sql string, argumentos []any) {
				if !strings.HasPrefix(sql, "SELECT t.id,") || !strings.HasSuffix(sql, "ORDER BY t.atualizado_em DESC, t.id DESC;") {
					t.Fatalf("consulta carregada incorretamente: %s", sql)
				}
				if !reflect.DeepEqual(argumentos, caso.argumentos) {
					t.Fatalf("argumentos da query = %v, esperados %v", argumentos, caso.argumentos)
				}
				if caso.responsavelNome != nil {
					*destino.(*[]model.TarefaDetalhada) = []model.TarefaDetalhada{{
						Tarefa:          model.Tarefa{ID: 42, Titulo: "Revisar relatório"},
						ResponsavelNome: caso.responsavelNome,
					}}
				}
			}}
			listagem, err := repository.New(db)
			if err != nil {
				t.Fatal(err)
			}
			handler := TarefaHandler{service: service.NewTarefaService(listagem, nil, nil, nil, nil)}
			resposta := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(resposta)
			ctx.Request = httptest.NewRequest(http.MethodGet, caso.url, nil)

			handler.Listar(ctx)

			if resposta.Code != http.StatusOK || strings.TrimSpace(resposta.Body.String()) != caso.json {
				t.Fatalf("resposta = %d %s, esperada %d %s", resposta.Code, resposta.Body, http.StatusOK, caso.json)
			}
		})
	}
}

type bancoListagemTeste struct {
	database.Banco
	selecionar func(destino any, sql string, argumentos []any)
}

func (b bancoListagemTeste) BindNamed(consulta string, arg any) (string, []any, error) {
	sql, argumentos, err := sqlx.Named(consulta, arg)
	if err != nil {
		return "", nil, err
	}
	return sqlx.Rebind(sqlx.DOLLAR, sql), argumentos, nil
}

func (b bancoListagemTeste) SelectContext(_ context.Context, destino any, sql string, argumentos ...any) error {
	b.selecionar(destino, sql, argumentos)
	return nil
}
