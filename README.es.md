<p align="center"><img src="assets/demo.gif" alt="ARA 1344 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1344 logo" width="120"></p>

# ARA 1344 — Taller de Cine Clásico

**Género, era, restricciones, presupuesto y días entran — títulos, storyboard, cronograma, atrezzo y riesgos salen, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1344/actions/workflows/ci.yml/badge.svg)

> ARA 1344 · Ateliê de Cinema Clássico — cria projetos inspirados em cinema clássico (família ARA 13xx)

## Qué hace

ARA 1344 es un taller local para proyectos inspirados en el cine clásico. A partir de un brief — género (noir, wéstern, musical, melodrama, terror, aventura), era (cine mudo años 1920, edad de oro 1930–40, Technicolor años 1950, nueva ola años 1960), restricciones creativas (una sola sala, una sola noche, elenco pequeño, blanco y negro, efectos prácticos, sin diálogo, luz natural, cámara en mano), presupuesto y días de rodaje — genera determinísticamente:

- 5 ideas de título y una logline
- Un storyboard de 12–18 planos (tipo de plano, lente, movimiento, descripción, duración, día de rodaje)
- Cronograma de rodaje día a día (llamada, planos, locación, foco)
- Lista de atrezzo y vestuario con fuente sugerida y coste estimado
- División del presupuesto (elenco, equipo, locaciones, atrezzo y vestuario, película y pos, reserva) que suma exactamente tu presupuesto
- Riesgos honestos con mitigaciones, además de nota de viabilidad (0–100) y veredicto

Mismo brief, mismo proyecto: determinista byte a byte, totalmente sin conexión.

- Cuadrícula de cuadros de storyboard como componente héroe, naranja claro sobre panel oscuro premium cálido
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada; el texto generado también se localiza
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1344](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar de Go.

```bash
./bin/ara1344 demo
./bin/ara1344 demo --lang es
./bin/ara1344 project exemplo/projeto.json
./bin/ara1344 grafico assets/grafico.svg
./bin/ara1344 serve   # http://127.0.0.1:13440
./bin/ara1344 --version
make check
```

## Demo determinista

```text
ARA 1344 — Classic Cinema Atelier (demo, 2026-12-17)
noir · golden · budget 18000.00 · 6 day(s) · 15 shots · ~16.0 min · feasibility 82/100 (ready)
In the golden age (1930s–40s), a stranger with an unsigned letter — shot in 6 day(s) under classic rules.
  title 1: The Midnight Shadow
  title 2: The Silent Alibi
  title 3: The Velvet Neon Rain
  #01 day 1 ESTABLISHING  24mm static          52s  Opening frame: the world before a stranger with an unsigned letter changes it.
  #07 day 3 TRACKING      32mm tracking        74s  The set piece: the genre shows its signature.
  day 1 call 18:00 shots 1, 2, 3 @ detective office interior — establishing + hero introduction
  budget props_costume    4140.00  23.0%
  risk [low] rights: classic inspiration is not a license — original script/characters; check any quoted material
```

## Ejemplo de entrada

Mira [`exemplo/projeto.json`](exemplo/projeto.json): datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión:

```json
{"genre":"noir","era":"golden","restrictions":["one_room","black_white","small_cast"],"budget":18000,"days":6,"lang":"en"}
```

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1344","porta":13440}` |
| GET | `/api/demo?lang=en\|pt\|es` | proyecto demo determinista |
| POST | `/api/project` | crea desde `{"genre","era","restrictions","budget","days","lang"}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

Las pruebas cubren determinismo, suma del presupuesto, efecto de las restricciones, validación, salida localizada, la página trilingüe (claves equivalentes EN/PT/ES, selector, `localStorage`) y los tres README enlazados.

## Privacidad

Funciona solo en `127.0.0.1:13440`, sin conexión, sin telemetría, sin CDN y sin nube. Tus briefs nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Esto es un boceto local de planificación inspirado en el cine clásico, no una garantía de producción: costes, cronograma y nota de viabilidad son heurísticas ilustrativas, no presupuestos ni permisos. Trabaja con guiones y personajes originales: la inspiración **no** es licencia para copiar películas, música, guiones o imágenes protegidas; revisa los derechos antes de cualquier uso público o comercial.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
