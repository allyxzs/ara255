package main

// Demonstração determinística offline, dados fictícios fixos.
func entradaDemo() Entrada {
	return Entrada{
		Ocasiao: "Aniversário de 80 anos", Homenageado: "Vó Cida",
		Data: "2026-12-20", OrcamentoCentavos: 60000, ManterSegredo: true,
		Participantes: []Participante{
			{Nome: "Lia", ContribuicaoCentavos: 15000, Confirmado: true},
			{Nome: "Rafa", ContribuicaoCentavos: 15000, Confirmado: true},
			{Nome: "Theo", ContribuicaoCentavos: 10000, Confirmado: true},
			{Nome: "Mia", ContribuicaoCentavos: 15000, Confirmado: true},
			{Nome: "Bento", ContribuicaoCentavos: 0, Confirmado: false},
		},
		Ideias: []Ideia{
			{Titulo: "Kit jardinagem premium", PrecoCentavos: 54990, Votos: 4},
			{Titulo: "Day spa para dois", PrecoCentavos: 70000, Votos: 3},
			{Titulo: "Livro de receitas ilustrado", PrecoCentavos: 18990, Votos: 2},
		},
	}
}

func demoRelatorio() Relatorio {
	rel, err := planejar(entradaDemo())
	if err != nil {
		panic(err)
	}
	return rel
}

func demoJSON() string {
	return relatorioJSON(demoRelatorio())
}
