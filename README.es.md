# ARA 1732 — Playbook de Balonmano

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1732 logo">

> Seis metros, nueve metros, un pívot valiente.

## Qué hace

Formaciones, contraataques y defensa — un playbook local para la cancha de 40×20. Calcula: eficiencia de lanzamiento, solidez defensiva, amenaza de transición, seguridad del balón — más un índice general, una recomendación y un menú de jugadas/notas.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (sin conexión, determinista)

```console
$ ./bin/ara1732 demo
Playbook de Balonmano
Eficiencia de lanzamiento: 62%
Solidez defensiva: 61
Amenaza de transición: 52
Seguridad del balón: 64
Índice: 59.8/100
Recomendación: Base sólida — alimenta al pívot para doblar el muro
```

## Cómo ejecutarlo

```console
./bin/ara1732 serve        # http://127.0.0.1:17320
./bin/ara1732 plan exemplo/handball.json
./bin/ara1732 grafico assets/grafico.svg
./bin/ara1732 demo --lang es
make check
```

Solo local: el servidor escucha en `127.0.0.1:17320`. Sin llamadas de red, sin telemetría, sin dependencias — solo la biblioteca estándar de Go. La interfaz web es totalmente trilingüe (selector EN/PT/ES, preferencia guardada en el navegador, inglés por defecto).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1732","porta":17320}` · `GET /api/demo` · `POST /api/plan` con el JSON de ejemplo.

## Pruebas

`make check` ejecuta la suite de pruebas (incluida la cobertura trilingüe de UI/README), regenera el gráfico y lo compara byte a byte, y ejecuta la demo más el comando principal con el ejemplo incluido.

## Privacidad

Todo corre en tu máquina. Tus datos nunca salen de `127.0.0.1`; la única preferencia guardada es el idioma de la interfaz en localStorage.

## Límites honestos

Defensa: 1 = 6-0 muro, 2 = 5-1, 3 = 3-2-1 agresiva. Heurísticas para charla de entrenamiento, no estadísticas oficiales. Los datos de la demo son ficticios y fijos (fecha de referencia 2026-12-18); los índices son heurísticas transparentes a partir de los datos que escribes, no mediciones de atletas o equipos reales.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
