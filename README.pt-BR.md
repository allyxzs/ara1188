<p align="center"><img src="assets/demo.gif" alt="ARA 1188 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1188 logo" width="120"></p>

# ARA 1188 — Apoio de Solidão

**Pequenos balões de apoio, bem quando o momento pesa.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1188/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1188 transforma um check-in rápido (intensidade da solidão, energia, tipo de contato preferido, se há pessoa de confiança e se você se sente seguro(a) agora) em passos pequenos imediatos, ritmo de respiração, mensagem pronta de reconexão e ranking de quem procurar primeiro por proximidade e tempo sem contato. Se você marcar que não se sente seguro(a), ele coloca ajuda urgente em primeiro lugar.

- Interface rosa-choque com balões flutuando e linhas em pílula
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código

## Interface

![ARA 1188](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

No external dependencies. Go, standard library only.

```bash
./bin/ara1188 demo
./bin/ara1188 support exemplo/checkin.json
./bin/ara1188 grafico assets/grafico.svg
./bin/ara1188 serve   # http://127.0.0.1:11880
make check
```

## Demo determinística

```text
ARA 1188 — Loneliness Support (demo, 2026-12-17)
level tender · breathing in 4 hold 4 out 6 x6
steps: [breathe water message_now trusted routine]
- Marina     score  71 · 21 days since contact · message
- Lúcia      score  60 · 34 days since contact · visit
- Rafael     score  49 · 9 days since contact · call
- Tomás      score  23 · 3 days since contact · message
Note: gentle self-support, not therapy or a crisis service; if unsafe, seek local emergency/crisis line or a trusted person now.
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1188","porta":11880}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/support` | plano de apoio a partir do check-in JSON |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1:11880`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Limites honestos: autoapoio gentil, não é terapia, diagnóstico nem serviço de crise. Se você pode se machucar ou se sente inseguro(a), procure imediatamente emergência local, uma linha de crise do seu país ou uma pessoa de confiança. Solidão persistente merece cuidado de um profissional de saúde.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
