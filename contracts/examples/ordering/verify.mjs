// verify.mjs — comprueba los casos de horarios de los pedidos en línea con una implementación de referencia.
//
// Uso:   node examples/ordering/verify.mjs        (dentro de `pnpm --filter @umami/contracts test`)
// Sale:  0 si todos los casos dan lo esperado; 1 si alguno no.
//
// Cómo funciona: calcula las horas de cada caso con las reglas del README y las compara con `expected`, que se escribió
// aparte. Las fechas y zonas horarias son de `Temporal`, que ya trae Node 26: no hace falta una dependencia.
//
// Por qué así: Go tiene su propia implementación y pasa los mismos casos. Dos implementaciones distintas que coinciden
// dicen que el caso está bien escrito; una sola podría repetir su propio error.

import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { isDeepStrictEqual } from 'node:util';

const here = fileURLToPath(new URL('.', import.meta.url));

/** Minutos desde la medianoche de una hora «13:30». */
const minutes = (time) => Number(time.slice(0, 2)) * 60 + Number(time.slice(3));
/** Los minutos (de 0 a 1439) como «13:30». */
const clock = (m) =>
  `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}`;

/** La sucursal: convierte entre días de operación e instantes. */
function branch(timezone, dayStart) {
  const start = minutes(dayStart);
  return {
    /** Cuánto falta desde que empieza el día de operación hasta una hora del reloj, en minutos. */
    offset: (time) => (minutes(time) - start + 1440) % 1440,
    /** El día de operación de un instante. */
    date(instant) {
      const local = instant.toZonedDateTimeISO(timezone);
      const early = local.hour * 60 + local.minute < start;
      return early ? local.toPlainDate().subtract({ days: 1 }) : local.toPlainDate();
    },
    /** El instante de un minuto del día de operación, y si esa hora existe en el reloj. */
    at(date, offset) {
      const wall = date
        .toPlainDateTime()
        .add({ minutes: start + offset })
        .toString();
      // `compatible`: de una hora repetida toma la primera; una que no existe la recorre hacia adelante.
      const zoned = Temporal.PlainDateTime.from(wall).toZonedDateTime(timezone, {
        disambiguation: 'compatible',
      });
      return {
        instant: zoned.toInstant(),
        exists: zoned.toPlainDateTime().equals(Temporal.PlainDateTime.from(wall)),
        local: clock((start + offset) % 1440),
      };
    },
  };
}

const before = (a, b) => Temporal.Instant.compare(a, b) < 0;

/** Lo que se puede pedir en un caso (README, reglas 1 a 9). */
function orderSlots(file, testCase) {
  const settings = { ...file.settings, ...file.case_settings, ...testCase.settings };
  const place = branch(file.timezone, file.day_start);
  const now = Temporal.Instant.from(testCase.now);
  const today = place.date(now);
  const closed = testCase.closed_days ?? [];
  const result = {
    business_date: today.toString(),
    asap_available: false,
    days: [],
    unavailable_days: [],
    instants: {},
  };
  if (testCase.paused) return result;

  const earliest = now.add({ minutes: settings.prep_minutes });
  for (let ahead = 0; ahead <= settings.max_days_ahead; ahead += 1) {
    const date = today.add({ days: ahead });
    // `dayOfWeek` va de 1 (lunes) a 7 (domingo); el contrato, de 0 (domingo) a 6.
    const ranges = settings.hours
      .filter((h) => h.weekday === date.dayOfWeek % 7 && h.service_mode === testCase.service_mode)
      .map((h) => ({ from: place.offset(h.starts_at), to: place.offset(h.ends_at), ...h }))
      .sort((a, b) => a.from - b.from);
    if (ranges.length === 0) continue; // Sin horario ese día: no falta, no lo hay.
    const missing = (reason, availableFrom = null) => {
      result.unavailable_days.push({
        date: date.toString(),
        reason,
        available_from: availableFrom,
      });
    };
    if (closed.includes(date.toString())) {
      missing('closed');
      continue;
    }

    if (ahead === 0) {
      result.asap_available = ranges.some(
        (r) =>
          !before(now, place.at(date, r.from).instant) &&
          !before(place.at(date, r.to).instant, now),
      );
    } else if (settings.cutoff_time !== null) {
      const cutoff = place.at(date.subtract({ days: 1 }), place.offset(settings.cutoff_time));
      if (!before(now, cutoff.instant)) {
        missing('past_cutoff', place.at(date, 0).instant.toString());
        continue;
      }
    }

    const slots = [];
    for (const r of ranges) {
      for (let offset = r.from; offset <= r.to; offset += r.slot_minutes) {
        const slot = place.at(date, offset);
        if (!slot.exists || before(slot.instant, earliest)) continue;
        slots.push(slot.local);
        result.instants[`${date} ${slot.local}`] = slot.instant.toString();
      }
    }
    if (slots.length > 0) result.days.push({ date: date.toString(), slots });
    else missing('no_slots_left');
  }
  return result;
}

const failures = [];
let total = 0;
for (const name of ['el-machin', 'taqueria']) {
  const file = JSON.parse(readFileSync(`${here}${name}.json`, 'utf8'));
  const ids = new Set();
  for (const testCase of file.cases) {
    total += 1;
    if (ids.has(testCase.id)) failures.push(`${name} · ${testCase.id}: el id está repetido`);
    ids.add(testCase.id);
    const { instants, ...got } = orderSlots(file, testCase);
    const { starts_at: startsAt = {}, ...want } = testCase.expected;
    if (!isDeepStrictEqual(got, want))
      failures.push(
        `${name} · ${testCase.id}: se esperaba ${JSON.stringify(want)} y salió ${JSON.stringify(got)}`,
      );
    for (const [slot, instant] of Object.entries(startsAt))
      if (instants[slot] !== instant)
        failures.push(`${name} · ${testCase.id}: ${slot} es ${instants[slot]}, no ${instant}`);
  }
}

if (failures.length > 0) {
  console.error('Los casos de horarios no cuadran:');
  for (const f of failures) console.error(`  - ${f}`);
  process.exit(1);
}
console.log(`Casos de horarios: ${total} en dos negocios, todos dan lo esperado.`);
