package utils

import "testing"

func TestNormalizarDescricaoHtml(t *testing.T) {
	for _, caso := range []struct {
		nome     string
		entrada  string
		esperado string
	}{
		{
			nome:     "preserva parágrafos e listas",
			entrada:  "<p>Revisar &amp; publicar<br>Hoje</p><ul><li>Conferir</li></ul>",
			esperado: "<p>Revisar &amp; publicar<br>Hoje</p><ul><li>Conferir</li></ul>",
		},
		{
			nome:     "sanitiza atributos de estilo",
			entrada:  `<p style="white-space: nowrap">Descrição</p>`,
			esperado: "<p>Descrição</p>",
		},
		{
			nome:     "converte texto puro com quebras",
			entrada:  "Revisar & publicar\r\nHoje\r\n\r\nConferir",
			esperado: "<p>Revisar &amp; publicar<br>Hoje</p><p>Conferir</p>",
		},
		{nome: "descrição omitida"},
	} {
		t.Run(caso.nome, func(t *testing.T) {
			if resultado := NormalizarDescricaoHtml(caso.entrada); resultado != caso.esperado {
				t.Errorf("descrição normalizada = %q, esperado %q", resultado, caso.esperado)
			}
		})
	}
}
