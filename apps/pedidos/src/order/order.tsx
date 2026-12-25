/**
 * El pedido que el cliente va armando: los platillos que agregó desde la hoja, por sucursal (CU-001 paso 3).
 *
 * Por ahora vive en memoria: se pierde al recargar la página. La 1.4.4 lo guarda en el celular y agrega el carrito
 * (editar, quitar) y el checkout; aquí solo se agrega y se resume (ADR-0029 §7).
 *
 * Cómo funciona: {@link OrderProvider} guarda los platillos con `useState` y los reparte por contexto; cualquier
 * pantalla adentro los lee y agrega con {@link useOrder}. Cada sucursal tiene su propio pedido: pasar a otra sucursal con
 * «También en» no mezcla los platillos de las dos.
 *
 * @packageDocumentation
 */

import { newId } from '@umami/api-client';
import { createContext, useContext, useState, type ReactNode } from 'react';

/** Un platillo del pedido, como se cotiza (`QuoteItem` del contrato) más su nota y su nombre para mostrarlo. */
export interface OrderLine {
  /** Un id propio de la línea (dos ceviches iguales pueden ser dos líneas con notas distintas). */
  readonly id: string;
  readonly productId: string;
  /** El nombre del producto, para decir «Agregaste Ceviche» sin buscarlo en el menú. */
  readonly productName: string;
  readonly variantId: string;
  /** Las respuestas por pregunta: id del grupo → ids de las opciones (repetidas si el grupo lo permite). */
  readonly selections: Readonly<Record<string, readonly string[]>>;
  /** La nota para la cocina, sin espacios en las orillas; vacía si no hay. */
  readonly notes: string;
  readonly quantity: number;
}

/** Lo que se puede hacer con el pedido. */
interface OrderContextValue {
  /** Los platillos del pedido de una sucursal, en el orden en que se agregaron. */
  readonly linesOf: (slug: string) => readonly OrderLine[];
  /** Agrega un platillo al pedido de una sucursal. */
  readonly add: (slug: string, line: Omit<OrderLine, 'id'>) => void;
}

const OrderContext = createContext<OrderContextValue | null>(null);

/** Guarda el pedido de cada sucursal mientras la página está abierta. Va una sola vez, alrededor del router. */
export function OrderProvider({ children }: { children: ReactNode }) {
  // Las líneas por dirección de la sucursal (en minúsculas, como la caché de la página: `storefrontKey`).
  const [lines, setLines] = useState<Readonly<Record<string, readonly OrderLine[]>>>({});
  const value: OrderContextValue = {
    linesOf: (slug) => lines[slug.toLowerCase()] ?? [],
    add: (slug, line) => {
      const key = slug.toLowerCase();
      // Concepto — actualizar con una función: `setLines(prev => …)` recibe el valor más reciente, así dos platillos
      // agregados seguidos no se pisan.
      setLines((prev) => ({ ...prev, [key]: [...(prev[key] ?? []), { ...line, id: newId() }] }));
    },
  };
  return <OrderContext.Provider value={value}>{children}</OrderContext.Provider>;
}

/** El pedido. Solo funciona dentro de {@link OrderProvider}; afuera es un error de programación y lo dice. */
export function useOrder(): OrderContextValue {
  const order = useContext(OrderContext);
  if (order === null) throw new Error('useOrder va dentro de OrderProvider');
  return order;
}
