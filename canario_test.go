package main

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"
)

func entradaBase() Entrada {
	return Entrada{
		Servico: "busca", VersaoEstavel: "5.1.0", VersaoCanario: "5.2.0",
		EtapasPct: []float64{1, 5, 10, 25, 50, 100}, EtapaAtualPct: 10,
		DuracaoMinPorEtapa: 20, RequisicoesPorHora: 60000,
		Criterios: Criterios{ErroPctMax: 2.5, DiferencaPPMax: 0.5, P95RazaoMax: 1.3,
			MinRequisicoesCanario: 2000, FatorAborto: 2},
		Canario: Coorte{Requisicoes: 6000, Erros: 54, P95Ms: 540},
		Estavel: Coorte{Requisicoes: 54000, Erros: 486, P95Ms: 520},
	}
}

func TestDemoPausaPorDiferenca(t *testing.T) {
	r := RelatorioDemo()
	if r.Decisao != "pausar" {
		t.Fatalf("decisão = %s, quer pausar (%v)", r.Decisao, r.Motivos)
	}
	if math.Abs(r.ErroCanarioPct-1.8) > 1e-9 || math.Abs(r.ErroEstavelPct-0.9) > 1e-9 {
		t.Fatalf("erros = %v × %v", r.ErroCanarioPct, r.ErroEstavelPct)
	}
	if math.Abs(r.DiferencaPP-0.9) > 1e-9 || math.Abs(r.RiscoRelativo-2) > 1e-9 {
		t.Fatalf("diff/risco = %v/%v", r.DiferencaPP, r.RiscoRelativo)
	}
	if !r.Significativo || r.Z < 6 || r.Z > 7.5 {
		t.Fatalf("z=%v p=%v significativo=%v", r.Z, r.PValor, r.Significativo)
	}
	if r.ProximaEtapaPct == nil || *r.ProximaEtapaPct != 25 {
		t.Fatalf("próxima etapa = %v", r.ProximaEtapaPct)
	}
	if r.TempoAte100Min != 60 || len(r.Rampa) != 3 {
		t.Fatalf("rampa: tempo=%v degraus=%d", r.TempoAte100Min, len(r.Rampa))
	}
	if r.Rampa[0].RequisicoesHora != 15000 {
		t.Fatalf("req/h em 25%% = %v", r.Rampa[0].RequisicoesHora)
	}
}

func TestDemoBateComArquivo(t *testing.T) {
	dados, err := os.ReadFile("exemplo/canario.json")
	if err != nil {
		t.Fatal(err)
	}
	var e Entrada
	if err := json.Unmarshal(dados, &e); err != nil {
		t.Fatal(err)
	}
	if Avaliar(e).ResumoTexto() != RelatorioDemo().ResumoTexto() {
		t.Fatal("demo embutida difere do arquivo de exemplo")
	}
	if !strings.Contains(RelatorioDemo().ResumoTexto(), "decisão PAUSAR") {
		t.Fatal("resumo da demo sem PAUSAR")
	}
}

func TestPromoverQuandoSaudavel(t *testing.T) {
	r := Avaliar(entradaBase()) // canário 0,9% = estável 0,9%
	if r.Decisao != "promover" {
		t.Fatalf("decisão = %s (%v)", r.Decisao, r.Motivos)
	}
	if r.Significativo {
		t.Fatalf("diferença zero não pode ser significativa (z=%v)", r.Z)
	}
}

func TestAbortarCanarioToxico(t *testing.T) {
	e := entradaBase()
	e.Canario.Erros = 360 // 6% ≥ 2× o teto de 2,5%
	r := Avaliar(e)
	if r.Decisao != "abortar" {
		t.Fatalf("decisão = %s (%v)", r.Decisao, r.Motivos)
	}
}

func TestAguardarAmostraPequena(t *testing.T) {
	e := entradaBase()
	e.Canario = Coorte{Requisicoes: 300, Erros: 30, P95Ms: 900} // 10%, mas amostra pequena
	r := Avaliar(e)
	if r.Decisao != "aguardar" {
		t.Fatalf("decisão = %s (%v)", r.Decisao, r.Motivos)
	}
	if r.FaltamRequisicoes != 1700 {
		t.Fatalf("faltam = %d", r.FaltamRequisicoes)
	}
}

func TestPausarPorP95(t *testing.T) {
	e := entradaBase()
	e.Canario.P95Ms = 800 // 800/520 = 1,54× > 1,3×
	r := Avaliar(e)
	if r.Decisao != "pausar" || !strings.Contains(strings.Join(r.Motivos, " "), "p95") {
		t.Fatalf("decisão = %s (%v)", r.Decisao, r.Motivos)
	}
}

func TestPausarPorTetoDeErro(t *testing.T) {
	e := entradaBase()
	e.Estavel.Erros = 1350 // estável também ruim: 2,5%
	e.Canario.Erros = 168  // canário 2,8% > teto, diff pequena
	r := Avaliar(e)
	if r.Decisao != "pausar" {
		t.Fatalf("decisão = %s (%v)", r.Decisao, r.Motivos)
	}
}

func TestJaEm100PorCento(t *testing.T) {
	e := entradaBase()
	e.EtapaAtualPct = 100
	r := Avaliar(e)
	if r.Decisao != "promover" || r.ProximaEtapaPct != nil || len(r.Rampa) != 0 {
		t.Fatalf("decisão=%s próxima=%v rampa=%d", r.Decisao, r.ProximaEtapaPct, len(r.Rampa))
	}
}

func TestPadroesQuandoCamposAusentes(t *testing.T) {
	r := Avaliar(Entrada{EtapaAtualPct: 5,
		Canario: Coorte{Requisicoes: 5000, Erros: 25, P95Ms: 400},
		Estavel: Coorte{Requisicoes: 95000, Erros: 475, P95Ms: 400}})
	if r.Decisao != "promover" {
		t.Fatalf("decisão = %s (%v)", r.Decisao, r.Motivos)
	}
	if r.ProximaEtapaPct == nil || *r.ProximaEtapaPct != 10 {
		t.Fatalf("próxima etapa padrão = %v", r.ProximaEtapaPct)
	}
}

func TestTesteDuasProporcoes(t *testing.T) {
	z, p := testeDuasProporcoes(Coorte{Requisicoes: 1000, Erros: 50},
		Coorte{Requisicoes: 1000, Erros: 50})
	if z != 0 || p < 0.99 {
		t.Fatalf("iguais: z=%v p=%v", z, p)
	}
	z, p = testeDuasProporcoes(Coorte{Requisicoes: 1000, Erros: 100},
		Coorte{Requisicoes: 1000, Erros: 50})
	if z < 4 || p > 0.001 {
		t.Fatalf("diferentes: z=%v p=%v", z, p)
	}
	if z, p := testeDuasProporcoes(Coorte{}, Coorte{}); z != 0 || p != 1 {
		t.Fatalf("vazias: z=%v p=%v", z, p)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := GraficoSVG()
	if g != GraficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	for _, trecho := range []string{"ARA 768", "o canário está aqui", "pausar", "10%"} {
		if !strings.Contains(g, trecho) {
			t.Fatalf("gráfico sem %q", trecho)
		}
	}
}
