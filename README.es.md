<p align="center"><img src="assets/demo.gif" alt="ARA 2004 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2004 logo" width="120"></p>

# ARA 2004 — Panel de Flota de Robots de Almacén

**Tareas de la flota, recarga y tráfico de pasillos en un solo panel: ve el cuello de botella antes de que te vea.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2004/actions/workflows/ci.yml/badge.svg)

## Qué hace

Desde robots, tareas por hora, pasillos, tiempo de viaje, cargadores, batería y congestión estima capacidad, utilización, cola, cargadores necesarios, rendimiento diario y robots ociosos.

- Interfaz única: cuadrícula de pasillos de la flota (dark premium dashboard, accent `#818cf8`)
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interfaz

![ARA 2004](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara2004 demo
./bin/ara2004 board exemplo/entrada.json
./bin/ara2004 grafico assets/grafico.svg
./bin/ara2004 serve   # http://127.0.0.1:20040
make check
```

## Demo determinista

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

## Entrada de ejemplo

See [`exemplo/entrada.json`](exemplo/entrada.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2004","porta":20040}` |
| GET | `/api/demo` | resultado de la demo determinista |
| POST | `/api/board` | ejecuta el análisis con tu JSON |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Se ejecuta solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con preferencia guardada en `localStorage`.

## Límites honestos

Un boceto de capacidad con promedios. Los almacenes reales exigen sistemas de seguridad certificados, reglas de tráfico e ingeniería de diseño profesional; este panel no los sustituye.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
