# Casos del envío a domicilio

Cuánto cuesta llevar un pedido según a dónde va y si está encendida la tarifa de lluvia (CU-017).

| Archivo | Negocio | Qué prueba |
|---|---|---|
| `el-machin.json` | El tarifario real del proveedor, sin distancia máxima | Cada renglón, sus orillas, los kilómetros extra y la lluvia |
| `taqueria.json` | Una taquería ficticia de Tijuana, con reparto hasta 8 km | Otra tabla, otro factor de calles, la distancia máxima y la madrugada |

Los orígenes son puntos inventados con números redondos; ninguno es el domicilio de un negocio ni de un cliente.

## Reglas

1. **Distancia:** línea recta entre el origen y el destino sobre una esfera de 6 371 000 m de radio, redondeada al metro;
   por `street_factor_permille` entre 1 000 (1300 = 1.3), redondeada otra vez al metro. Medio metro sube.
2. **Kilómetros cobrados:** enteros. A partir de medio kilómetro se cobra el siguiente (5 499 m → 5; 5 500 m → 6). Al
   menos uno.
3. **Precio:** el del primer renglón cuyo `up_to_km` alcanza los kilómetros cobrados. Después del último renglón, su precio
   más `extra_km_cents` por cada kilómetro que falte.
4. **Distancia máxima** (`max_km`): si los kilómetros cobrados la pasan, no hay precio (`null`) y el envío queda por
   confirmar. `null` = sin distancia máxima, pero nunca hay precio a más de 200 km: es un punto mal marcado.
5. **Tarifa de lluvia:** aplica mientras `now` es anterior a `rain_until`, y solo a entregas del día de operación en
   curso. Un pedido para otro día paga la normal. Sin tabla de lluvia (`rain: null`), siempre es la normal.

## Formato

Cada archivo trae la zona horaria, `day_start`, el origen, la configuración (`settings`) y tres listas:

- `fees`: metros por calle → kilómetros cobrados y precio con cada tarifa, en centavos;
- `locations`: destino → metros por calle y kilómetros cobrados;
- `rates`: hora, `rain_until` y día de operación de la entrega → tarifa que aplica.

## Quién los pasa

| Implementación | Prueba |
|---|---|
| `verify.mjs` (de referencia) | `pnpm --filter @umami/contracts test` |
| Go (`internal/delivery`) | `internal/delivery/delivery_test.go` |

Las pantallas no calculan el envío: enseñan el que manda el servidor.
