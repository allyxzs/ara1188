<p align="center"><img src="assets/demo.gif" alt="ARA 1188 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1188 logo" width="120"></p>

# ARA 1188 — Apoyo en la Soledad

**Pequeños globos de apoyo, justo cuando el momento pesa.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1188/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1188 convierte un registro rápido (intensidad de soledad, energía, tipo de contacto preferido, si tienes una persona de confianza y te sientes seguro/a ahora) en pasos pequeños inmediatos, un ritmo de respiración, un mensaje de reconexión listo y un ranking de a quién acudir primero según cercanía y tiempo sin contacto. Si marcas que no te sientes seguro/a, pone la ayuda urgente primero.

- Interfaz rosa intenso con globos flotantes y filas en píldora
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo sin conexión determinista, gráfico SVG del propio código

## Interfaz

![ARA 1188](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

No external dependencies. Go, standard library only.

```bash
./bin/ara1188 demo
./bin/ara1188 support exemplo/checkin.json
./bin/ara1188 grafico assets/grafico.svg
./bin/ara1188 serve   # http://127.0.0.1:11880
make check
```

## Demo determinista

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

## Ejemplo de entrada

Consulta [`exemplo/`](exemplo/): datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1188","porta":11880}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/support` | plan de apoyo desde el registro JSON |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1:11880`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Límites honestos: autoapoyo amable, no es terapia, diagnóstico ni servicio de crisis. Si podrías hacerte daño o te sientes inseguro/a, contacta de inmediato con emergencias locales, una línea de crisis de tu país o una persona de confianza. La soledad persistente merece atención de un profesional de salud.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
