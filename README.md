[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1040 demo](assets/demo.gif)

# ARA 1040 — Wind Energy Monitor

<img src="assets/logo.svg" width="96" alt="ARA 1040 logo">

**Watch the ridge: every turbine's power, wind and alerts — locally, privately, in three languages.**

ARA 1040 follows wind-farm indicators and alerts from readings you supply. It
applies the classic turbine power curve (cut-in → cubic growth → rated →
protective cut-out), flags high wind, offline and maintenance turbines,
elevated vibration and temperature, and summarises the fleet: power,
capacity factor, availability, average/max wind and a 24 h energy estimate if
conditions stayed constant.

![Dashboard](assets/print.png)

## What it does

- **Power curve per turbine** — zero below cut-in, cubic growth to rated
  power, flat at rated, zero at/above cut-out; offline/maintenance produce 0.
- **Alerts, most severe first** — cut-out shutdown, high wind (≥ 20 m/s),
  vibration (≥ 4.5 / ≥ 7.1 mm/s), temperature (≥ 75 / ≥ 90 °C), offline,
  maintenance, below cut-in.
- **Fleet summary** — installed kW, current MW, capacity factor,
  availability, generating count, average/max wind, 24 h energy if constant.
- **Interactive dashboard** — a dark cyan wind-farm ridge with spinning
  turbines; click a turbine, drag its wind slider (try past 25 m/s for the
  cut-out shutdown), switch its status, or apply one wind to the whole fleet.
  Everything is recalculated by the local API.
- **Trilingual** — full interface in English (default), Portuguese and
  Spanish, with a visible EN/PT/ES selector saved in `localStorage`.

## Demo (deterministic, fictional data, reference date 2026-12-17)

```console
$ ./bin/ara1040 demo
ARA 1040 — Wind farm summary (reference date 2026-12-17, fictional data)
Fleet power: 8.84 MW / 21000 kW installed · capacity factor 42.1% · availability 75.0% · avg wind 12.79 m/s
  T01 Serra Alta 01   11.4 m/s    2565.3 kW  generating     online
  T02 Serra Alta 02   12.8 m/s    3000.0 kW  rated          online
  T05 Serra Alta 05   26.1 m/s       0.0 kW  cut_out        online
  ...
Alerts: 1 critical / 3 warning / 2 info
  [critical] T05 shut down: wind 26.1 m/s at/above cut-out 25.0 m/s
```

![Power curve and fleet chart](assets/grafico.svg)

## Run it

Requires Go 1.22+ (standard library only, zero dependencies).

```bash
./bin/ara1040 demo                                  # offline demo fleet
./bin/ara1040 demo --lang pt                        # demo in Portuguese (en|pt|es)
./bin/ara1040 monitor exemplo/parque-exemplo.json   # analyse your fleet JSON
./bin/ara1040 grafico assets/grafico.svg            # regenerate the chart
./bin/ara1040 serve                                 # http://127.0.0.1:10400
./bin/ara1040 --version
make check                                          # vet + tests + chart diff + demo
```

Input JSON: `{"turbines":[{"id":"T01","name":"Serra Alta 01","rated_kw":3000,
"cut_in_ms":3,"rated_ms":12,"cut_out_ms":25,"wind_ms":11.4,"status":"online",
"vibration_mm_s":2.1,"temp_c":58}]}` — status is `online`, `offline` or
`maintenance`. See `exemplo/parque-exemplo.json`.

## API (local only, 127.0.0.1:10400)

- `GET /api/health` → `{"ok":true,"agente":"ara1040","porta":10400}`
- `GET /api/demo` → fleet summary of the demo fleet
- `POST /api/monitor` → body as above; returns per-turbine power/state/alerts
  plus the fleet summary

## Tests

`make test` runs `go vet` and the Go test suite: power-curve regions,
non-online turbines, every alert code and severity ordering, fleet summary
math, input validation, deterministic chart, CLI languages, API/page shape,
and trilingual coverage (EN/PT/ES dictionaries with identical keys, selector
and `localStorage`, and the three READMEs linked to each other).

## Privacy

Local and private by design: binds only to `127.0.0.1`, no external network,
no CDN, no telemetry, no accounts. Your readings never leave your machine.

## Honest limits

ARA 1040 is a local indicator and alert helper over readings you supply, using
a simplified textbook power curve. **It does not replace a SCADA system, a
grid operator, an environmental agency or a qualified technician**, it never
controls a real turbine, and its numbers are estimates — real output depends
on air density, turbulence, wakes, derating and the manufacturer's actual
curve.

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
