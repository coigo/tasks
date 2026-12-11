package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Banco é o subconjunto de *sqlx.DB (e *sqlx.Tx) usado pelos repositórios.
type Banco interface {
	GetContext(ctx context.Context, destino any, consulta string, args ...any) error
	SelectContext(ctx context.Context, destino any, consulta string, args ...any) error
	ExecContext(ctx context.Context, consulta string, args ...any) (sql.Result, error)
	BindNamed(consulta string, arg any) (string, []any, error)
}

// Copia executa COPY ... FROM STDIN, recurso que o database/sql não oferece.
type Copia interface {
	CopyFrom(context.Context, pgx.Identifier, []string, pgx.CopyFromSource) (int64, error)
}

type Consultas struct {
	banco        Banco
	sql          map[string]string
	erroAusencia error
}

var cabecalhoConsulta = regexp.MustCompile(`(?m)^-- consulta: ([A-Za-z][A-Za-z0-9]*)[ \t]*\r?$`)

func NewConsultas(banco Banco, arquivo string, erroAusencia error) (Consultas, error) {
	marcas := cabecalhoConsulta.FindAllStringSubmatchIndex(arquivo, -1)
	if len(marcas) == 0 {
		return Consultas{}, errors.New("queries.sql sem consultas nomeadas")
	}
	sql := make(map[string]string, len(marcas))
	for i, marca := range marcas {
		nome := arquivo[marca[2]:marca[3]]
		fim := len(arquivo)
		if i+1 < len(marcas) {
			fim = marcas[i+1][0]
		}
		if _, existe := sql[nome]; existe {
			return Consultas{}, fmt.Errorf("consulta duplicada em queries.sql: %s", nome)
		}
		texto := strings.TrimSpace(arquivo[marca[1]:fim])
		if texto == "" {
			return Consultas{}, fmt.Errorf("consulta vazia em queries.sql: %s", nome)
		}
		sql[nome] = texto
	}
	return Consultas{banco: banco, sql: sql, erroAusencia: erroAusencia}, nil
}

func (c Consultas) SQL(nome string) (string, error) {
	sql, existe := c.sql[nome]
	if !existe {
		return "", fmt.Errorf("consulta ausente em queries.sql: %s", nome)
	}
	return sql, nil
}

// preparar resolve a consulta pelo nome. Quando há um único argumento do tipo
// struct (ou map), os parâmetros :nome são ligados pelas tags db; nos demais
// casos os argumentos são posicionais ($1, $2...).
func (c Consultas) preparar(nome string, args []any) (string, []any, error) {
	texto, err := c.SQL(nome)
	if err != nil {
		return "", nil, err
	}
	if len(args) == 1 && usaParametrosNomeados(args[0]) {
		return c.banco.BindNamed(texto, args[0])
	}
	return texto, args, nil
}

func usaParametrosNomeados(arg any) bool {
	if arg == nil {
		return false
	}
	if _, ehValor := arg.(driver.Valuer); ehValor {
		return false
	}
	tipo := reflect.TypeOf(arg)
	for tipo.Kind() == reflect.Pointer {
		tipo = tipo.Elem()
	}
	switch tipo.Kind() {
	case reflect.Map:
		return true
	case reflect.Struct:
		return tipo != reflect.TypeOf(time.Time{})
	}
	return false
}

func (c Consultas) Executar(ctx context.Context, nome string, args ...any) error {
	texto, args, err := c.preparar(nome, args)
	if err != nil {
		return err
	}
	_, err = c.banco.ExecContext(ctx, texto, args...)
	return err
}

func Buscar[T any](c Consultas, ctx context.Context, nome string, args ...any) (T, error) {
	var valor T
	texto, args, err := c.preparar(nome, args)
	if err != nil {
		return valor, err
	}
	err = c.banco.GetContext(ctx, &valor, texto, args...)
	if errors.Is(err, sql.ErrNoRows) {
		var zero T
		return zero, c.erroAusencia
	}
	return valor, err
}

func Listar[T any](c Consultas, ctx context.Context, nome string, args ...any) ([]T, error) {
	texto, args, err := c.preparar(nome, args)
	if err != nil {
		return nil, err
	}
	var valores []T
	if err := c.banco.SelectContext(ctx, &valores, texto, args...); err != nil {
		return nil, err
	}
	return valores, nil
}

var comandoCopia = regexp.MustCompile(`(?i)^COPY ([a-z_][a-z0-9_]*)\s*\(([a-z0-9_,\s]+)\)\s+FROM STDIN;?$`)

func Copiar(ctx context.Context, copia Copia, c Consultas, nome string, origem pgx.CopyFromSource) (int64, error) {
	sql, err := c.SQL(nome)
	if err != nil {
		return 0, err
	}
	partes := comandoCopia.FindStringSubmatch(sql)
	if partes == nil {
		return 0, fmt.Errorf("comando COPY inválido em queries.sql: %s", nome)
	}
	colunas := strings.Split(partes[2], ",")
	for i, coluna := range colunas {
		colunas[i] = strings.TrimSpace(coluna)
	}
	return copia.CopyFrom(ctx, pgx.Identifier{partes[1]}, colunas, origem)
}
