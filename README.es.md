[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![Demostración de ARA 1040](assets/demo.gif)

# ARA 1040 — Monitor de Energía Eólica

<img src="assets/logo.svg" width="96" alt="Logo de ARA 1040">

**Mira la sierra: potencia, viento y alertas de cada turbina — local, privado, en tres idiomas.**

ARA 1040 sigue indicadores y alertas de un parque eólico a partir de lecturas
que tú proporcionas. Aplica la curva de potencia clásica de la turbina
(cut-in → crecimiento cúbico → nominal → cut-out de protección), señala
viento alto, turbinas desconectadas y en mantenimiento, vibración y
temperatura elevadas, y resume la flota: potencia, factor de capacidad,
disponibilidad, viento medio/máximo y estimación de energía en 24 h si las
condiciones se mantuvieran constantes.

![Panel](assets/print.png)

## Qué hace

- **Curva de potencia por turbina** — cero bajo el cut-in, crecimiento cúbico
  hasta la nominal, meseta en la nominal, cero en/sobre el cut-out;
  desconectada y mantenimiento producen 0.
- **Alertas, más graves primero** — parada cut-out, viento alto (≥ 20 m/s),
  vibración (≥ 4,5 / ≥ 7,1 mm/s), temperatura (≥ 75 / ≥ 90 °C),
  desconectada, mantenimiento, bajo el cut-in.
- **Resumen de la flota** — kW instalados, MW actuales, factor de capacidad,
  disponibilidad, turbinas generando, viento medio/máximo, energía en 24 h si
  es constante.
- **Panel interactivo** — sierra eólica oscura en cian con turbinas girando;
  haz clic en una turbina, arrastra su control de viento (pasa de 25 m/s para
  ver la parada cut-out), cambia su estado, o aplica un viento a toda la
  flota. Todo se recalcula con la API local.
- **Trilingüe** — interfaz completa en inglés (predeterminado), portugués y
  español, con selector EN/PT/ES visible guardado en `localStorage`.

## Demostración (determinista, datos ficticios, referencia 2026-12-17)

```console
$ ./bin/ara1040 demo --lang es
ARA 1040 — Resumen del parque eólico (fecha de referencia 2026-12-17, datos ficticios)
Potencia de la flota: 8.84 MW / 21000 kW instalados · factor de capacidad 42.1% · disponibilidad 75.0% · viento medio 12.79 m/s
  T01 Serra Alta 01   11.4 m/s    2565.3 kW  generating     online
  T02 Serra Alta 02   12.8 m/s    3000.0 kW  rated          online
  T05 Serra Alta 05   26.1 m/s       0.0 kW  cut_out        online
  ...
Alertas: 1 critical / 3 warning / 2 info
  [critical] T05 shut down: wind 26.1 m/s at/above cut-out 25.0 m/s
```

![Curva de potencia y gráfico de la flota](assets/grafico.svg)

## Cómo ejecutarlo

Requiere Go 1.22+ (solo biblioteca estándar, cero dependencias).

```bash
./bin/ara1040 demo                                  # flota de demostración sin conexión
./bin/ara1040 demo --lang es                        # demo en español (en|pt|es)
./bin/ara1040 monitor exemplo/parque-exemplo.json   # analiza tu JSON de flota
./bin/ara1040 grafico assets/grafico.svg            # regenera el gráfico
./bin/ara1040 serve                                 # http://127.0.0.1:10400
./bin/ara1040 --version
make check                                          # vet + pruebas + diff del gráfico + demo
```

JSON de entrada: `{"turbines":[{"id":"T01","name":"Serra Alta 01","rated_kw":3000,
"cut_in_ms":3,"rated_ms":12,"cut_out_ms":25,"wind_ms":11.4,"status":"online",
"vibration_mm_s":2.1,"temp_c":58}]}` — el estado es `online`, `offline` o
`maintenance`. Consulta `exemplo/parque-exemplo.json`.

## API (solo local, 127.0.0.1:10400)

- `GET /api/health` → `{"ok":true,"agente":"ara1040","porta":10400}`
- `GET /api/demo` → resumen de la flota de demostración
- `POST /api/monitor` → cuerpo como el anterior; devuelve
  potencia/estado/alertas por turbina y el resumen de la flota

## Pruebas

`make test` ejecuta `go vet` y la suite de Go: regiones de la curva de
potencia, turbinas no conectadas, todos los códigos de alerta y orden por
gravedad, matemática del resumen, validación de entrada, gráfico
determinista, idiomas de la CLI, forma de la API/página y cobertura
trilingüe (diccionarios EN/PT/ES con claves idénticas, selector y
`localStorage`, y los tres README enlazados entre sí).

## Privacidad

Local y privado por diseño: escucha solo en `127.0.0.1`, sin red externa, sin
CDN, sin telemetría, sin cuentas. Tus lecturas nunca salen de tu máquina.

## Límites honestos

ARA 1040 es un ayudante local de indicadores y alertas sobre lecturas que tú
proporcionas, con una curva de potencia simplificada de libro de texto. **No
sustituye un sistema SCADA, al operador de red, a un organismo ambiental ni a
un técnico cualificado**, nunca controla una turbina real, y sus números son
estimaciones: la generación real depende de la densidad del aire, la
turbulencia, las estelas, el derating y la curva real del fabricante.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Consulta [LICENSE](LICENSE).
