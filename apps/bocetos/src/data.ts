// data.ts — datos de EJEMPLO para los bocetos. No hay API ni base de datos: todo está escrito aquí.
//
// Reglas (CLAUDE.md, «Datos reales»): el menú de El Machín es público y se puede usar; los nombres, teléfonos,
// domicilios y folios de abajo son INVENTADOS. Los precios son ilustrativos: los reales se calculan en el servidor
// (fase 1) con las reglas de precio, incluida la de «Mixto».

import type { OperationStatus } from '@umami/ui';

/**
 * Colores de marca de un restaurante para la web de pedidos (marca blanca, ux/marca.md).
 *
 * Por qué hay hexadecimales aquí y no tokens: son DATOS del restaurante (en la app real llegarán de su
 * configuración), no estilos de Umami. Los aplica `[data-brand]` en styles.css sobre el acento.
 * Contraste: blanco sobre `action` = 5.5:1 y sobre `actionHover` = 7.5:1 (Design System «El Machín Mariscos»).
 */
export interface RestaurantBrand {
  name: string;
  action: string;
  actionHover: string;
  onAction: string;
  /** Fondo suave para opciones elegidas (con tinta encima, no texto blanco). */
  actionSubtle: string;
}

export const machin: RestaurantBrand = {
  name: 'Mariscos El Machín',
  action: '#C13518',
  actionHover: '#9F2A12',
  onAction: '#FFFFFF',
  actionSubtle: '#FBE7E1',
};

/**
 * Un platillo del menú.
 *
 * Concepto — `interface` para datos: describe la forma de cada objeto; TypeScript avisa si a un platillo le falta un
 * campo o tiene uno con el tipo equivocado.
 */
export interface Dish {
  id: string;
  name: string;
  description: string;
  /** Precio desde, en centavos enteros (ADR-0012). */
  fromCents: number;
  category: string;
  /** Agotado en la sucursal: se muestra pero no se puede pedir. */
  soldOut?: boolean;
}

export const menu: Dish[] = [
  {
    id: 'agua-verde',
    name: 'Aguachile verde',
    description: 'Camarón, pepino, cebolla morada y chile serrano',
    fromCents: 26000,
    category: 'Aguachiles',
  },
  {
    id: 'agua-negro',
    name: 'Aguachile negro',
    description: 'Salsa de chiles tatemados y limón',
    fromCents: 27000,
    category: 'Aguachiles',
  },
  {
    id: 'agua-machin',
    name: 'Aguachile del Machín',
    description: 'La receta de la casa, picor nivel 3',
    fromCents: 29000,
    category: 'Aguachiles',
  },
  {
    id: 'ceviche',
    name: 'Ceviche de pescado',
    description: 'Pescado del día, jitomate y cilantro',
    fromCents: 18000,
    category: 'Ceviches y tostadas',
  },
  {
    id: 'tostada-pulpo',
    name: 'Tostada de pulpo',
    description: 'Pulpo, aguacate y salsa macha',
    fromCents: 9500,
    category: 'Ceviches y tostadas',
    soldOut: true,
  },
  {
    id: 'coctel',
    name: 'Cóctel campechano',
    description: 'Camarón, pulpo, ostión y aguacate',
    fromCents: 21000,
    category: 'Cócteles',
  },
  {
    id: 'michelada',
    name: 'Michelada',
    description: 'Clamato, limón y chamoy',
    fromCents: 8500,
    category: 'Bebidas',
  },
];

/** Un grupo de opciones de un platillo: cuántas se eligen y cuáles hay. */
export interface OptionGroup {
  id: string;
  title: string;
  /** Texto de la regla para el cliente: «Elige 1», «Elige hasta 2». */
  rule: string;
  /** Se elige una opción (`single`) o varias (`multiple`). */
  mode: 'single' | 'multiple';
  options: { id: string; label: string; extraCents?: number }[];
  selected: string[];
}

/** El aguachile verde armado: así se vería con opciones elegidas (la regla «Mixto» sube el precio al elegir 2). */
export const dishOptions: OptionGroup[] = [
  {
    id: 'size',
    title: 'Tamaño',
    rule: 'Elige 1',
    mode: 'single',
    options: [
      { id: 'medio', label: 'Medio kilo' },
      { id: 'kilo', label: 'Kilo', extraCents: 24000 },
    ],
    selected: ['medio'],
  },
  {
    id: 'seafood',
    title: 'Marisco',
    rule: 'Elige hasta 2 · con 2 se cobra precio «Mixto»',
    mode: 'multiple',
    options: [
      { id: 'camaron', label: 'Camarón' },
      { id: 'pulpo', label: 'Pulpo' },
      { id: 'callo', label: 'Callo de hacha' },
    ],
    selected: ['camaron', 'pulpo'],
  },
  {
    id: 'heat',
    title: 'Picor',
    rule: 'Elige 1',
    mode: 'single',
    options: [
      { id: '0', label: 'Sin chile' },
      { id: '1', label: 'Nivel 1' },
      { id: '2', label: 'Nivel 2' },
      { id: '3', label: 'Nivel 3' },
    ],
    selected: ['2'],
  },
];

/** Una línea del carrito o de una orden. */
export interface Line {
  qty: number;
  name: string;
  detail?: string;
  cents: number;
  status?: OperationStatus;
}

export const cart: Line[] = [
  {
    qty: 1,
    name: 'Aguachile verde',
    detail: 'Medio kilo · Mixto (camarón y pulpo) · Nivel 2',
    cents: 30000,
  },
  { qty: 2, name: 'Ceviche de pescado', detail: 'Sin cebolla', cents: 36000 },
  { qty: 2, name: 'Michelada', cents: 17000 },
];

/** Una mesa en el mapa del mesero. */
export interface Table {
  id: string;
  label: string;
  seats: number;
  /** Libre, ocupada (con total y minutos) o con algo listo para entregar. */
  state: 'free' | 'busy' | 'ready' | 'bill';
  guests?: number;
  minutes?: number;
  totalCents?: number;
  /** Minutos de retraso de algún platillo de la mesa: es una condición aparte de su estado, no un estado más. */
  lateMinutes?: number;
}

export const tables: Table[] = [
  { id: 't1', label: '1', seats: 4, state: 'busy', guests: 3, minutes: 24, totalCents: 84500 },
  { id: 't2', label: '2', seats: 2, state: 'free' },
  { id: 't3', label: '3', seats: 4, state: 'ready', guests: 4, minutes: 41, totalCents: 132000 },
  { id: 't4', label: '4', seats: 6, state: 'busy', guests: 5, minutes: 12, totalCents: 56000 },
  { id: 't5', label: '5', seats: 4, state: 'free' },
  { id: 't6', label: '6', seats: 2, state: 'bill', guests: 2, minutes: 58, totalCents: 61000 },
  {
    id: 't7',
    label: '7',
    seats: 8,
    state: 'busy',
    guests: 7,
    minutes: 33,
    totalCents: 215000,
    lateMinutes: 6,
  },
  { id: 't8', label: '8', seats: 4, state: 'free' },
  { id: 'b1', label: 'Barra', seats: 6, state: 'busy', guests: 2, minutes: 8, totalCents: 17000 },
];

/** Una comanda en la pantalla de cocina. */
export interface Ticket {
  id: string;
  title: string;
  channel: string;
  minutes: number;
  /** Minutos que la comanda lleva pasada de su tiempo, si algún platillo está retrasado. */
  lateMinutes?: number;
  /**
   * Los platillos: cada uno con su estado y, aparte, si está retrasado. «Retrasado» es una condición que se suma al
   * estado, no un estado más (conceptos/estados.md).
   */
  items: { qty: number; name: string; note?: string; status: OperationStatus; late?: boolean }[];
}

export const tickets: Ticket[] = [
  {
    id: 'c1',
    title: 'Para llevar #128',
    channel: 'WhatsApp',
    minutes: 18,
    lateMinutes: 8,
    items: [
      { qty: 2, name: 'Camarones a la diabla', status: 'preparing', late: true },
      { qty: 1, name: 'Arroz blanco', status: 'pending', late: true },
    ],
  },
  {
    id: 'c2',
    title: 'Mesa 4',
    channel: 'Sala',
    minutes: 9,
    items: [
      { qty: 1, name: 'Aguachile verde', note: 'Mixto · Nivel 2', status: 'preparing' },
      { qty: 1, name: 'Tostada de pulpo', status: 'cancelled' },
      { qty: 2, name: 'Ceviche de pescado', note: 'Sin cebolla', status: 'preparing' },
    ],
  },
  {
    id: 'c3',
    title: 'Domicilio #131',
    channel: 'Rappi',
    minutes: 6,
    items: [{ qty: 1, name: 'Cóctel campechano', note: 'Grande', status: 'ready' }],
  },
  {
    id: 'c4',
    title: 'Mesa 7',
    channel: 'Sala',
    minutes: 2,
    items: [
      { qty: 3, name: 'Aguachile negro', status: 'pending' },
      { qty: 2, name: 'Aguachile del Machín', note: 'Uno sin chile', status: 'pending' },
    ],
  },
  {
    id: 'c5',
    title: 'Mostrador · Ana',
    channel: 'Mostrador',
    minutes: 1,
    items: [{ qty: 1, name: 'Ceviche de pescado', status: 'pending' }],
  },
];

/** Pedidos en línea y de plataformas que esperan en caja. */
export const incoming = [
  {
    id: 'p1',
    folio: '#132',
    channel: 'Web',
    mode: 'Domicilio',
    who: 'Cliente de ejemplo',
    cents: 83000,
    minutes: 1,
  },
  {
    id: 'p2',
    folio: '#133',
    channel: 'Uber Eats',
    mode: 'Recoger',
    who: 'Pedido de plataforma',
    cents: 42000,
    minutes: 3,
  },
];
