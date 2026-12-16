package main

import (
	"strings"
	"testing"
)

func TestDemoDeterministicaENumeros(t *testing.T) {
	if demoJSON() != demoJSON() {
		t.Fatal("demo não determinística")
	}
	rel := demoRelatorio()
	if rel.ArrecadadoCentavos != 55000 || rel.CotaCentavos != 12000 {
		t.Fatalf("arrecadado/cota inesperados: %+v", rel)
	}
	if rel.FaltaOrcamentoCentavos != 5000 || rel.Confirmados != 4 {
		t.Fatalf("falta/confirmados inesperados: %+v", rel)
	}
}

func TestVencedoraCabeESobra(t *testing.T) {
	rel := demoRelatorio()
	if rel.Vencedora == nil || rel.Vencedora.Titulo != "Kit jardinagem premium" {
		t.Fatalf("vencedora inesperada: %+v", rel.Vencedora)
	}
	if !rel.VencedoraCabe || rel.SobraAposIdeiaCentavos != 10 {
		t.Fatalf("sobra inesperada: %d", rel.SobraAposIdeiaCentavos)
	}
}

func TestDivisaoExcedenteEFalta(t *testing.T) {
	rel := demoRelatorio()
	porNome := map[string]Divisao{}
	for _, d := range rel.Divisao {
		porNome[d.Nome] = d
	}
	if porNome["Lia"].ExcedenteCentavos != 3000 {
		t.Fatalf("excedente da Lia: %+v", porNome["Lia"])
	}
	if porNome["Theo"].FaltaParaCotaCentavos != 2000 {
		t.Fatalf("falta do Theo: %+v", porNome["Theo"])
	}
	if rel.Divisao[len(rel.Divisao)-1].Nome != "Bento" {
		t.Fatal("não confirmado deveria vir por último")
	}
}

func TestAlertaNaoConfirmado(t *testing.T) {
	rel := demoRelatorio()
	if len(rel.Alertas) != 1 || !strings.Contains(rel.Alertas[0], "Bento") {
		t.Fatalf("alertas inesperados: %v", rel.Alertas)
	}
}

func TestHomenageadoNoGrupoAlerta(t *testing.T) {
	entrada := entradaDemo()
	entrada.Participantes = append(entrada.Participantes,
		Participante{Nome: "Vó Cida", Confirmado: true})
	rel, err := planejar(entrada)
	if err != nil {
		t.Fatal(err)
	}
	achou := false
	for _, alerta := range rel.Alertas {
		if strings.Contains(alerta, "homenageado está entre") {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("faltou alerta de surpresa: %v", rel.Alertas)
	}
}

func TestEmpateDeVotosMenorPrecoVence(t *testing.T) {
	entrada := entradaDemo()
	entrada.Ideias = []Ideia{
		{Titulo: "Cara", PrecoCentavos: 50000, Votos: 3},
		{Titulo: "Barata", PrecoCentavos: 20000, Votos: 3},
	}
	rel, err := planejar(entrada)
	if err != nil {
		t.Fatal(err)
	}
	if rel.Vencedora.Titulo != "Barata" {
		t.Fatalf("desempate errado: %+v", rel.Vencedora)
	}
}

func TestCotaComRestoParaCima(t *testing.T) {
	entrada := entradaDemo()
	entrada.OrcamentoCentavos = 10000
	entrada.Participantes = entrada.Participantes[:3]
	rel, err := planejar(entrada)
	if err != nil {
		t.Fatal(err)
	}
	if rel.CotaCentavos != 3334 {
		t.Fatalf("cota com resto: %d", rel.CotaCentavos)
	}
}

func TestFormatarReais(t *testing.T) {
	casos := map[int]string{60000: "R$ 600,00", 10: "R$ 0,10", 123456: "R$ 1.234,56",
		-500: "-R$ 5,00"}
	for centavos, esperado := range casos {
		if formatarReais(centavos) != esperado {
			t.Fatalf("%d -> %s, esperado %s", centavos, formatarReais(centavos), esperado)
		}
	}
}

func TestMascararSegredoEEmail(t *testing.T) {
	saida := mascarar("comprar token=abc123secreto e avisar lia@exemplo.com")
	if strings.Contains(saida, "abc123secreto") || strings.Contains(saida, "lia@exemplo.com") {
		t.Fatalf("segredo vazou: %s", saida)
	}
	if !strings.Contains(saida, "••••") {
		t.Fatalf("sem máscara: %s", saida)
	}
}

func TestErrosDeValidacao(t *testing.T) {
	invalidas := []Entrada{
		{},
		{Homenageado: "X", OrcamentoCentavos: 0},
		{Homenageado: "X", OrcamentoCentavos: 1000},
		{Homenageado: "X", OrcamentoCentavos: 1000,
			Participantes: []Participante{{Nome: "Lia"}}},
		{Homenageado: "X", OrcamentoCentavos: 1000,
			Participantes: []Participante{{Nome: "Lia", ContribuicaoCentavos: -1}},
			Ideias:        []Ideia{{Titulo: "Y", PrecoCentavos: 100}}},
	}
	for i, entrada := range invalidas {
		if _, err := planejar(entrada); err == nil {
			t.Fatalf("entrada %d deveria falhar", i)
		}
	}
	if _, err := analisarJSON([]byte("{quebrado")); err == nil {
		t.Fatal("JSON quebrado deveria falhar")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	svg := graficoSVG()
	if svg != graficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(svg, "R$ 550,00") || !strings.Contains(svg, "#fb7185") {
		t.Fatal("gráfico sem números/paleta da demo")
	}
}

func TestPaginaTemCaixaEPaleta(t *testing.T) {
	for _, trecho := range []string{"Presentes", "caixa", "#fb7185", "/api/analisar"} {
		if !strings.Contains(paginaHTML, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
}
