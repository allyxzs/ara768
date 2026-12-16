package main

import (
	_ "embed"
	"encoding/json"
)

//go:embed exemplo/canario.json
var canarioDemoJSON []byte

// EntradaDemo é idêntica a exemplo/canario.json (embutida via go:embed).
func EntradaDemo() Entrada {
	var e Entrada
	if err := json.Unmarshal(canarioDemoJSON, &e); err != nil {
		panic(err)
	}
	return e
}

func RelatorioDemo() Relatorio { return Avaliar(EntradaDemo()) }
