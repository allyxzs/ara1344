<p align="center"><img src="assets/demo.gif" alt="ARA 1344 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1344 logo" width="120"></p>

# ARA 1344 — Ateliê de Cinema Clássico

**Gênero, era, restrições, orçamento e dias entram — títulos, storyboard, cronograma, adereços e riscos saem, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1344/actions/workflows/ci.yml/badge.svg)

> ARA 1344 · Ateliê de Cinema Clássico — cria projetos inspirados em cinema clássico (família ARA 13xx)

## O que faz

O ARA 1344 é um ateliê local para projetos inspirados em cinema clássico. A partir de um briefing — gênero (noir, faroeste, musical, melodrama, terror, aventura), era (cinema mudo anos 1920, era de ouro 1930–40, Technicolor anos 1950, nouvelle vague anos 1960), restrições criativas (um só ambiente, uma só noite, elenco pequeno, preto e branco, efeitos práticos, sem diálogo, luz natural, câmera na mão), orçamento e dias de filmagem — ele gera deterministicamente:

- 5 ideias de título e uma logline
- Um storyboard de 12–18 planos (tipo de plano, lente, movimento, descrição, duração, dia de filmagem)
- Cronograma de filmagem dia a dia (chamada, planos, locação, foco)
- Lista de adereços e figurino com fonte sugerida e custo estimado
- Divisão do orçamento (elenco, equipe, locações, adereços e figurino, película e pós, reserva) somando exatamente o seu orçamento
- Riscos honestos com mitigações, além de nota de viabilidade (0–100) e veredito

Mesmo briefing, mesmo projeto — determinístico byte a byte, totalmente offline.

- Grade de quadros de storyboard como componente-herói, laranja claro sobre dashboard escuro premium quente
- Interface trilíngue EN (padrão) / PT / ES com preferência salva; o texto gerado também é localizado
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código

## Interface

![ARA 1344](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão do Go.

```bash
./bin/ara1344 demo
./bin/ara1344 demo --lang pt
./bin/ara1344 project exemplo/projeto.json
./bin/ara1344 grafico assets/grafico.svg
./bin/ara1344 serve   # http://127.0.0.1:13440
./bin/ara1344 --version
make check
```

## Demo determinística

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

## Exemplo de entrada

Veja [`exemplo/projeto.json`](exemplo/projeto.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline:

```json
{"genre":"noir","era":"golden","restrictions":["one_room","black_white","small_cast"],"budget":18000,"days":6,"lang":"en"}
```

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1344","porta":13440}` |
| GET | `/api/demo?lang=en\|pt\|es` | projeto demo determinístico |
| POST | `/api/project` | cria a partir de `{"genre","era","restrictions","budget","days","lang"}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

Os testes cobrem determinismo, soma do orçamento, efeito das restrições, validação, saída localizada, a página trilíngue (chaves equivalentes EN/PT/ES, seletor, `localStorage`) e os três READMEs linkados.

## Privacidade

Roda só em `127.0.0.1:13440`, offline, sem telemetria, sem CDN e sem nuvem. Seus briefings nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Isto é um esboço local de planejamento inspirado em cinema clássico, não uma garantia de produção: custos, cronograma e nota de viabilidade são heurísticas ilustrativas, não orçamentos nem autorizações. Trabalhe com roteiros e personagens originais — inspiração **não** é licença para copiar filmes, músicas, roteiros ou imagens protegidas; confira os direitos antes de qualquer uso público ou comercial.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
