<p align="center"><img src="assets/demo.gif" alt="ARA 1828 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1828 logo" width="120"></p>

# ARA 1828 — Planificador de Día de Playa

**Transporte, sombra, agua y protector solar — el día de playa planificado antes de la arena.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1828/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1828 planifica un día de playa de principio a fin: compara coche, autobús y bicicleta para llegar, pone precio a la sombra de las sombrillas para el grupo y calcula agua, reaplicaciones de protector y la curva horaria de UV entre llegada y salida.

- Interfaz de orilla con sombrillas y arco del sol tocable
- Curva horaria de UV, sombra, agua y plan de protector solar
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión

## Interfaz

![ARA 1828](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1828 demo
./bin/ara1828 plan exemplo/beach.json
./bin/ara1828 grafico assets/grafico.svg
./bin/ara1828 serve   # http://127.0.0.1:18280
make check
```

## Demo determinista

```text
ARA 1828 — Beach Trip Planner (demo, 2026-12-18)
3 people · 24 km by car · 10h-16h · peak UV 8
total 53.40 · travel 32 min · beach 6 h · water 9.0 L · umbrellas 1
```

## Entrada de ejemplo

Mira [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1828","porta":18280}` |
| GET | `/api/demo` | Resultado de la demo determinista |
| POST | `/api/plan` | Calcular desde JSON |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Las cifras de UV, marea y tiempo aquí son un modelo simple de planificación a partir de lo que introduces — las condiciones reales cambian rápido. Esto **no** sustituye las orientaciones oficiales de tiempo, marea y socorristas; revisa banderas y previsiones en la playa y protege tu piel.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
