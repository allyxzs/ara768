package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha a rampa da demo (degraus da mina) e o erro por coorte,
// de forma determinística.
func GraficoSVG() string {
	e := EntradaDemo()
	r := RelatorioDemo()
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="760" height="420" viewBox="0 0 760 420">` + "\n")
	b.WriteString(`<rect width="760" height="420" fill="#241a12"/>` + "\n")
	fmt.Fprintf(&b, `<text x="28" y="36" font-family="Georgia,serif" font-size="20" fill="#f2e3c2">ARA 768 — a rampa do canário %s %s (demo)</text>`+"\n",
		r.Servico, r.VersaoCanario)
	fmt.Fprintf(&b, `<text x="28" y="58" font-family="Georgia,serif" font-size="13" fill="#c9b18a">decisão %s em %s%% · erro canário %s%% × estável %s%% · z=%s</text>`+"\n",
		r.Decisao, fmtBR(r.EtapaAtualPct, 0), fmtBR(r.ErroCanarioPct, 2), fmtBR(r.ErroEstavelPct, 2), fmtBR(r.Z, 2))
	// Degraus da rampa: cada etapa é um nível da mina, mais fundo = mais tráfego.
	x, y := 48.0, 330.0
	largura := 640.0 / float64(len(e.EtapasPct))
	for i, etapa := range e.EtapasPct {
		altura := 26 + etapa*1.9
		cor := "#5a4632"
		if etapa == e.EtapaAtualPct {
			cor = "#e0a81f"
		} else if etapa < e.EtapaAtualPct {
			cor = "#7a6238"
		}
		dx := x + float64(i)*largura
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" stroke="#17100a" stroke-width="2"/>`+"\n",
			dx, y-altura, largura-8, altura, cor)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-family="monospace" font-size="14" fill="#f2e3c2" text-anchor="middle">%s%%</text>`+"\n",
			dx+(largura-8)/2, y-altura-8, fmtBR(etapa, 0))
		if etapa == e.EtapaAtualPct {
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-family="Georgia,serif" font-size="13" font-weight="bold" fill="#e0a81f" text-anchor="middle">o canário está aqui</text>`+"\n",
				dx+(largura-8)/2, y-altura-30)
		}
	}
	// Barras de erro por coorte (canto superior direito, placa de madeira).
	maxErro := r.ErroCanarioPct
	if r.ErroEstavelPct > maxErro {
		maxErro = r.ErroEstavelPct
	}
	if maxErro <= 0 {
		maxErro = 1
	}
	b.WriteString(`<rect x="468" y="76" width="264" height="104" fill="#3a2a1a" stroke="#17100a" stroke-width="2"/>` + "\n")
	b.WriteString(`<text x="484" y="100" font-family="Georgia,serif" font-size="13" fill="#f2e3c2">taxa de erro por coorte</text>` + "\n")
	for i, coorte := range []struct {
		nome string
		erro float64
		cor  string
	}{
		{"canário", r.ErroCanarioPct, "#e0a81f"},
		{"estável", r.ErroEstavelPct, "#8fae6b"},
	} {
		by := 116 + float64(i)*30
		larg := 150 * coorte.erro / maxErro
		fmt.Fprintf(&b, `<text x="484" y="%.0f" font-family="monospace" font-size="12" fill="#c9b18a">%s</text>`+"\n", by+13, coorte.nome)
		fmt.Fprintf(&b, `<rect x="548" y="%.0f" width="%.1f" height="16" fill="%s"/>`+"\n", by, larg, coorte.cor)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.0f" font-family="monospace" font-size="12" fill="#f2e3c2">%s%%</text>`+"\n",
			554+larg, by+13, fmtBR(coorte.erro, 2))
	}
	b.WriteString(`<text x="28" y="392" font-family="Georgia,serif" font-size="12" fill="#c9b18a">degraus = etapas da rampa (% do tráfego) · gráfico determinístico gerado pelo ara768</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
