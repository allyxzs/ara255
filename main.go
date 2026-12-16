// ARA 255 — Presentes em Grupo (CLI + servidor local 127.0.0.1:2550).
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const ajuda = `ARA 255 Presentes em Grupo — organizar surpresas e dividir custos.

Uso: ara255 <comando> [opções]

Comandos:
  demo                      demonstração offline determinística (JSON)
  planejar ARQUIVO.json     planeja a sua surpresa (JSON)
  grafico [ARQUIVO]         gera o gráfico SVG (padrão: assets/grafico.svg)
  serve [--porta N]         interface web em 127.0.0.1:2550
  --version / --help

Tudo local e privado: nenhuma rede externa, segredos mascarados (••••).
`

func executar(args []string) error {
	comando := "--help"
	if len(args) > 0 {
		comando = args[0]
	}
	resto := []string{}
	if len(args) > 1 {
		resto = args[1:]
	}
	switch comando {
	case "--help", "-h", "help":
		fmt.Print(ajuda)
	case "--version", "version":
		fmt.Println("ara255 " + versao)
	case "demo":
		fmt.Println(demoJSON())
	case "planejar":
		if len(resto) == 0 {
			return fmt.Errorf("informe o arquivo JSON do presente")
		}
		bruto, err := os.ReadFile(resto[0])
		if err != nil {
			return err
		}
		rel, err := analisarJSON(bruto)
		if err != nil {
			return err
		}
		fmt.Println(relatorioJSON(rel))
	case "grafico":
		destino := "assets/grafico.svg"
		if len(resto) > 0 {
			destino = resto[0]
		}
		if pai := filepath.Dir(destino); pai != "." {
			if err := os.MkdirAll(pai, 0o755); err != nil {
				return err
			}
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico em " + destino)
	case "serve":
		porta := portaPadrao
		for i, arg := range resto {
			if arg == "--porta" && i+1 < len(resto) {
				valor, err := strconv.Atoi(resto[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", resto[i+1])
				}
				porta = valor
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s\n\n%s", comando, ajuda)
	}
	return nil
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
