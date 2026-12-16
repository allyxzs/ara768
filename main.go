package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"
const porta = 7680

func uso() {
	fmt.Print(`ARA 768 — Deploy Canário (a gaiola na mina de carvão)
Versões novas para poucos, depois para todos — se o canário tossir, a rampa para.
Nada sai da máquina.

Uso:
  ara768 demo                 avaliação determinística de exemplo
  ara768 avaliar [arquivo]    avalia um deploy canário JSON (sem arquivo: stdin)
  ara768 avaliar --json arq   relatório em JSON
  ara768 grafico [arquivo]    gera assets/grafico.svg (ou stdout)
  ara768 serve                interface web em http://127.0.0.1:7680
  ara768 --version | --help

'avaliar' sai com código 2 se a decisão for pausar ou abortar.
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Println("ara768", versao)
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Print("ARA 768 · Deploy Canário — descida de demonstração\n")
		fmt.Print(RelatorioDemo().ResumoTexto())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("gráfico da rampa escrito em", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "avaliar":
		rest := args[1:]
		jsonOut := false
		if len(rest) > 0 && rest[0] == "--json" {
			jsonOut = true
			rest = rest[1:]
		}
		var dados []byte
		var err error
		if len(rest) > 0 && rest[0] != "-" {
			dados, err = os.ReadFile(rest[0])
		} else {
			dados, err = io.ReadAll(os.Stdin)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler deploy:", err)
			os.Exit(1)
		}
		var entrada Entrada
		if err := json.Unmarshal(dados, &entrada); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(1)
		}
		rel := Avaliar(entrada)
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rel)
		} else {
			fmt.Print(rel.ResumoTexto())
		}
		if rel.Decisao == "pausar" || rel.Decisao == "abortar" {
			os.Exit(2)
		}
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(1)
	}
}
