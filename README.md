# ARA 768 — Deploy Canário

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo ARA 768">

**Versões novas para poucos, depois para todos — se o canário tossir, ninguém desce mais fundo.**

O ARA 768 comanda a rampa do deploy canário: a versão nova recebe uma fatia do tráfego (1% → 5% → 10% → 25% → 50% → 100%), e a cada degrau ele compara as coortes **canário × estável** contra os seus critérios e decide — **promover**, **pausar**, **abortar** ou **aguardar** mais amostra. Com estatística de verdade (teste de duas proporções) para não confundir ruído com sinal, e tudo rodando local, sem sair da sua máquina.

![print da gaiola na mina](assets/print.png)

## Como a decisão funciona

| Decisão | Quando |
|---|---|
| **aguardar** | amostra do canário abaixo do mínimo de requisições — o pássaro ainda não cantou o bastante (o relatório diz quantas faltam) |
| **abortar** | canário tóxico: erro ≥ `fator_aborto` × o teto, ou diferença ≥ 4× o máximo permitido — voltar a 0% já |
| **pausar** | algum critério estourado: teto de erro do canário, diferença máxima sobre o estável (pontos percentuais) ou razão máxima de p95 |
| **promover** | todos os critérios dentro do limite: sobe ao próximo degrau da rampa |

O relatório traz ainda: taxa de erro das duas coortes, diferença em pp, **risco relativo**, razão de p95, **z e p-valor** do teste de duas proporções (significativo a 5%?) e a **rampa restante** degrau a degrau — quando cada etapa começa, quantas requisições/hora o canário receberia e quantos erros/hora isso significa no ritmo atual.

## Exemplo real (demo)

`./bin/ara768 demo` avalia `exemplo/canario.json`: a busca 5.2.0 está a 10% do tráfego, com o dobro da taxa de erro da estável. O canário tosse — e a rampa para.

```text
ARA 768 · Deploy Canário — descida de demonstração
Canário busca 5.2.0 (estável 5.1.0) em 10% do tráfego: decisão PAUSAR
  · diferença de 0,90 pp sobre o estável acima do máximo de 0,50 pp
  · segurar a rampa em 10% e investigar antes de expor mais tráfego
Erro: canário 1,80% × estável 0,90% (diferença 0,90 pp, risco relativo 2,00×)
p95: canário 1,23× o estável
Teste de duas proporções: z=6,68, p=0,0000 (significativo a 5%)
Rampa restante (60 min até 100% se promover em cada degrau):
  25% em +0 min · 15000 requisições/h no canário · ~270,0 erros/h no ritmo atual
  50% em +20 min · 30000 requisições/h no canário · ~540,0 erros/h no ritmo atual
  100% em +40 min · 60000 requisições/h no canário · ~1080,0 erros/h no ritmo atual
```

Repare: o erro absoluto do canário (1,80%) está abaixo do teto de 2,50% e o p95 está ok — quem segura a rampa é a **diferença** sobre o estável, e o z=6,68 confirma que não é ruído.

![gráfico da rampa do canário](assets/grafico.svg)

## Formato do arquivo de deploy

```json
{"servico": "busca", "versao_estavel": "5.1.0", "versao_canario": "5.2.0",
 "etapas_pct": [1, 5, 10, 25, 50, 100], "etapa_atual_pct": 10,
 "duracao_min_por_etapa": 20, "requisicoes_por_hora": 60000,
 "criterios": {"erro_pct_max": 2.5, "diferenca_pp_max": 0.5, "p95_razao_max": 1.3,
               "min_requisicoes_canario": 2000, "fator_aborto": 2.0},
 "canario": {"requisicoes": 6000, "erros": 108, "p95_ms": 640},
 "estavel": {"requisicoes": 54000, "erros": 486, "p95_ms": 520}}
```

Campos ausentes ganham padrões sensatos (rampa 1/5/10/25/50/100, critérios acima).

## Como rodar (CLI)

Requer Go 1.22+ (só biblioteca padrão). O lançador compila na primeira chamada.

```bash
./bin/ara768 demo                            # descida de demonstração determinística
./bin/ara768 avaliar exemplo/canario.json    # exit 2 se pausar ou abortar
./bin/ara768 avaliar --json meu-deploy.json  # relatório em JSON (CI/scripts)
cat meu-deploy.json | ./bin/ara768 avaliar   # ou pelo stdin
./bin/ara768 grafico assets/grafico.svg      # regenera o gráfico (determinístico)
./bin/ara768 serve                           # interface web local
./bin/ara768 --version
```

## Interface web

`./bin/ara768 serve` abre a **galeria da mina de carvão** em <http://127.0.0.1:7680>: arcos de tora, lampião aceso, placa da regra, vagonete de carvão e a **gaiola do canário** pendurada no centro, balançando. Cole o JSON da rampa no caderno do mineiro e aperte “OUVIR O CANÁRIO” — ele canta (promover), tosse (pausar), dorme (aguardar) ou desmaia de barriga para cima (abortar).

API JSON (só localhost):

- `GET /api/health` → `{"ok":true,"agente":"ara768","nome":"Deploy Canário","porta":7680}`
- `GET /api/demo` → relatório da demo
- `POST /api/avaliar` com o JSON do deploy → relatório completo

## Testes

```bash
make test    # go vet + go test ./... (decisões, estatística, rampa, servidor)
make check   # testes + gráfico byte a byte + demo
```

## Privacidade

Tudo roda localmente: sem rede externa, sem CDN, sem telemetria, sem dependências além da stdlib do Go. O servidor escuta só em `127.0.0.1:7680`. As métricas das suas coortes nunca saem da sua máquina — o ARA 768 decide e mostra as contas; quem move o tráfego é a sua automação de deploy.

## Licença

MIT © 2026 allyxzs. Família ARA 7xx — Engenharia & Qualidade.
