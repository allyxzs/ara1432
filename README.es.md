<p align="center"><img src="assets/demo.gif" alt="ARA 1432 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1432 logo" width="120"></p>

# ARA 1432 — Interstellar Probe Planner

**El camino estelar, medido en años luz — años terrestres, años a bordo y la factura energética.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1432/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1432 planifica el crucero de una sonda interestelar a una fracción de la velocidad de la luz: años de viaje en el marco terrestre, años a bordo tras la dilatación temporal (gamma), año de llegada, retraso de la señal de ida y la energía cinética desnuda para la masa de la sonda. Una tabla de destinos muestra los años a bordo hasta las estrellas más cercanas a la velocidad elegida.

- Regla del camino estelar con marcas en años luz y destinos
- Control de beta de 0,01c a 0,99c con gamma relativista
- Destinos más cercanos (Próxima, Barnard, Wolf 359, Lalande, Sirius, Tau Ceti)
- Gráfico de barras de años a bordo por destino, generado por el código
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + local JSON API, deterministic offline demo

## Interfaz

![ARA 1432](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo

Sin dependencias externas. Solo biblioteca estándar. (Go, standard library only)

```bash
./bin/ara1432 demo
./bin/ara1432 plan exemplo/missao.json
./bin/ara1432 grafico assets/grafico.svg
./bin/ara1432 serve   # http://127.0.0.1:14320
make check
```

## Demo determinista

```text
ARA 1432 — Interstellar Probe Planner (demo, 2026-12-18)
0.20c to 4.24 ly · 1000 kg · launch 2040
- Proxima Centauri · 4.24 ly   20.8 yr
- Barnard's Star · 5.96 ly     29.2 yr
- Wolf 359 · 7.86 ly           38.5 yr
- Lalande 21185 · 8.31 ly      40.7 yr
- Sirius · 8.66 ly             42.4 yr
- Tau Ceti · 11.91 ly          58.3 yr
earth 21.2 yr · ship 20.8 yr · gamma 1.021 · arrival 2061 · signal delay 4.24 yr · kinetic energy 1853298 TJ
verdict: fast
```

## Entrada de ejemplo

Consulta [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1432","porta":14320}` |
| GET | `/api/demo` | resultado de la demo determinista |
| POST | `/api/plan` | cálculo principal desde JSON |

## Pruebas

```bash
make check
```

Matemática relativista (gamma, dilatación, energía), validación, orden de destinos, determinismo de la demo/gráfico, HTTP health/demo/plan, diccionarios trilingües con claves idénticas y los tres README enlazándose.

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:14320`, sin red externa, sin CDN, sin telemetría, sin cuenta. Tus datos nunca salen de esta máquina.

## Límites honestos

Solo velocidad de crucero constante: sin fases de aceleración o desaceleración, sin viabilidad de propulsión, blindaje, impactos de polvo interestelar ni navegación. La energía cinética es el mínimo físico desnudo, no un presupuesto de propulsión. Cualquier sonda interestelar real exige ingeniería aeroespacial profesional y tecnología que aún no existe.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Consulta [LICENSE](LICENSE).
