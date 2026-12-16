package main

import (
	"fmt"
	"strings"
)

// Gráfico SVG determinístico: contribuição de cada participante × cota.
func graficoSVG() string {
	rel := demoRelatorio()
	maximo := rel.CotaCentavos
	for _, d := range rel.Divisao {
		if d.ContribuicaoCentavos > maximo {
			maximo = d.ContribuicaoCentavos
		}
	}
	altura := 130 + 54*len(rel.Divisao)
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"%d\" viewBox=\"0 0 760 %d\" role=\"img\">\n", altura, altura)
	fmt.Fprintf(&b, "<rect width=\"760\" height=\"%d\" rx=\"18\" fill=\"#2a0a14\"/>\n", altura)
	b.WriteString("<text x=\"36\" y=\"48\" font-family=\"sans-serif\" font-size=\"24\" font-weight=\"bold\" fill=\"#fff1f2\">ARA 255 · divisão de custos</text>\n")
	fmt.Fprintf(&b, "<text x=\"36\" y=\"76\" font-family=\"sans-serif\" font-size=\"14\" fill=\"#fda4af\">%s para %s · arrecadado %s de %s · cota %s</text>\n",
		rel.Ocasiao, rel.Homenageado, rel.Arrecadado, rel.Orcamento, rel.Cota)
	for i, d := range rel.Divisao {
		y := 104 + i*54
		largura := 430 * float64(d.ContribuicaoCentavos) / float64(maximo)
		cor := "#fb7185"
		if !d.Confirmado {
			cor = "#881337"
		}
		fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#ffe4e6\">%s</text>\n", y+16, d.Nome)
		fmt.Fprintf(&b, "<rect x=\"140\" y=\"%d\" width=\"430\" height=\"18\" rx=\"9\" fill=\"#4c0519\"/>\n", y)
		fmt.Fprintf(&b, "<rect x=\"140\" y=\"%d\" width=\"%.1f\" height=\"18\" rx=\"9\" fill=\"%s\"/>\n", y, largura, cor)
		fmt.Fprintf(&b, "<text x=\"584\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" font-weight=\"bold\" fill=\"#fff1f2\">%s</text>\n",
			y+15, formatarReais(d.ContribuicaoCentavos))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
