package database

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Banco interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

type BancoComCopia interface {
	Banco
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

func (c Consultas) consultar(ctx context.Context, nome string, args ...any) (pgx.Rows, error) {
	sql, err := c.SQL(nome)
	if err != nil {
		return nil, err
	}
	return c.banco.Query(ctx, sql, args...)
}

func (c Consultas) Executar(ctx context.Context, nome string, args ...any) error {
	sql, err := c.SQL(nome)
	if err != nil {
		return err
	}
	_, err = c.banco.Exec(ctx, sql, args...)
	return err
}

func Buscar[T any](c Consultas, ctx context.Context, nome string, ler pgx.RowToFunc[T], args ...any) (T, error) {
	var zero T
	linhas, err := c.consultar(ctx, nome, args...)
	if err != nil {
		return zero, err
	}
	valor, err := pgx.CollectOneRow(linhas, ler)
	if errors.Is(err, pgx.ErrNoRows) {
		return zero, c.erroAusencia
	}
	return valor, err
}

func Listar[T any](c Consultas, ctx context.Context, nome string, ler pgx.RowToFunc[T], args ...any) ([]T, error) {
	linhas, err := c.consultar(ctx, nome, args...)
	if err != nil {
		return nil, err
	}
	return pgx.AppendRows([]T(nil), linhas, ler)
}

var comandoCopia = regexp.MustCompile(`(?i)^COPY ([a-z_][a-z0-9_]*)\s*\(([a-z0-9_,\s]+)\)\s+FROM STDIN;?$`)

func Copiar(ctx context.Context, banco BancoComCopia, c Consultas, nome string, origem pgx.CopyFromSource) (int64, error) {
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
	return banco.CopyFrom(ctx, pgx.Identifier{partes[1]}, colunas, origem)
}
