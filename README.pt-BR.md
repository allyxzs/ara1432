<p align="center"><img src="assets/demo.gif" alt="ARA 1432 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1432 logo" width="120"></p>

# ARA 1432 — Interstellar Probe Planner

**A estrada estelar, medida em anos-luz — anos da Terra, anos a bordo e a conta de energia.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1432/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1432 planeja o cruzeiro de uma sonda interestelar a uma fração da velocidade da luz: anos de viagem no referencial da Terra, anos a bordo após a dilatação do tempo (gama), ano de chegada, atraso do sinal de ida e a energia cinética nua para a massa da sonda. Uma tabela de destinos mostra os anos a bordo até as estrelas mais próximas na velocidade escolhida.

- Régua da estrada estelar com marcas em anos-luz e destinos
- Controle de beta de 0,01c a 0,99c com gama relativístico
- Destinos mais próximos (Proxima, Barnard, Wolf 359, Lalande, Sirius, Tau Ceti)
- Gráfico de barras de anos a bordo por destino, gerado pelo código
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + local JSON API, deterministic offline demo

## Interface

![ARA 1432](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go, standard library only)

```bash
./bin/ara1432 demo
./bin/ara1432 plan exemplo/missao.json
./bin/ara1432 grafico assets/grafico.svg
./bin/ara1432 serve   # http://127.0.0.1:14320
make check
```

## Demo determinística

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

## Entrada de exemplo

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1432","porta":14320}` |
| GET | `/api/demo` | resultado da demo determinística |
| POST | `/api/plan` | cálculo principal a partir de JSON |

## Testes

```bash
make check
```

Matemática relativística (gama, dilatação, energia), validação, ordenação de destinos, determinismo da demo/gráfico, HTTP health/demo/plan, dicionários trilíngues com chaves idênticas e os três READMEs se linkando.

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:14320`, sem rede externa, sem CDN, sem telemetria, sem conta. Suas entradas nunca saem desta máquina.

## Limites honestos

Só velocidade de cruzeiro constante: sem fases de aceleração ou desaceleração, sem viabilidade de propulsão, blindagem, impactos de poeira interestelar ou navegação. A energia cinética é o mínimo físico nu, não um orçamento de propulsão. Qualquer sonda interestelar real exige engenharia aeroespacial profissional e tecnologia que ainda não existe.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
