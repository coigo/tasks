// Package architecture contém as fitness functions do backend.
//
// Estes testes verificam a estrutura descrita no AGENTS.md (seção "Backend Structure"):
//
//	internal/domain/<dominio>/{handler,service,repository}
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
)

var layers = []string{layerHandler, layerService, layerRepository}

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

// Arquivos de repository/ gerados pelo sqlc (não editar à mão).
var sqlcGeneratedFiles = []string{"db.go", "models.go", "queries.sql.go", "copyfrom.go"}

// Arquivos permitidos em repository/ (além de *_test.go).
var repositoryAllowedFiles = map[string]bool{
	"db.go":          true,
	"models.go":      true,
	"queries.sql.go": true,
	"copyfrom.go":    true,
	"ports.go":       true,
	"queries.sql":    true,
}

var (
	handlerFileName = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*Handler\.go$`)
	serviceFileName = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*Service\.go$`)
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
	Layer   string // handler, service, repository ou vazio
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
				v = append(v, rel+": arquivo na raiz do domínio (coloque em handler/, service/ ou repository/)")
				continue
			}
			if !contains(layers, sub.Name()) {
				v = append(v, rel+"/: pasta não prevista (use apenas handler, service e repository)")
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
		"cada domínio tem somente as pastas handler/, service/ e repository/, sem subpastas e sem arquivos soltos na raiz.", v)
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
					if !repositoryAllowedFiles[name] {
						v = append(v, rel+": em repository/ só são permitidos "+strings.Join(sortedKeys(repositoryAllowedFiles), ", "))
					}
				}
			}
		}
	}
	report(t, "Arquivos com nome fora do padrão.",
		"handler/: <Nome>Handler.go; service/: <Nome>Service.go; repository/: queries.sql, ports.go e os arquivos gerados pelo sqlc. "+
			"Helpers genéricos vão em internal/utils; interfaces do repositório em repository/ports.go.", v)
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
		"o pacote de handler/ é `handler`, o de service/ é `service` e o de repository/ é `repository`.", v)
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
			td, tl, ok := domainImport(imp)
			if !ok {
				continue
			}
			same := td == f.Domain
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
				if tl == layerRepository && !same {
					add(f, imp, "um domínio nunca usa o repository de outro; copie a query para o queries.sql do próprio domínio")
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
		"o fluxo é handler -> service -> repository. Entre domínios só é permitido importar o `service` de outro domínio "+
			"(use alias, ex.: authservice). Se precisar de dados de outro domínio, declare a query no seu próprio repository.", v)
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
		if f.Layer != layerService && f.Layer != layerRepository {
			continue
		}
		for _, imp := range f.Imports {
			if contains(forbidden, imp) {
				v = append(v, fmt.Sprintf("%s (%s) importa %s", f.Rel, f.Layer, imp))
			}
		}
	}
	report(t, "service/repository acoplados a HTTP.",
		"gin, net/http e middleware pertencem ao handler. service e repository recebem e devolvem dados, sem conhecer HTTP.", v)
}

// ---------------------------------------------------------------------------
// sqlc
// ---------------------------------------------------------------------------

var (
	reQueriesDecl = regexp.MustCompile(`(?m)^-- name: (\w+) :\w+`)
	reQueriesPath = regexp.MustCompile(`(?m)^\s*queries:\s*"?([^"\s]+)"?\s*$`)
	reOutPath     = regexp.MustCompile(`(?m)^\s*out:\s*"?([^"\s]+)"?\s*$`)
	rePackage     = regexp.MustCompile(`(?m)^\s*package:\s*"?([^"\s]+)"?\s*$`)
	reSchemaPath  = regexp.MustCompile(`(?m)^\s*schema:\s*"?([^"\s]+)"?\s*$`)
	reQueriesFunc = regexp.MustCompile(`(?m)^func \(q \*Queries\) (\w+)\(`)
)

func TestSqlcConfigMatchesDomains(t *testing.T) {
	root := apiRoot(t)
	var v []string

	// queries.sql só pode existir em domain/<d>/repository/.
	expected := map[string]bool{}
	_ = filepath.WalkDir(filepath.Join(root, "internal"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".sql") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, "internal/database/migrations/") {
			return nil
		}
		parts := strings.Split(rel, "/")
		if len(parts) == 5 && parts[1] == "domain" && parts[3] == layerRepository && parts[4] == "queries.sql" {
			expected[parts[2]] = true
			return nil
		}
		v = append(v, rel+": arquivo .sql fora de internal/domain/<dominio>/repository/queries.sql")
		return nil
	})

	cfgBytes, err := os.ReadFile(filepath.Join(root, "sqlc.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	blocks := strings.Split(string(cfgBytes), "- engine:")[1:]
	found := map[string]bool{}
	for i, b := range blocks {
		q := first(reQueriesPath, b)
		out := first(reOutPath, b)
		pkg := first(rePackage, b)
		schema := first(reSchemaPath, b)
		parts := strings.Split(q, "/")
		if len(parts) != 5 || parts[0] != "internal" || parts[1] != "domain" || parts[3] != layerRepository || parts[4] != "queries.sql" {
			v = append(v, fmt.Sprintf("sqlc.yaml bloco %d: queries %q deve ser internal/domain/<dominio>/repository/queries.sql", i+1, q))
			continue
		}
		dom := parts[2]
		found[dom] = true
		if out != "internal/domain/"+dom+"/repository" {
			v = append(v, fmt.Sprintf("sqlc.yaml (%s): out %q deve ser internal/domain/%s/repository", dom, out, dom))
		}
		if pkg != layerRepository {
			v = append(v, fmt.Sprintf("sqlc.yaml (%s): package %q deve ser %q", dom, pkg, layerRepository))
		}
		if schema != "internal/database/migrations" {
			v = append(v, fmt.Sprintf("sqlc.yaml (%s): schema %q deve ser internal/database/migrations", dom, schema))
		}
	}
	for dom := range expected {
		if !found[dom] {
			v = append(v, fmt.Sprintf("sqlc.yaml: falta o bloco do domínio %q (tem repository/queries.sql)", dom))
		}
	}
	for dom := range found {
		if !expected[dom] {
			v = append(v, fmt.Sprintf("sqlc.yaml: bloco do domínio %q sem internal/domain/%s/repository/queries.sql", dom, dom))
		}
	}
	report(t, "sqlc.yaml e domínios fora de sincronia.",
		"cada domínio com queries tem exatamente um bloco no sqlc.yaml, apontando para repository/queries.sql e gerando em repository/ com package `repository`.", v)
}

func TestSqlcGeneratedCodeIsInSync(t *testing.T) {
	root := apiRoot(t)
	var v []string
	checked := 0
	for _, dom := range domainNames(t, root) {
		dir := filepath.Join(root, "internal", "domain", dom, layerRepository)
		sqlBytes, err := os.ReadFile(filepath.Join(dir, "queries.sql"))
		if err != nil {
			continue
		}
		checked++
		rel := "internal/domain/" + dom + "/repository/"

		// Os arquivos gerados existem e continuam marcados como gerados.
		for _, name := range []string{"db.go", "models.go", "queries.sql.go"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
				v = append(v, rel+name+": não existe; rode `sqlc generate`")
			}
		}
		generated := map[string]bool{}
		for _, name := range sqlcGeneratedFiles {
			b, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				continue
			}
			if !strings.HasPrefix(string(b), "// Code generated by sqlc. DO NOT EDIT.") {
				v = append(v, rel+name+": perdeu o cabeçalho de arquivo gerado; não edite à mão, use `sqlc generate`")
			}
			for _, m := range reQueriesFunc.FindAllStringSubmatch(string(b), -1) {
				if m[1] != "WithTx" {
					generated[m[1]] = true
				}
			}
		}
		// Cada query declarada tem método gerado, e vice-versa.
		declared := map[string]bool{}
		for _, m := range reQueriesDecl.FindAllStringSubmatch(string(sqlBytes), -1) {
			declared[m[1]] = true
			if !generated[m[1]] {
				v = append(v, fmt.Sprintf("%squeries.sql: query %s sem método gerado; rode `sqlc generate`", rel, m[1]))
			}
		}
		for name := range generated {
			if !declared[name] {
				v = append(v, fmt.Sprintf("%s: método gerado %s sem query em queries.sql (código gerado desatualizado ou editado à mão)", rel, name))
			}
		}
		// ports.go é escrito à mão e não pode virar arquivo gerado.
		if b, err := os.ReadFile(filepath.Join(dir, "ports.go")); err == nil && strings.Contains(string(b), "Code generated") {
			v = append(v, rel+"ports.go: é escrito à mão e não deve ter cabeçalho de código gerado")
		}
	}
	if checked == 0 {
		t.Fatal("nenhum repository/queries.sql encontrado: o teste não está verificando nada")
	}
	report(t, "Código gerado pelo sqlc fora de sincronia com os queries.sql.",
		"edite somente repository/queries.sql e rode, em api/: go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate", v)
}

// ---------------------------------------------------------------------------
// Utilidades
// ---------------------------------------------------------------------------

func first(re *regexp.Regexp, s string) string {
	if m := re.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return ""
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
