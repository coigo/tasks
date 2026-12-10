package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"tasks/internal/database"
	"tasks/internal/domain/tarefas/repository"
	"tasks/internal/domain/tarefas/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestListagemMantemFiltrosEJSON(t *testing.T) {
	nome := "Ana"
	const jsonAnterior = `[{"id":42,"numero":0,"ano":0,"titulo":"Revisar relatório","descricao":null,` +
		`"projetoId":0,"criadoPorId":0,"responsavelId":null,"situacaoId":0,"tipoId":0,"inicioPrevisto":null,` +
		`"prazo":null,"tarefaPaiId":null,"prioridade":"","complexidade":null,"assumidaEm":null,"criadoEm":null,` +
		`"atualizadoEm":null,"projetoNome":"","criadoPorNome":"","responsavelNome":"Ana","situacaoDescricao":"",` +
		`"situacaoEncerraTarefa":null,"situacaoCor":null,"tipoDescricao":""}]`

	for _, caso := range []struct {
		nome       string
		url        string
		argumentos []any
		linhas     *linhasListagemTeste
		json       string
	}{
		{
			nome:       "filtros e resultado com nulos",
			url:        "/tarefas?responsavel_id=-1&projeto_id=7&busca=relat%C3%B3rio&incluir_encerradas=true",
			argumentos: []any{-1, 0, 0, 7, "relatório", true},
			linhas:     &linhasListagemTeste{responsavelNome: &nome},
			json:       jsonAnterior,
		},
		{
			nome:       "filtros ausentes ou inválidos e lista vazia",
			url:        "/tarefas?situacao_id=invalido&tipo_id=0",
			argumentos: []any{0, 0, 0, 0, "", false},
			linhas:     &linhasListagemTeste{},
			json:       "[]",
		},
	} {
		t.Run(caso.nome, func(t *testing.T) {
			db := bancoListagemTeste{consultar: func(ctx context.Context, sql string, argumentos ...any) (pgx.Rows, error) {
				if len(argumentos) != 1 {
					t.Fatalf("esperado um reescritor pgx, recebidos %v", argumentos)
				}
				reescritor, ok := argumentos[0].(pgx.QueryRewriter)
				if !ok {
					t.Fatalf("argumento %T não reescreve a consulta", argumentos[0])
				}
				sql, argumentos, err := reescritor.RewriteQuery(ctx, nil, sql, nil)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.HasPrefix(sql, "SELECT t.id,") || !strings.HasSuffix(sql, "ORDER BY t.atualizado_em DESC, t.id DESC;") {
					t.Fatalf("consulta carregada incorretamente: %s", sql)
				}
				if !reflect.DeepEqual(argumentos, caso.argumentos) {
					t.Fatalf("argumentos da query = %v, esperados %v", argumentos, caso.argumentos)
				}
				return caso.linhas, nil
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
	consultar func(context.Context, string, ...any) (pgx.Rows, error)
}

func (b bancoListagemTeste) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return b.consultar(ctx, sql, args...)
}

type linhasListagemTeste struct {
	pgx.Rows
	responsavelNome *string
	lida            bool
}

func (l *linhasListagemTeste) Close() {}

func (l *linhasListagemTeste) Err() error { return nil }

func (l *linhasListagemTeste) Next() bool {
	if l.lida || l.responsavelNome == nil {
		return false
	}
	l.lida = true
	return true
}

func (l *linhasListagemTeste) FieldDescriptions() []pgconn.FieldDescription {
	nomes := strings.Fields(`titulo id numero ano descricao projeto_id criado_por_id responsavel_id
situacao_id tipo_id inicio_previsto prazo tarefa_pai_id prioridade complexidade assumida_em
criado_em atualizado_em projeto_nome criado_por_nome responsavel_nome situacao_descricao
situacao_encerra_tarefa situacao_cor tipo_descricao`)
	campos := make([]pgconn.FieldDescription, len(nomes))
	for i, nome := range nomes {
		campos[i].Name = nome
	}
	return campos
}

func (l *linhasListagemTeste) Scan(destinos ...any) error {
	*destinos[0].(*string) = "Revisar relatório"
	*destinos[1].(*int32) = 42
	*destinos[20].(**string) = l.responsavelNome
	return nil
}
