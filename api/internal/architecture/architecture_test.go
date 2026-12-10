// Package architecture contém as fitness functions do backend.
//
// Estes testes verificam a estrutura descrita no AGENTS.md (seção "Backend Structure"):
//
//	internal/domain/<dominio>/{handler,service,repository,contratos}
//
// Eles só leem a árvore de arquivos e os imports (go/parser). Não compilam o código,
// não precisam de banco e rodam em milissegundos.
//
// IMPORTANTE para agentes: se um teste falhar, corrija o CÓDIGO para respeitar a estrutura.
// Não altere, afrouxe ou apague as regras daqui para fazer o teste passar sem aprovação
// explícita do usuário.
package architecture

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const (
	modulePath   = "tasks"
	internalPath = modulePath + "/internal"
	domainPath   = internalPath + "/domain"

	layerHandler    = "handler"
	layerService    = "service"
	layerRepository = "repository"
	layerContratos  = "contratos"
)

var layers = []string{layerHandler, layerService, layerRepository, layerContratos}

// Pastas permitidas em internal/. Adicionar uma nova exige aprovação do usuário.
var allowedInternalDirs = map[string]bool{
	"architecture": true,
	"config":       true,
	"container":    true,
	"database":     true,
	"domain":       true,
	"llm":          true,
	"middleware":   true,
	"models":       true,
	"static":       true,
	"storage":      true,
	"utils":        true,
}

// Pacotes compartilhados que nunca podem depender de um domínio.
var sharedPackagesWithoutDomain = []string{"config", "database", "llm", "models", "storage", "utils"}

var (
	handlerFileName    = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*Handler\.go$`)
	serviceFileName    = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*Service\.go$`)
	repositoryFileName = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*Repository\.go$`)
	contratoFileName   = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*\.go$`)
)

// ---------------------------------------------------------------------------
// Infra dos testes
// ---------------------------------------------------------------------------

func apiRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod não encontrado: rode os testes dentro de api/")
		}
		dir = parent
	}
}

type sourceFile struct {
	Rel     string // caminho relativo a api/, com "/"
	Pkg     string
	Imports []string
	Domain  string // vazio fora de internal/domain
	Layer   string // handler, service, repository, contratos ou vazio
}

// loadSources lê os .go (sem _test.go) abaixo de api/<dir> usando só os imports.
func loadSources(t *testing.T, root, dir string) []sourceFile {
	t.Helper()
	var out []sourceFile
	base := filepath.Join(root, filepath.FromSlash(dir))
	if _, err := os.Stat(base); err != nil {
		return nil
	}
	err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		sf := sourceFile{Rel: rel, Pkg: f.Name.Name}
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			sf.Imports = append(sf.Imports, p)
		}
		parts := strings.Split(rel, "/")
		if len(parts) >= 4 && parts[0] == "internal" && parts[1] == "domain" {
			sf.Domain = parts[2]
			if len(parts) >= 5 {
				sf.Layer = parts[3]
			}
		}
		out = append(out, sf)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func domainFiles(t *testing.T, root string) []sourceFile {
	t.Helper()
	files := loadSources(t, root, "internal/domain")
	if len(files) == 0 {
		t.Fatal("nenhum arquivo encontrado em internal/domain: o teste não está verificando nada")
	}
	return files
}

func domainNames(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, "internal", "domain"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		t.Fatal("nenhum domínio encontrado em internal/domain")
	}
	return names
}

// domainImport interpreta "tasks/internal/domain/<dominio>/<camada>[/...]".
func domainImport(imp string) (domain, layer string, ok bool) {
	if !strings.HasPrefix(imp, domainPath+"/") {
		return "", "", false
	}
	parts := strings.Split(strings.TrimPrefix(imp, domainPath+"/"), "/")
	domain = parts[0]
	if len(parts) > 1 {
		layer = parts[1]
	}
	return domain, layer, true
}

func report(t *testing.T, title, fix string, violations []string) {
	t.Helper()
	if len(violations) == 0 {
		return
	}
	sort.Strings(violations)
	t.Errorf("%s\n\n  - %s\n\nComo corrigir: %s\n(Não altere estas regras para passar o teste sem aprovação do usuário.)",
		title, strings.Join(violations, "\n  - "), fix)
}

func readDir(t *testing.T, path string) []os.DirEntry {
	t.Helper()
	entries, err := os.ReadDir(path)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

// ---------------------------------------------------------------------------
// Layout de pastas e arquivos
// ---------------------------------------------------------------------------

func TestInternalTopLevelLayout(t *testing.T) {
	root := apiRoot(t)
	var v []string
	for _, e := range readDir(t, filepath.Join(root, "internal")) {
		switch {
		case !e.IsDir():
			v = append(v, fmt.Sprintf("internal/%s: arquivo solto em internal/", e.Name()))
		case !allowedInternalDirs[e.Name()]:
			v = append(v, fmt.Sprintf("internal/%s/: pasta não prevista", e.Name()))
		}
	}
	report(t, "Estrutura de internal/ fora do padrão.",
		"código de negócio vai em internal/domain/<dominio>/{handler,service,repository}. "+
			"Pastas como internal/handlers, internal/services e internal/repository não existem mais. "+
			"Infraestrutura realmente nova só entra com aprovação do usuário (allowedInternalDirs).", v)
}

func TestDomainLayout(t *testing.T) {
	root := apiRoot(t)
	var v []string
	pastas := strings.Join(layers, ", ")
	domainRoot := filepath.Join(root, "internal", "domain")
	for _, e := range readDir(t, domainRoot) {
		if !e.IsDir() {
			v = append(v, fmt.Sprintf("internal/domain/%s: arquivo solto; domínios são pastas", e.Name()))
			continue
		}
		dom := e.Name()
		for _, sub := range readDir(t, filepath.Join(domainRoot, dom)) {
			rel := fmt.Sprintf("internal/domain/%s/%s", dom, sub.Name())
			if !sub.IsDir() {
				v = append(v, rel+": arquivo na raiz do domínio (pastas permitidas: "+pastas+")")
				continue
			}
			if !contains(layers, sub.Name()) {
				v = append(v, rel+"/: pasta não prevista (pastas permitidas: "+pastas+")")
				continue
			}
			for _, inner := range readDir(t, filepath.Join(domainRoot, dom, sub.Name())) {
				if inner.IsDir() {
					v = append(v, fmt.Sprintf("%s/%s/: subpastas não são permitidas dentro de %s/", rel, inner.Name(), sub.Name()))
				}
			}
		}
	}
	report(t, "Estrutura de um domínio fora do padrão.",
		"pastas permitidas: "+pastas+". Mantenha os arquivos dentro dessas pastas, sem subpastas.", v)
}

func TestFileNaming(t *testing.T) {
	root := apiRoot(t)
	var v []string
	for _, dom := range domainNames(t, root) {
		for _, layer := range layers {
			dir := filepath.Join(root, "internal", "domain", dom, layer)
			if _, err := os.Stat(dir); err != nil {
				continue
			}
			for _, e := range readDir(t, dir) {
				name := e.Name()
				if e.IsDir() || strings.HasSuffix(name, "_test.go") {
					continue
				}
				rel := fmt.Sprintf("internal/domain/%s/%s/%s", dom, layer, name)
				switch layer {
				case layerHandler:
					if !handlerFileName.MatchString(name) {
						v = append(v, rel+": em handler/ use arquivos <Nome>Handler.go")
					}
				case layerService:
					if !serviceFileName.MatchString(name) {
						v = append(v, rel+": em service/ use arquivos <Nome>Service.go")
					}
				case layerRepository:
					if name != "queries.sql" && !repositoryFileName.MatchString(name) {
						v = append(v, rel+": em repository/ são permitidos <Nome>Repository.go e queries.sql")
					}
				case layerContratos:
					if !contratoFileName.MatchString(name) {
						v = append(v, rel+": em contratos/ use arquivos <Nome>.go")
					}
				}
			}
		}
	}
	report(t, "Arquivos com nome fora do padrão.",
		"handler/: <Nome>Handler.go; service/: <Nome>Service.go; contratos/: <Nome>.go. "+
			"Em repository/, use <Nome>Repository.go e queries.sql.", v)
}

func TestPackageNameMatchesLayer(t *testing.T) {
	root := apiRoot(t)
	var v []string
	for _, f := range domainFiles(t, root) {
		if f.Layer == "" {
			continue
		}
		if f.Pkg != f.Layer {
			v = append(v, fmt.Sprintf("%s: package %q, esperado %q", f.Rel, f.Pkg, f.Layer))
		}
	}
	report(t, "Nome de pacote diferente da camada.",
		"use o nome da pasta da camada como nome do pacote.", v)
}

// ---------------------------------------------------------------------------
// Direção das dependências
// ---------------------------------------------------------------------------

func TestDomainImportDirection(t *testing.T) {
	root := apiRoot(t)
	var v []string
	add := func(f sourceFile, imp, why string) {
		v = append(v, fmt.Sprintf("%s importa %s: %s", f.Rel, imp, why))
	}
	for _, f := range domainFiles(t, root) {
		for _, imp := range f.Imports {
			if imp == internalPath+"/container" {
				add(f, imp, "domínios não conhecem o container (wiring fica só no container)")
				continue
			}
			if f.Layer == layerService && (strings.HasPrefix(imp, "github.com/jackc/pgx/") || imp == internalPath+"/database") {
				add(f, imp, "service depende dos contratos do domínio para acessar dados")
			}
			td, tl, ok := domainImport(imp)
			if !ok {
				continue
			}
			same := td == f.Domain
			if tl == layerContratos && !same && f.Layer == layerRepository {
				add(f, imp, "repository usa os contratos do próprio domínio")
			}
			switch f.Layer {
			case layerHandler:
				if tl == layerRepository {
					add(f, imp, "handler fala com service, nunca com repository")
				}
				if tl == layerHandler && !same {
					add(f, imp, "handler não importa handler de outro domínio")
				}
			case layerService:
				if tl == layerHandler {
					add(f, imp, "service não depende de handler")
				}
				if tl == layerRepository {
					add(f, imp, "service depende das interfaces em contratos/")
				}
			case layerRepository:
				if tl == layerHandler || tl == layerService {
					add(f, imp, "repository não depende de handler nem de service")
				}
				if tl == layerRepository && !same {
					add(f, imp, "repository não importa repository de outro domínio")
				}
			}
		}
	}
	report(t, "Dependência entre camadas/domínios proibida.",
		"handlers usam services e contratos. Services dependem de contratos e o container injeta os repositórios.", v)
}

func TestSharedPackagesDirection(t *testing.T) {
	root := apiRoot(t)
	var v []string
	for _, dir := range sharedPackagesWithoutDomain {
		for _, f := range loadSources(t, root, "internal/"+dir) {
			for _, imp := range f.Imports {
				if _, _, ok := domainImport(imp); ok {
					v = append(v, fmt.Sprintf("%s importa %s: pacotes compartilhados não dependem de domínios", f.Rel, imp))
				}
			}
		}
	}
	for _, f := range loadSources(t, root, "internal/middleware") {
		for _, imp := range f.Imports {
			if _, tl, ok := domainImport(imp); ok && tl != layerService {
				v = append(v, fmt.Sprintf("%s importa %s: middleware só pode importar o `service` de um domínio", f.Rel, imp))
			}
		}
	}
	for _, f := range loadSources(t, root, "internal") {
		if strings.HasPrefix(f.Rel, "internal/container/") {
			continue
		}
		for _, imp := range f.Imports {
			if imp == internalPath+"/container" {
				v = append(v, fmt.Sprintf("%s importa o container: só cmd/ pode usá-lo", f.Rel))
			}
		}
	}
	report(t, "Pacote compartilhado dependendo de camada errada.",
		"utils, models, config, llm, storage e database não importam domínios; middleware só importa domain/*/service; "+
			"o container só é usado por cmd/.", v)
}

func TestLayerPurity(t *testing.T) {
	root := apiRoot(t)
	forbidden := []string{"github.com/gin-gonic/gin", "net/http", internalPath + "/middleware"}
	var v []string
	for _, f := range domainFiles(t, root) {
		if f.Layer != layerService && f.Layer != layerRepository && f.Layer != layerContratos {
			continue
		}
		for _, imp := range f.Imports {
			if contains(forbidden, imp) {
				v = append(v, fmt.Sprintf("%s (%s) importa %s", f.Rel, f.Layer, imp))
			}
		}
	}
	report(t, "service, repository ou contratos acoplados a HTTP.",
		"gin, net/http e middleware pertencem ao handler.", v)
}

func TestContratosIndependentesDaInfraestrutura(t *testing.T) {
	var v []string
	for _, f := range domainFiles(t, apiRoot(t)) {
		if f.Layer != layerContratos {
			continue
		}
		for _, imp := range f.Imports {
			if strings.HasPrefix(imp, internalPath+"/") || strings.HasPrefix(imp, "github.com/jackc/pgx/") || imp == "database/sql" {
				v = append(v, fmt.Sprintf("%s importa %s", f.Rel, imp))
			}
		}
	}
	report(t, "Contratos acoplados a outras camadas ou ao banco de dados.",
		"declare os tipos do domínio em contratos/ e converta os tipos de persistência em repository/.", v)
}

// ---------------------------------------------------------------------------
// Consultas PostgreSQL
// ---------------------------------------------------------------------------

var (
	reConsultaDeclarada = regexp.MustCompile(`(?m)^-- consulta: (\w+)[ \t]*\r?$`)
	reConsultaUsada     = regexp.MustCompile(`r\.consultas(?:\.Executar\(ctx,|, ctx,|,)\s*"([^"]+)"`)
)

func TestConsultasDosRepositorios(t *testing.T) {
	root := apiRoot(t)
	var v []string
	arquivos := map[string]bool{}
	err := filepath.WalkDir(filepath.Join(root, "internal"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".sql") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, "internal/database/migrations/") {
			return nil
		}
		parts := strings.Split(rel, "/")
		if len(parts) == 5 && parts[1] == "domain" && parts[3] == layerRepository && parts[4] == "queries.sql" {
			arquivos[parts[2]] = true
			return nil
		}
		v = append(v, rel+": arquivo .sql fora de internal/domain/<dominio>/repository/queries.sql")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(arquivos) == 0 {
		t.Fatal("nenhum repository/queries.sql encontrado")
	}

	for _, dom := range domainNames(t, root) {
		rel := filepath.Join("internal", "domain", dom, layerRepository)
		dir := filepath.Join(root, rel)
		entradas, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if !arquivos[dom] {
			v = append(v, rel+": falta queries.sql")
			continue
		}
		sql, err := os.ReadFile(filepath.Join(dir, "queries.sql"))
		if err != nil {
			t.Fatal(err)
		}
		declaradas := map[string]bool{}
		for _, m := range reConsultaDeclarada.FindAllStringSubmatch(string(sql), -1) {
			if declaradas[m[1]] {
				v = append(v, rel+": consulta duplicada: "+m[1])
			}
			declaradas[m[1]] = true
		}
		if len(declaradas) == 0 {
			v = append(v, rel+": queries.sql não tem consultas nomeadas")
		}
		usadas := map[string]bool{}
		for _, entrada := range entradas {
			if !repositoryFileName.MatchString(entrada.Name()) {
				continue
			}
			codigo, err := os.ReadFile(filepath.Join(dir, entrada.Name()))
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range reConsultaUsada.FindAllStringSubmatch(string(codigo), -1) {
				usadas[m[1]] = true
				if !declaradas[m[1]] {
					v = append(v, rel+": consulta ausente em queries.sql: "+m[1])
				}
			}
		}
		for nome := range declaradas {
			if !usadas[nome] {
				v = append(v, rel+": consulta sem implementação: "+nome)
			}
		}
	}
	report(t, "Consultas fora de sincronia.", "declare as consultas com -- consulta: Nome em repository/queries.sql e use o mesmo nome no repositório.", v)
}

// ---------------------------------------------------------------------------
// Utilidades
// ---------------------------------------------------------------------------

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
