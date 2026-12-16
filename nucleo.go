// Núcleo do ARA 255 — Presentes em Grupo.
//
// Organiza a surpresa: votação de ideias, cota igualitária, divisão de
// custos entre participantes e alertas (não confirmado, ideia acima do
// orçamento, homenageado no grupo). Só biblioteca padrão, tudo local;
// segredos que aparecerem nos textos são mascarados.
package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 2550
const dataReferencia = "2026-12-16"

type Participante struct {
	Nome                 string `json:"nome"`
	ContribuicaoCentavos int    `json:"contribuicao_centavos"`
	Confirmado           bool   `json:"confirmado"`
}

type Ideia struct {
	Titulo        string `json:"titulo"`
	PrecoCentavos int    `json:"preco_centavos"`
	Votos         int    `json:"votos"`
}

type Entrada struct {
	Ocasiao           string         `json:"ocasiao"`
	Homenageado       string         `json:"homenageado"`
	Data              string         `json:"data"`
	OrcamentoCentavos int            `json:"orcamento_centavos"`
	ManterSegredo     bool           `json:"manter_segredo"`
	Participantes     []Participante `json:"participantes"`
	Ideias            []Ideia        `json:"ideias"`
}

type Divisao struct {
	Nome                  string `json:"nome"`
	ContribuicaoCentavos  int    `json:"contribuicao_centavos"`
	Confirmado            bool   `json:"confirmado"`
	FaltaParaCotaCentavos int    `json:"falta_para_cota_centavos"`
	ExcedenteCentavos     int    `json:"excedente_centavos"`
}

type Relatorio struct {
	Agente                 string    `json:"agente"`
	Ocasiao                string    `json:"ocasiao"`
	Homenageado            string    `json:"homenageado"`
	Data                   string    `json:"data"`
	DataReferencia         string    `json:"data_referencia"`
	ManterSegredo          bool      `json:"manter_segredo"`
	OrcamentoCentavos      int       `json:"orcamento_centavos"`
	Orcamento              string    `json:"orcamento"`
	ArrecadadoCentavos     int       `json:"arrecadado_centavos"`
	Arrecadado             string    `json:"arrecadado"`
	FaltaOrcamentoCentavos int       `json:"falta_orcamento_centavos"`
	CotaCentavos           int       `json:"cota_centavos"`
	Cota                   string    `json:"cota"`
	Participantes          int       `json:"participantes"`
	Confirmados            int       `json:"confirmados"`
	Divisao                []Divisao `json:"divisao"`
	Ideias                 []Ideia   `json:"ideias"`
	Vencedora              *Ideia    `json:"vencedora"`
	VencedoraCabe          bool      `json:"vencedora_cabe_no_arrecadado"`
	SobraAposIdeiaCentavos int       `json:"sobra_apos_ideia_centavos"`
	Alertas                []string  `json:"alertas"`
}

var (
	reSegredo = regexp.MustCompile(`(?i)\b(token|senha|secret|chave|api[_-]?key)\s*[:=]\s*\S+`)
	reLongo   = regexp.MustCompile(`\b[A-Za-z0-9_\-]{24,}\b`)
	reEmail   = regexp.MustCompile(`\b([\w.+-])[\w.+-]*@([\w-]+\.[\w.-]+)\b`)
)

func mascarar(texto string) string {
	texto = reSegredo.ReplaceAllString(texto, "$1=••••")
	texto = reEmail.ReplaceAllString(texto, "$1•••@$2")
	return reLongo.ReplaceAllString(texto, "••••")
}

func formatarReais(centavos int) string {
	sinal := ""
	if centavos < 0 {
		sinal = "-"
		centavos = -centavos
	}
	reais := fmt.Sprintf("%d", centavos/100)
	agrupado := ""
	for len(reais) > 3 {
		agrupado = "." + reais[len(reais)-3:] + agrupado
		reais = reais[:len(reais)-3]
	}
	return fmt.Sprintf("%sR$ %s%s,%02d", sinal, reais, agrupado, centavos%100)
}

func normalizar(texto string) string {
	return strings.ToLower(strings.Join(strings.Fields(texto), " "))
}

func planejar(entrada Entrada) (Relatorio, error) {
	if strings.TrimSpace(entrada.Homenageado) == "" {
		return Relatorio{}, fmt.Errorf("'homenageado' é obrigatório")
	}
	if entrada.OrcamentoCentavos <= 0 {
		return Relatorio{}, fmt.Errorf("'orcamento_centavos' deve ser > 0")
	}
	if len(entrada.Participantes) == 0 {
		return Relatorio{}, fmt.Errorf("informe ao menos um participante")
	}
	if len(entrada.Ideias) == 0 {
		return Relatorio{}, fmt.Errorf("informe ao menos uma ideia de presente")
	}

	rel := Relatorio{
		Agente: "ara255", Ocasiao: mascarar(entrada.Ocasiao),
		Homenageado: mascarar(entrada.Homenageado), Data: entrada.Data,
		DataReferencia: dataReferencia, ManterSegredo: entrada.ManterSegredo,
		OrcamentoCentavos: entrada.OrcamentoCentavos,
		Orcamento:         formatarReais(entrada.OrcamentoCentavos),
		Participantes:     len(entrada.Participantes),
		Alertas:           []string{},
	}
	// Cota igualitária: orçamento dividido por todos, para cima.
	rel.CotaCentavos = (entrada.OrcamentoCentavos + len(entrada.Participantes) - 1) /
		len(entrada.Participantes)
	rel.Cota = formatarReais(rel.CotaCentavos)

	vistos := map[string]int{}
	for i, p := range entrada.Participantes {
		if strings.TrimSpace(p.Nome) == "" {
			return Relatorio{}, fmt.Errorf("participante %d: 'nome' é obrigatório", i+1)
		}
		if p.ContribuicaoCentavos < 0 {
			return Relatorio{}, fmt.Errorf("participante %s: contribuição negativa", p.Nome)
		}
		vistos[normalizar(p.Nome)]++
		if p.Confirmado {
			rel.Confirmados++
			rel.ArrecadadoCentavos += p.ContribuicaoCentavos
		}
		falta := rel.CotaCentavos - p.ContribuicaoCentavos
		if falta < 0 {
			falta = 0
		}
		excedente := p.ContribuicaoCentavos - rel.CotaCentavos
		if excedente < 0 {
			excedente = 0
		}
		rel.Divisao = append(rel.Divisao, Divisao{
			Nome: mascarar(p.Nome), ContribuicaoCentavos: p.ContribuicaoCentavos,
			Confirmado: p.Confirmado, FaltaParaCotaCentavos: falta,
			ExcedenteCentavos: excedente,
		})
		if entrada.ManterSegredo && normalizar(p.Nome) == normalizar(entrada.Homenageado) {
			rel.Alertas = append(rel.Alertas,
				"atenção: o homenageado está entre os participantes da surpresa")
		}
		if !p.Confirmado {
			rel.Alertas = append(rel.Alertas,
				fmt.Sprintf("%s ainda não confirmou participação", mascarar(p.Nome)))
		}
	}
	for nome, vezes := range vistos {
		if vezes > 1 {
			rel.Alertas = append(rel.Alertas,
				fmt.Sprintf("participante duplicado: %s aparece %d×", nome, vezes))
		}
	}
	sort.Slice(rel.Divisao, func(i, j int) bool {
		if rel.Divisao[i].Confirmado != rel.Divisao[j].Confirmado {
			return rel.Divisao[i].Confirmado
		}
		return normalizar(rel.Divisao[i].Nome) < normalizar(rel.Divisao[j].Nome)
	})

	rel.Arrecadado = formatarReais(rel.ArrecadadoCentavos)
	rel.FaltaOrcamentoCentavos = entrada.OrcamentoCentavos - rel.ArrecadadoCentavos
	if rel.FaltaOrcamentoCentavos < 0 {
		rel.FaltaOrcamentoCentavos = 0
	}

	ideias := make([]Ideia, len(entrada.Ideias))
	for i, ideia := range entrada.Ideias {
		if strings.TrimSpace(ideia.Titulo) == "" || ideia.PrecoCentavos <= 0 {
			return Relatorio{}, fmt.Errorf("ideia %d: título e preço > 0 são obrigatórios", i+1)
		}
		ideia.Titulo = mascarar(ideia.Titulo)
		ideias[i] = ideia
	}
	sort.Slice(ideias, func(i, j int) bool {
		if ideias[i].Votos != ideias[j].Votos {
			return ideias[i].Votos > ideias[j].Votos
		}
		if ideias[i].PrecoCentavos != ideias[j].PrecoCentavos {
			return ideias[i].PrecoCentavos < ideias[j].PrecoCentavos
		}
		return normalizar(ideias[i].Titulo) < normalizar(ideias[j].Titulo)
	})
	rel.Ideias = ideias
	vencedora := ideias[0]
	rel.Vencedora = &vencedora
	rel.VencedoraCabe = vencedora.PrecoCentavos <= rel.ArrecadadoCentavos
	rel.SobraAposIdeiaCentavos = rel.ArrecadadoCentavos - vencedora.PrecoCentavos
	if vencedora.PrecoCentavos > entrada.OrcamentoCentavos {
		rel.Alertas = append(rel.Alertas, fmt.Sprintf(
			"ideia vencedora (%s) acima do orçamento (%s)",
			formatarReais(vencedora.PrecoCentavos), rel.Orcamento))
	} else if !rel.VencedoraCabe {
		rel.Alertas = append(rel.Alertas, fmt.Sprintf(
			"faltam %s arrecadados para a ideia vencedora",
			formatarReais(vencedora.PrecoCentavos-rel.ArrecadadoCentavos)))
	}
	sort.Strings(rel.Alertas)
	return rel, nil
}

func analisarJSON(bruto []byte) (Relatorio, error) {
	var entrada Entrada
	if err := json.Unmarshal(bruto, &entrada); err != nil {
		return Relatorio{}, fmt.Errorf("JSON inválido: %w", err)
	}
	return planejar(entrada)
}

func relatorioJSON(rel Relatorio) string {
	bruto, _ := json.MarshalIndent(rel, "", "  ")
	return string(bruto)
}
