/**
 * Un valor por sucursal guardado en el dispositivo, fuera de React. Lo usan el pedido (`store.ts`) y el envío
 * (`sending.ts`).
 *
 * Cómo funciona: guarda en memoria el valor de cada sucursal y lo escribe en `localStorage` con cada cambio; al abrir la
 * página lo lee de ahí. Si la misma página está abierta en dos pestañas, la segunda se entera de los cambios de la
 * primera (evento `storage`) y no escribe encima de ellos.
 *
 * Por qué fuera de React: lo que está en `localStorage` puede cambiar sin que React lo sepa (otra pestaña). Un almacén
 * con `subscribe` y una lectura es justo lo que pide `useSyncExternalStore` (`order.tsx`).
 *
 * @packageDocumentation
 */

/**
 * Un valor de tipo `T` por sucursal.
 *
 * Concepto — genérico `<T>`: el mismo almacén sirve para guardar cosas distintas; quien lo crea dice de qué tipo son y
 * TypeScript revisa que no se mezclen.
 */
export interface PersistedStore<T> {
  /** El valor de una sucursal. Regresa el mismo objeto mientras no cambie. */
  readonly get: (slug: string) => T;
  readonly set: (slug: string, value: T) => void;
  /** Avisa con cada cambio; regresa cómo dejar de avisar. */
  readonly subscribe: (listener: () => void) => () => void;
}

/** Cómo se guarda y se lee un valor. */
export interface PersistedOptions<T> {
  /**
   * Dónde se guarda; `undefined` cuando el navegador no deja (algunos modos privados): el valor vive en memoria y se
   * pierde al recargar, pero la página funciona.
   */
  readonly storage: Storage | undefined;
  /** El nombre con el que se guarda, según la dirección de la sucursal (en minúsculas). */
  readonly keyOf: (slug: string) => string;
  /** Lee el texto guardado (`null` si no hay). Nunca falla: lo que no se entiende es como no tener nada. */
  readonly parse: (text: string | null) => T;
  /** El texto que se guarda; `null` si no hay nada que guardar (entonces se borra). */
  readonly serialize: (value: T) => string | null;
}

/** Crea un almacén guardado en el dispositivo. */
export function createPersistedStore<T>(options: PersistedOptions<T>): PersistedStore<T> {
  const { storage, keyOf, parse, serialize } = options;
  const values = new Map<string, T>();
  // Concepto — `Set`: una colección sin repetidos. Aquí, las funciones a las que hay que avisar.
  const listeners = new Set<() => void>();

  const notify = () => {
    for (const listener of listeners) listener();
  };

  const read = (slug: string): T => {
    try {
      return parse(storage?.getItem(keyOf(slug)) ?? null);
    } catch {
      return parse(null); // El navegador no dejó leer.
    }
  };

  // Otra pestaña cambió algo. `event.key` es `null` si borró todo lo guardado.
  const onStorage = (event: StorageEvent) => {
    let changed = false;
    for (const slug of values.keys()) {
      if (event.key === null || event.key === keyOf(slug)) {
        values.set(slug, read(slug));
        changed = true;
      }
    }
    if (changed) notify();
  };

  return {
    // La dirección va en minúsculas, como la caché de la página: `/La-Ola` y `/la-ola` son la misma sucursal.
    get: (address) => {
      const slug = address.toLowerCase();
      const known = values.get(slug);
      if (known !== undefined) return known;
      const value = read(slug);
      values.set(slug, value);
      return value;
    },
    set: (address, value) => {
      const slug = address.toLowerCase();
      values.set(slug, value);
      try {
        const text = serialize(value);
        if (text === null) storage?.removeItem(keyOf(slug));
        else storage?.setItem(keyOf(slug), text);
      } catch {
        // Sin espacio o sin permiso: el valor sigue en memoria mientras la página esté abierta.
      }
      notify();
    },
    subscribe: (listener) => {
      // Solo se escucha a las otras pestañas mientras alguien mira el valor.
      if (listeners.size === 0) window.addEventListener('storage', onStorage);
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
        if (listeners.size === 0) window.removeEventListener('storage', onStorage);
      };
    },
  };
}

/** Si un valor es un objeto con llaves (y no `null` ni una lista). */
export function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/** Lee un texto JSON guardado; `undefined` si no hay o no es JSON. */
export function parseJson(text: string | null): unknown {
  if (text === null) return undefined;
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}

/**
 * El `localStorage` del navegador, o `undefined` si no se puede usar. Solo leer la propiedad ya lanza un error cuando el
 * cliente bloqueó el almacenamiento, por eso va dentro de `try`.
 */
export function browserStorage(): Storage | undefined {
  try {
    return window.localStorage;
  } catch {
    return undefined;
  }
}
