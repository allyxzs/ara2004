<p align="center"><img src="assets/demo.gif" alt="ARA 2004 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2004 logo" width="120"></p>

# ARA 2004 — Painel de Frota de Robôs de Armazém

**Tarefas da frota, recarga e tráfego de corredores num painel só — veja o gargalo antes que ele veja você.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2004/actions/workflows/ci.yml/badge.svg)

## O que faz

A partir de robôs, tarefas por hora, corredores, tempo de viagem, carregadores, bateria e congestionamento, estima capacidade, utilização, fila, carregadores necessários, vazão diária e robôs ociosos.

- Interface única: grade de corredores da frota (dark premium dashboard, accent `#818cf8`)
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interface

![ARA 2004](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara2004 demo
./bin/ara2004 board exemplo/entrada.json
./bin/ara2004 grafico assets/grafico.svg
./bin/ara2004 serve   # http://127.0.0.1:20040
make check
```

## Demo determinística

```text
ARA 2004 — Warehouse Robot Fleet Board (demo, 2026-12-18)
verdict: smooth
- capacity_hour: 91.83
- utilization_pct: 74.05 %
- queue_min: 2.34 min
- chargers_needed: 2.00
- throughput_day: 1088.00
- idle_robots: 2.38
warnings: none
```

## Entrada de exemplo

See [`exemplo/entrada.json`](exemplo/entrada.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2004","porta":20040}` |
| GET | `/api/demo` | resultado da demo determinística |
| POST | `/api/board` | executa a análise com seu JSON |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com preferência salva em `localStorage`.

## Limites honestos

Um esboço de capacidade com médias. Armazéns reais exigem sistemas de segurança certificados, regras de tráfego e engenharia de layout profissional; este painel não os substitui.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
