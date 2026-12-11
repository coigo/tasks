package database

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	reCabecalho  = regexp.MustCompile(`(?m)^-- consulta: .*$`)
	reComentario = regexp.MustCompile(`--.*$`)
	reArrobaNome = regexp.MustCompile(`@[A-Za-z]`)
)

// O sqlx liga parâmetros nomeados por :nome. Ele não entende o cast "::" do
// Postgres (transforma em ":") e lê qualquer ":" dentro de comentário como parâmetro.
func TestQueriesSQLCompativelComSqlx(t *testing.T) {
	arquivos, err := filepath.Glob("../domain/*/repository/queries.sql")
	if err != nil || len(arquivos) == 0 {
		t.Fatalf("nenhum queries.sql encontrado: %v", err)
	}
	for _, arquivo := range arquivos {
		conteudo, err := os.ReadFile(arquivo)
		if err != nil {
			t.Fatal(err)
		}
		texto := reCabecalho.ReplaceAllString(string(conteudo), "")
		for i, linha := range strings.Split(texto, "\n") {
			local := fmt.Sprintf("%s:%d", arquivo, i+1)
			if strings.Contains(linha, "::") {
				t.Errorf("%s: use CAST(:parametro AS tipo) em vez de '::'", local)
			}
			if reArrobaNome.MatchString(linha) {
				t.Errorf("%s: parâmetros nomeados usam :nome_em_snake_case, não @Nome", local)
			}
			if strings.Contains(reComentario.FindString(linha), ":") {
				t.Errorf("%s: comentário com ':' é lido pelo sqlx como parâmetro", local)
			}
		}
	}
}
