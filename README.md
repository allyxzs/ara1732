# ARA 1732 — Handball Playbook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1732 logo">

> Six metres, nine metres, one brave pivot.

## What it does

Formations, fast breaks and defence — a local playbook for the 40×20 court. It computes: shooting efficiency, defensive solidity, transition threat, ball security — plus an overall score, a recommendation and a menu of plays/notes.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, deterministic)

```console
$ ./bin/ara1732 demo
Handball Playbook
Shooting efficiency: 62%
Defensive solidity: 61
Transition threat: 52
Ball security: 64
Score: 59.8/100
Recommendation: Solid base — feed the pivot to bend the wall
```

## Run it

```console
./bin/ara1732 serve        # http://127.0.0.1:17320
./bin/ara1732 plan exemplo/handball.json
./bin/ara1732 grafico assets/grafico.svg
./bin/ara1732 demo --lang en
make check
```

Local only: the server binds to `127.0.0.1:17320`. No network calls, no telemetry, no dependencies — Go standard library only. The web UI is fully trilingual (EN/PT/ES selector, preference saved in your browser, English by default).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1732","porta":17320}` · `GET /api/demo` · `POST /api/plan` with the example JSON.

## Tests

`make check` runs the test suite (including trilingual UI/README coverage), regenerates the chart and diffs it byte-for-byte, and runs the demo plus the main command on the bundled example.

## Privacy

Everything runs on your machine. Your data never leaves `127.0.0.1`; the only stored preference is the UI language in localStorage.

## Honest limits

Defence: 1 = 6-0 wall, 2 = 5-1, 3 = 3-2-1 aggressive. Heuristics for training talk, not official statistics. Demo data is fictional and fixed (reference date 2026-12-18); scores are transparent heuristics from the inputs you type, not measurements of real athletes or teams.

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
