package utils

import (
	"html"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

var (
	reTagHtml             = regexp.MustCompile(`(?i)<[a-z][a-z0-9:-]*(?:\s|/?>)`)
	reQuebraBloco         = regexp.MustCompile(`(?i)<br\s*/?>|</(p|div|li|h[1-6]|tr)>`)
	reLinhasVazias        = regexp.MustCompile(`\n{3,}`)
	reEspacosLinhas       = regexp.MustCompile(`[ \t]+`)
	politicaDescricaoHtml = bluemonday.UGCPolicy()
)

// NormalizarDescricaoHtml sanitiza fragmentos HTML e converte descrições em texto puro.
func NormalizarDescricaoHtml(descricao string) string {
	if reTagHtml.MatchString(descricao) {
		return strings.TrimSpace(politicaDescricaoHtml.Sanitize(descricao))
	}
	return TextoParaHtml(descricao)
}

// TextoParaHtml converte texto puro em HTML seguro para o campo de descrição, que a
// interface renderiza como HTML. Escapa o conteúdo; linhas em branco separam parágrafos
// e quebras simples viram <br>.
func TextoParaHtml(texto string) string {
	texto = strings.TrimSpace(strings.ReplaceAll(texto, "\r\n", "\n"))
	if texto == "" {
		return ""
	}

	var b strings.Builder
	for _, paragrafo := range strings.Split(texto, "\n\n") {
		paragrafo = strings.TrimSpace(paragrafo)
		if paragrafo == "" {
			continue
		}
		b.WriteString("<p>")
		b.WriteString(strings.ReplaceAll(html.EscapeString(paragrafo), "\n", "<br>"))
		b.WriteString("</p>")
	}
	return b.String()
}

// HtmlParaTexto converte HTML em texto puro preservando quebras de parágrafo, de linha e de item.
func HtmlParaTexto(conteudo string) string {
	comQuebras := reQuebraBloco.ReplaceAllString(conteudo, "\n")
	semTags := bluemonday.StrictPolicy().Sanitize(comQuebras)
	texto := html.UnescapeString(semTags)

	linhas := strings.Split(texto, "\n")
	for i, l := range linhas {
		linhas[i] = strings.TrimSpace(reEspacosLinhas.ReplaceAllString(l, " "))
	}
	texto = strings.Join(linhas, "\n")
	return strings.TrimSpace(reLinhasVazias.ReplaceAllString(texto, "\n\n"))
}
