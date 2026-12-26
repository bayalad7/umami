// verify.mjs — comprueba los casos del envío a domicilio con una implementación de referencia.
//
// Uso:   node examples/delivery/verify.mjs        (dentro de `pnpm --filter @umami/contracts test`)
// Sale:  0 si todos los casos dan lo esperado; 1 si alguno no.
//
// Por qué así: Go tiene su propia implementación y pasa los mismos casos. Aquí la distancia sale del ángulo entre dos
// vectores y en Go, de la fórmula de haversine: si las dos coinciden al metro, el caso está bien escrito.

import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const here = fileURLToPath(new URL('.', import.meta.url));
const EARTH_RADIUS_M = 6_371_000;
/** Lo más lejos que hay precio aunque el restaurante no tenga distancia máxima (regla 4). */
const FARTHEST_KM = 200;

/** Un punto del mapa como vector de largo 1 desde el centro de la Tierra. */
function vector({ lat, lng }) {
  const [phi, lambda] = [(lat * Math.PI) / 180, (lng * Math.PI) / 180];
  return [Math.cos(phi) * Math.cos(lambda), Math.cos(phi) * Math.sin(lambda), Math.sin(phi)];
}

/** Metros por calle entre dos puntos (regla 1). */
function streetDistance(from, to, factor) {
  const [a, b] = [vector(from), vector(to)];
  const cross = [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]];
  const dot = a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
  const straight = Math.round(EARTH_RADIUS_M * Math.atan2(Math.hypot(...cross), dot));
  return Math.floor((straight * factor + 500) / 1000);
}

/** Kilómetros que se cobran (regla 2). */
const chargedKm = (meters) => Math.max(1, Math.floor((meters + 500) / 1000));

/** El precio de una tabla (reglas 3 y 4). */
function fee(table, maxKm, km) {
  if (km > (maxKm ?? FARTHEST_KM)) return null;
  const band = table.bands.find((b) => km <= b.up_to_km);
  if (band) return band.price_cents;
  const last = table.bands.at(-1);
  return last.price_cents + (km - last.up_to_km) * table.extra_km_cents;
}

/** La tarifa que aplica (regla 5). */
function rate(file, { now, rain_until: until, date }) {
  if (file.settings.rain === null || until === null) return 'normal';
  if (Temporal.Instant.compare(now, until) >= 0) return 'normal';
  // Quitarle al reloj local la hora de inicio del día da el día de operación (estos casos no caen en un cambio de horario).
  const start = Temporal.PlainTime.from(file.day_start);
  const today = Temporal.Instant.from(now)
    .toZonedDateTimeISO(file.timezone)
    .toPlainDateTime()
    .subtract({ hours: start.hour, minutes: start.minute })
    .toPlainDate();
  return today.toString() === date ? 'rain' : 'normal';
}

const failures = [];
let total = 0;
for (const name of ['el-machin', 'taqueria']) {
  const file = JSON.parse(readFileSync(`${here}${name}.json`, 'utf8'));
  const { settings } = file;
  const check = (label, got, want) => {
    total += 1;
    if (got !== want) failures.push(`${name} · ${label}: se esperaba ${want} y salió ${got}`);
  };
  for (const c of file.fees) {
    const km = chargedKm(c.distance_m);
    check(`${c.distance_m} m, km cobrados`, km, c.charged_km);
    check(`${c.distance_m} m, normal`, fee(settings.normal, settings.max_km, km), c.normal_cents);
    check(`${c.distance_m} m, lluvia`, fee(settings.rain, settings.max_km, km), c.rain_cents);
  }
  for (const c of file.locations) {
    const meters = streetDistance(file.origin, c.to, settings.street_factor_permille);
    check(`${c.id}, metros`, meters, c.distance_m);
    check(`${c.id}, km cobrados`, chargedKm(meters), c.charged_km);
  }
  for (const c of file.rates) check(c.id, rate(file, c), c.expected);
}

if (failures.length > 0) {
  console.error('Los casos del envío no cuadran:');
  for (const f of failures) console.error(`  - ${f}`);
  process.exit(1);
}
console.log(`Casos del envío: ${total} comprobaciones en dos negocios, todas dan lo esperado.`);
