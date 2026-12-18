<p align="center"><img src="assets/demo.gif" alt="ARA 1828 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1828 logo" width="120"></p>

# ARA 1828 — Planejador de Dia de Praia

**Transporte, sombra, água e protetor solar — o dia de praia planejado antes da areia.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1828/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1828 planeja um dia de praia de ponta a ponta: compara carro, ônibus e bicicleta para chegar, precifica a sombra dos guarda-sóis para o grupo e calcula água, reaplicações de protetor e a curva horária de UV entre chegada e saída.

- Interface de orla com guarda-sóis e arco do sol tocável
- Curva horária de UV, sombra, água e plano de protetor solar
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline

## Interface

![ARA 1828](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1828 demo
./bin/ara1828 plan exemplo/beach.json
./bin/ara1828 grafico assets/grafico.svg
./bin/ara1828 serve   # http://127.0.0.1:18280
make check
```

## Demo determinística

```text
ARA 1828 — Beach Trip Planner (demo, 2026-12-18)
3 people · 24 km by car · 10h-16h · peak UV 8
total 53.40 · travel 32 min · beach 6 h · water 9.0 L · umbrellas 1
```

## Entrada de exemplo

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1828","porta":18280}` |
| GET | `/api/demo` | Resultado da demo determinística |
| POST | `/api/plan` | Calcular a partir de JSON |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Os valores de UV, maré e tempo aqui são um modelo simples de planejamento a partir do que você digita — as condições reais mudam rápido. Isto **não** substitui as orientações oficiais de tempo, maré e salva-vidas; confira bandeiras e previsões na praia e proteja a pele.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
