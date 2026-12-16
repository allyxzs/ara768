package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Coorte é o desempenho observado de uma versão na etapa atual da rampa.
type Coorte struct {
	Requisicoes int     `json:"requisicoes"`
	Erros       int     `json:"erros"`
	P95Ms       float64 `json:"p95_ms"`
}

func (c Coorte) ErroPct() float64 {
	if c.Requisicoes <= 0 {
		return 0
	}
	return 100 * float64(c.Erros) / float64(c.Requisicoes)
}

// Criterios são as regras de promoção da rampa canário.
type Criterios struct {
	ErroPctMax            float64 `json:"erro_pct_max"`
	DiferencaPPMax        float64 `json:"diferenca_pp_max"`
	P95RazaoMax           float64 `json:"p95_razao_max"`
	MinRequisicoesCanario int     `json:"min_requisicoes_canario"`
	FatorAborto           float64 `json:"fator_aborto"`
}

// Entrada é o arquivo de deploy canário (exemplo/canario.json).
type Entrada struct {
	Servico            string    `json:"servico"`
	VersaoEstavel      string    `json:"versao_estavel"`
	VersaoCanario      string    `json:"versao_canario"`
	EtapasPct          []float64 `json:"etapas_pct"`
	EtapaAtualPct      float64   `json:"etapa_atual_pct"`
	DuracaoMinPorEtapa float64   `json:"duracao_min_por_etapa"`
	RequisicoesPorHora float64   `json:"requisicoes_por_hora"`
	Criterios          Criterios `json:"criterios"`
	Canario            Coorte    `json:"canario"`
	Estavel            Coorte    `json:"estavel"`
}

// Degrau é um passo futuro da rampa, com o tráfego que o canário receberia.
type Degrau struct {
	EtapaPct          float64 `json:"etapa_pct"`
	InicioEmMin       float64 `json:"inicio_em_min"`
	RequisicoesHora   float64 `json:"requisicoes_hora_canario"`
	ErrosHoraEstimado float64 `json:"erros_hora_estimado"`
}

// Relatorio é a decisão da rampa com todas as contas à mostra.
type Relatorio struct {
	Servico           string   `json:"servico"`
	VersaoEstavel     string   `json:"versao_estavel"`
	VersaoCanario     string   `json:"versao_canario"`
	EtapaAtualPct     float64  `json:"etapa_atual_pct"`
	Decisao           string   `json:"decisao"` // promover | pausar | abortar | aguardar
	Motivos           []string `json:"motivos"`
	ErroCanarioPct    float64  `json:"erro_canario_pct"`
	ErroEstavelPct    float64  `json:"erro_estavel_pct"`
	DiferencaPP       float64  `json:"diferenca_pp"`
	RiscoRelativo     float64  `json:"risco_relativo"`
	P95Razao          float64  `json:"p95_razao"`
	Z                 float64  `json:"z"`
	PValor            float64  `json:"p_valor"`
	Significativo     bool     `json:"significativo_5pct"`
	ProximaEtapaPct   *float64 `json:"proxima_etapa_pct"`
	TempoAte100Min    float64  `json:"tempo_ate_100_min"`
	FaltamRequisicoes int      `json:"faltam_requisicoes"`
	Rampa             []Degrau `json:"rampa"`
}

func fmtBR(v float64, casas int) string {
	return strings.Replace(fmt.Sprintf("%.*f", casas, v), ".", ",", 1)
}

// normalizar preenche padrões e ordena as etapas.
func (e *Entrada) normalizar() {
	if e.Servico == "" {
		e.Servico = "serviço"
	}
	if e.VersaoEstavel == "" {
		e.VersaoEstavel = "estável"
	}
	if e.VersaoCanario == "" {
		e.VersaoCanario = "canário"
	}
	if len(e.EtapasPct) == 0 {
		e.EtapasPct = []float64{1, 5, 10, 25, 50, 100}
	}
	sort.Float64s(e.EtapasPct)
	if e.DuracaoMinPorEtapa <= 0 {
		e.DuracaoMinPorEtapa = 20
	}
	c := &e.Criterios
	if c.ErroPctMax <= 0 {
		c.ErroPctMax = 2.5
	}
	if c.DiferencaPPMax <= 0 {
		c.DiferencaPPMax = 0.5
	}
	if c.P95RazaoMax <= 0 {
		c.P95RazaoMax = 1.3
	}
	if c.MinRequisicoesCanario <= 0 {
		c.MinRequisicoesCanario = 2000
	}
	if c.FatorAborto <= 1 {
		c.FatorAborto = 2
	}
}

// testeDuasProporcoes devolve z e p-valor bilateral da diferença de taxas
// de erro entre canário e estável (aproximação normal, só stdlib).
func testeDuasProporcoes(canario, estavel Coorte) (z, p float64) {
	n1, n2 := float64(canario.Requisicoes), float64(estavel.Requisicoes)
	if n1 <= 0 || n2 <= 0 {
		return 0, 1
	}
	p1 := float64(canario.Erros) / n1
	p2 := float64(estavel.Erros) / n2
	pool := float64(canario.Erros+estavel.Erros) / (n1 + n2)
	se := math.Sqrt(pool * (1 - pool) * (1/n1 + 1/n2))
	if se == 0 {
		return 0, 1
	}
	z = (p1 - p2) / se
	// p bilateral = 2 * (1 - Φ(|z|)), Φ via erf.
	p = 2 * (1 - 0.5*(1+math.Erf(math.Abs(z)/math.Sqrt2)))
	if p < 0 {
		p = 0
	}
	return z, p
}

// Avaliar decide a rampa: aguardar (amostra pequena), abortar (canário
// tóxico), pausar (critério estourado) ou promover ao próximo degrau.
func Avaliar(entrada Entrada) Relatorio {
	e := entrada
	e.normalizar()
	c := e.Criterios
	erroCan := e.Canario.ErroPct()
	erroEst := e.Estavel.ErroPct()
	diff := erroCan - erroEst
	risco := 0.0
	if erroEst > 0 {
		risco = erroCan / erroEst
	}
	p95Razao := 0.0
	if e.Estavel.P95Ms > 0 {
		p95Razao = e.Canario.P95Ms / e.Estavel.P95Ms
	}
	z, p := testeDuasProporcoes(e.Canario, e.Estavel)

	r := Relatorio{
		Servico: e.Servico, VersaoEstavel: e.VersaoEstavel, VersaoCanario: e.VersaoCanario,
		EtapaAtualPct: e.EtapaAtualPct, ErroCanarioPct: erroCan, ErroEstavelPct: erroEst,
		DiferencaPP: diff, RiscoRelativo: risco, P95Razao: p95Razao,
		Z: z, PValor: p, Significativo: p < 0.05,
	}

	// Próximos degraus acima da etapa atual.
	var futuros []float64
	for _, etapa := range e.EtapasPct {
		if etapa > e.EtapaAtualPct {
			futuros = append(futuros, etapa)
		}
	}
	if len(futuros) > 0 {
		prox := futuros[0]
		r.ProximaEtapaPct = &prox
	}
	r.TempoAte100Min = e.DuracaoMinPorEtapa * float64(len(futuros))
	for i, etapa := range futuros {
		reqHora := e.RequisicoesPorHora * etapa / 100
		r.Rampa = append(r.Rampa, Degrau{
			EtapaPct: etapa, InicioEmMin: e.DuracaoMinPorEtapa * float64(i),
			RequisicoesHora: reqHora, ErrosHoraEstimado: reqHora * erroCan / 100,
		})
	}
	if r.Rampa == nil {
		r.Rampa = []Degrau{}
	}

	switch {
	case e.Canario.Requisicoes < c.MinRequisicoesCanario:
		r.Decisao = "aguardar"
		r.FaltamRequisicoes = c.MinRequisicoesCanario - e.Canario.Requisicoes
		r.Motivos = []string{fmt.Sprintf(
			"amostra pequena: %d requisições no canário, mínimo de %d para decidir (faltam %d) — o canário ainda não cantou o bastante",
			e.Canario.Requisicoes, c.MinRequisicoesCanario, r.FaltamRequisicoes)}
	case erroCan >= c.ErroPctMax*c.FatorAborto || diff >= c.DiferencaPPMax*4:
		r.Decisao = "abortar"
		r.Motivos = []string{fmt.Sprintf(
			"canário tóxico: erro de %s%% (limite %s%%, aborto em %s%%) e diferença de %s pp sobre o estável — voltar a 0%% já",
			fmtBR(erroCan, 2), fmtBR(c.ErroPctMax, 2), fmtBR(c.ErroPctMax*c.FatorAborto, 2), fmtBR(diff, 2))}
	default:
		var falhas []string
		if erroCan > c.ErroPctMax {
			falhas = append(falhas, fmt.Sprintf("erro do canário %s%% acima do teto de %s%%",
				fmtBR(erroCan, 2), fmtBR(c.ErroPctMax, 2)))
		}
		if diff > c.DiferencaPPMax {
			falhas = append(falhas, fmt.Sprintf("diferença de %s pp sobre o estável acima do máximo de %s pp",
				fmtBR(diff, 2), fmtBR(c.DiferencaPPMax, 2)))
		}
		if p95Razao > c.P95RazaoMax {
			falhas = append(falhas, fmt.Sprintf("p95 do canário %s× o do estável, acima de %s×",
				fmtBR(p95Razao, 2), fmtBR(c.P95RazaoMax, 2)))
		}
		if len(falhas) > 0 {
			r.Decisao = "pausar"
			r.Motivos = append(falhas, fmt.Sprintf(
				"segurar a rampa em %s%% e investigar antes de expor mais tráfego", fmtBR(e.EtapaAtualPct, 0)))
		} else if len(futuros) == 0 {
			r.Decisao = "promover"
			r.Motivos = []string{"canário já está em 100% e saudável: a versão nova vira a estável"}
		} else {
			r.Decisao = "promover"
			r.Motivos = []string{fmt.Sprintf(
				"todos os critérios dentro do limite: subir de %s%% para %s%% e observar %s min",
				fmtBR(e.EtapaAtualPct, 0), fmtBR(futuros[0], 0), fmtBR(e.DuracaoMinPorEtapa, 0))}
		}
	}
	return r
}

// ResumoTexto é o relatório legível da CLI.
func (r Relatorio) ResumoTexto() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Canário %s %s (estável %s) em %s%% do tráfego: decisão %s\n",
		r.Servico, r.VersaoCanario, r.VersaoEstavel, fmtBR(r.EtapaAtualPct, 0),
		strings.ToUpper(r.Decisao))
	for _, m := range r.Motivos {
		fmt.Fprintf(&b, "  · %s\n", m)
	}
	fmt.Fprintf(&b, "Erro: canário %s%% × estável %s%% (diferença %s pp, risco relativo %s×)\n",
		fmtBR(r.ErroCanarioPct, 2), fmtBR(r.ErroEstavelPct, 2), fmtBR(r.DiferencaPP, 2), fmtBR(r.RiscoRelativo, 2))
	fmt.Fprintf(&b, "p95: canário %s× o estável\n", fmtBR(r.P95Razao, 2))
	sig := "não significativo a 5%"
	if r.Significativo {
		sig = "significativo a 5%"
	}
	fmt.Fprintf(&b, "Teste de duas proporções: z=%s, p=%s (%s)\n", fmtBR(r.Z, 2), fmtBR(r.PValor, 4), sig)
	if r.FaltamRequisicoes > 0 {
		fmt.Fprintf(&b, "Faltam %d requisições no canário para decidir\n", r.FaltamRequisicoes)
	}
	if len(r.Rampa) > 0 {
		fmt.Fprintf(&b, "Rampa restante (%s min até 100%% se promover em cada degrau):\n", fmtBR(r.TempoAte100Min, 0))
		for _, d := range r.Rampa {
			fmt.Fprintf(&b, "  %s%% em +%s min · %.0f requisições/h no canário · ~%s erros/h no ritmo atual\n",
				fmtBR(d.EtapaPct, 0), fmtBR(d.InicioEmMin, 0), d.RequisicoesHora, fmtBR(d.ErrosHoraEstimado, 1))
		}
	}
	return b.String()
}
