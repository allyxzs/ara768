# Changelog

## 1.0.0 — 2026-12-16

- Lançamento inicial do ARA 768 · Deploy Canário (família 7xx, Engenharia &
  Qualidade).
- Rampa canário local em Go (só stdlib): etapas de tráfego configuráveis,
  critérios de promoção (teto de erro, diferença máxima sobre o estável em
  pontos percentuais, razão de p95, amostra mínima) e decisão
  promover / pausar / abortar / aguardar.
- Estatística de verdade: teste de duas proporções (z e p-valor bilateral
  via erf) para saber se a diferença de erro entre as coortes é ruído ou
  sinal; risco relativo e rampa restante com requisições/h e erros/h
  estimados por degrau.
- CLI: `demo`, `avaliar [arquivo.json] [--json]` (exit 2 em pausar/abortar),
  `grafico`, `serve`, `--version`, `--help`.
- Interface web-objeto: gaiola de canário pendurada na galeria da mina de
  carvão — lampião, placa da regra, vagonete — em http://127.0.0.1:7680/
  (HTML/CSS/JS inline, sem CDN); o pássaro canta, tosse, dorme ou desmaia
  conforme a decisão.
- API JSON local: `GET /api/health`, `GET /api/demo`, `POST /api/avaliar`.
- `assets/grafico.svg` gerado pelo próprio código, determinístico.
