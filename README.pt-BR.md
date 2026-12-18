# ARA 1732 — Playbook de Handebol

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1732 logo">

> Seis metros, nove metros, um pivô corajoso.

## O que faz

Formações, contra-ataques e defesa — um playbook local para a quadra de 40×20. Calcula: eficiência de arremesso, solidez defensiva, ameaça de transição, segurança da bola — mais um índice geral, uma recomendação e um cardápio de jogadas/notas.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, determinística)

```console
$ ./bin/ara1732 demo
Playbook de Handebol
Eficiência de arremesso: 62%
Solidez defensiva: 61
Ameaça de transição: 52
Segurança da bola: 64
Índice: 59.8/100
Recomendação: Base sólida — alimente o pivô para entortar a muralha
```

## Como rodar

```console
./bin/ara1732 serve        # http://127.0.0.1:17320
./bin/ara1732 plan exemplo/handball.json
./bin/ara1732 grafico assets/grafico.svg
./bin/ara1732 demo --lang pt
make check
```

Só local: o servidor escuta em `127.0.0.1:17320`. Sem chamadas de rede, sem telemetria, sem dependências — só a biblioteca padrão de Go. A interface web é totalmente trilíngue (seletor EN/PT/ES, preferência salva no navegador, inglês por padrão).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1732","porta":17320}` · `GET /api/demo` · `POST /api/plan` com o JSON de exemplo.

## Testes

`make check` roda a suíte de testes (incluindo cobertura trilíngue de UI/README), regenera o gráfico e compara byte a byte, e executa a demo mais o comando principal no exemplo incluído.

## Privacidade

Tudo roda na sua máquina. Seus dados nunca saem de `127.0.0.1`; a única preferência guardada é o idioma da interface no localStorage.

## Limites honestos

Defesa: 1 = 6-0 muralha, 2 = 5-1, 3 = 3-2-1 agressiva. Heurísticas para conversa de treino, não estatísticas oficiais. Os dados da demo são fictícios e fixos (data de referência 2026-12-18); os índices são heurísticas transparentes a partir dos dados que você digita, não medições de atletas ou times reais.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
