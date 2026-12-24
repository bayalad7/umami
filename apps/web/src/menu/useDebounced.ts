/**
 * `useDebounced`: un valor que cambia medio segundo (o lo que se pida) después de que el original dejó de cambiar.
 *
 * @packageDocumentation
 */

import { useEffect, useState } from 'react';

/**
 * Devuelve `value`, pero solo cuando lleva `ms` milisegundos sin cambiar. El editor lo usa para revisar el producto
 * con el servidor al dejar de escribir, no con cada tecla (P-042).
 *
 * Concepto — `useEffect` con limpieza: el efecto programa un temporizador; si `value` cambia antes de que suene, React
 * corre la función que regresa el efecto (`clearTimeout`) y programa otro. Solo el último llega a cambiar el estado.
 */
export function useDebounced<T>(value: T, ms: number): T {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const timer = setTimeout(() => {
      setDebounced(value);
    }, ms);
    return () => {
      clearTimeout(timer);
    };
  }, [value, ms]);
  return debounced;
}
