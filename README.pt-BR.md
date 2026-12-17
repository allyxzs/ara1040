[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demonstração do ARA 1040](assets/demo.gif)

# ARA 1040 — Monitor de Energia Eólica

<img src="assets/logo.svg" width="96" alt="Logo do ARA 1040">

**Olhe a serra: potência, vento e alertas de cada turbina — local, privado, em três idiomas.**

O ARA 1040 acompanha indicadores e alertas de um parque eólico a partir de
leituras que você fornece. Aplica a curva de potência clássica da turbina
(cut-in → crescimento cúbico → nominal → cut-out de proteção), sinaliza vento
alto, turbinas offline e em manutenção, vibração e temperatura elevadas, e
resume a frota: potência, fator de capacidade, disponibilidade, vento
médio/máximo e estimativa de energia em 24 h se as condições ficassem
constantes.

![Painel](assets/print.png)

## O que faz

- **Curva de potência por turbina** — zero abaixo do cut-in, crescimento
  cúbico até a nominal, platô na nominal, zero no/acima do cut-out; offline e
  manutenção produzem 0.
- **Alertas, mais graves primeiro** — parada cut-out, vento alto (≥ 20 m/s),
  vibração (≥ 4,5 / ≥ 7,1 mm/s), temperatura (≥ 75 / ≥ 90 °C), offline,
  manutenção, abaixo do cut-in.
- **Resumo da frota** — kW instalados, MW atuais, fator de capacidade,
  disponibilidade, turbinas gerando, vento médio/máximo, energia em 24 h se
  constante.
- **Painel interativo** — serra eólica escura em ciano com turbinas girando;
  clique numa turbina, arraste o controle de vento dela (passe de 25 m/s para
  ver a parada cut-out), troque o estado, ou aplique um vento a toda a frota.
  Tudo é recalculado pela API local.
- **Trilíngue** — interface completa em inglês (padrão), português e
  espanhol, com seletor EN/PT/ES visível salvo em `localStorage`.

## Demonstração (determinística, dados fictícios, referência 2026-12-17)

```console
$ ./bin/ara1040 demo --lang pt
ARA 1040 — Resumo do parque eólico (data de referência 2026-12-17, dados fictícios)
Potência da frota: 8.84 MW / 21000 kW instalados · fator de capacidade 42.1% · disponibilidade 75.0% · vento médio 12.79 m/s
  T01 Serra Alta 01   11.4 m/s    2565.3 kW  generating     online
  T02 Serra Alta 02   12.8 m/s    3000.0 kW  rated          online
  T05 Serra Alta 05   26.1 m/s       0.0 kW  cut_out        online
  ...
Alertas: 1 critical / 3 warning / 2 info
  [critical] T05 shut down: wind 26.1 m/s at/above cut-out 25.0 m/s
```

![Curva de potência e gráfico da frota](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```bash
./bin/ara1040 demo                                  # frota de demonstração offline
./bin/ara1040 demo --lang pt                        # demo em português (en|pt|es)
./bin/ara1040 monitor exemplo/parque-exemplo.json   # analisa seu JSON de frota
./bin/ara1040 grafico assets/grafico.svg            # regenera o gráfico
./bin/ara1040 serve                                 # http://127.0.0.1:10400
./bin/ara1040 --version
make check                                          # vet + testes + diff do gráfico + demo
```

JSON de entrada: `{"turbines":[{"id":"T01","name":"Serra Alta 01","rated_kw":3000,
"cut_in_ms":3,"rated_ms":12,"cut_out_ms":25,"wind_ms":11.4,"status":"online",
"vibration_mm_s":2.1,"temp_c":58}]}` — status é `online`, `offline` ou
`maintenance`. Veja `exemplo/parque-exemplo.json`.

## API (só local, 127.0.0.1:10400)

- `GET /api/health` → `{"ok":true,"agente":"ara1040","porta":10400}`
- `GET /api/demo` → resumo da frota de demonstração
- `POST /api/monitor` → corpo como acima; devolve potência/estado/alertas por
  turbina e o resumo da frota

## Testes

`make test` roda `go vet` e a suíte Go: regiões da curva de potência,
turbinas não-online, todos os códigos de alerta e ordenação por gravidade,
matemática do resumo, validação de entrada, gráfico determinístico, idiomas
da CLI, formato da API/página e cobertura trilíngue (dicionários EN/PT/ES com
chaves idênticas, seletor e `localStorage`, e os três READMEs linkados).

## Privacidade

Local e privado por desenho: escuta só em `127.0.0.1`, sem rede externa, sem
CDN, sem telemetria, sem contas. Suas leituras nunca saem da sua máquina.

## Limites honestos

O ARA 1040 é um ajudante local de indicadores e alertas sobre leituras que
você fornece, com uma curva de potência simplificada de livro-texto. **Não
substitui um sistema SCADA, o operador da rede, um órgão ambiental ou um
técnico qualificado**, nunca controla uma turbina real, e seus números são
estimativas — a geração real depende de densidade do ar, turbulência,
esteiras, derating e da curva real do fabricante.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
