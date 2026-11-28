// screens.ts — el registro de pantallas: cada boceto con su rol, tamaño objetivo y las dos notas que pide el sprint
// (qué se ve a un metro y la acción principal única). docs/src/ux/pantallas.md repite estas notas.

import type { ComponentType } from 'react';

import { ProductEditorScreen } from './screens/admin';
import { CounterScreen, PayScreen } from './screens/caja';
import {
  CartScreen,
  CheckoutScreen,
  DishScreen,
  MenuScreen,
  TrackingScreen,
} from './screens/cliente';
import { KitchenScreen } from './screens/cocina';
import { OrderScreen, TablesScreen } from './screens/mesero';

/** Un dispositivo objetivo: nombre y tamaño en píxeles CSS. */
export interface Device {
  name: string;
  width: number;
  height: number;
}

export const PHONE: Device = { name: 'Celular', width: 390, height: 844 };
export const TABLET: Device = { name: 'Tablet horizontal', width: 1024, height: 768 };
export const DESKTOP: Device = { name: 'Computadora', width: 1440, height: 900 };
export const KITCHEN: Device = { name: 'Pantalla de cocina', width: 1920, height: 1080 };

/**
 * Un boceto.
 *
 * Concepto — `ComponentType`: el tipo de «un componente de React» (una función que regresa JSX). Así el registro
 * guarda el componente mismo y la galería lo pinta con `<s.Screen />`.
 */
export interface ScreenSpec {
  id: string;
  role: 'Cliente' | 'Mesero' | 'Cocina' | 'Caja' | 'Administración';
  title: string;
  device: Device;
  /** Lo que se lee a un metro de distancia (o con el celular en la mano, de un vistazo). */
  atAGlance: string;
  /** La ÚNICA acción principal de la pantalla (el botón `primary`). */
  primaryAction: string;
  Screen: ComponentType;
}

export const screens: ScreenSpec[] = [
  {
    id: 'cliente-menu',
    role: 'Cliente',
    title: 'Menú',
    device: PHONE,
    atAGlance:
      'Nombre del restaurante, si está abierto, categorías y el precio «desde» de cada platillo; los agotados se ven pero no se pueden pedir.',
    primaryAction: 'Ver pedido (con cuántos platillos y el total).',
    Screen: MenuScreen,
  },
  {
    id: 'cliente-platillo',
    role: 'Cliente',
    title: 'Platillo con opciones',
    device: PHONE,
    atAGlance:
      'Cada grupo de opciones con su regla («Elige 1», «hasta 2») y lo elegido marcado con palomita; el precio actualizado en el botón.',
    primaryAction: 'Agregar al pedido · $300.00.',
    Screen: DishScreen,
  },
  {
    id: 'cliente-carrito',
    role: 'Cliente',
    title: 'Carrito',
    device: PHONE,
    atAGlance: 'Cada platillo con su detalle, cantidad e importe; el subtotal.',
    primaryAction: 'Continuar · subtotal.',
    Screen: CartScreen,
  },
  {
    id: 'cliente-pago',
    role: 'Cliente',
    title: 'Confirmar pedido (checkout)',
    device: PHONE,
    atAGlance:
      'Recoger o domicilio, datos de contacto, horario, forma de pago y el total con envío; los errores junto al campo, con qué hacer.',
    primaryAction: 'Enviar pedido · total (deshabilitado hasta corregir la dirección).',
    Screen: CheckoutScreen,
  },
  {
    id: 'cliente-seguimiento',
    role: 'Cliente',
    title: 'Seguimiento',
    device: PHONE,
    atAGlance:
      'Folio grande, estado actual con ícono y texto, hora estimada de llegada y lo que falta pagar.',
    primaryAction:
      'Ninguna principal: el pedido ya va; acciones secundarias de WhatsApp y factura.',
    Screen: TrackingScreen,
  },
  {
    id: 'mesero-mesas',
    role: 'Mesero',
    title: 'Mapa de mesas',
    device: TABLET,
    atAGlance:
      'Qué mesa necesita algo: platillos listos (verde, palomita), pidió la cuenta (ámbar), ocupada o libre; personas, minutos y total.',
    primaryAction: 'Abrir mesa.',
    Screen: TablesScreen,
  },
  {
    id: 'mesero-orden',
    role: 'Mesero',
    title: 'Orden de una mesa',
    device: TABLET,
    atAGlance:
      'Lo que ya está en cocina y su estado, y lo que falta enviar, separado por tiempos (entradas, fuertes).',
    primaryAction: 'Enviar fuertes a cocina.',
    Screen: OrderScreen,
  },
  {
    id: 'cocina-comandas',
    role: 'Cocina',
    title: 'Tablero de comandas',
    device: KITCHEN,
    atAGlance:
      'Minutos de cada comanda en grande (los retrasados en ámbar con «Retrasado»), platillos con cantidad, notas en ámbar y lo cancelado tachado con «Cancelado».',
    primaryAction: 'Una por comanda: Empezar, Marcar listo o Entregar.',
    Screen: KitchenScreen,
  },
  {
    id: 'caja-cobro',
    role: 'Caja',
    title: 'Cobro',
    device: DESKTOP,
    atAGlance:
      'El total a cobrar en grande, cuánto falta, y los pagos registrados (pueden ser varios).',
    primaryAction: 'Cobrar e imprimir ticket · total.',
    Screen: PayScreen,
  },
  {
    id: 'caja-mostrador',
    role: 'Caja',
    title: 'Mostrador',
    device: DESKTOP,
    atAGlance:
      'Pedidos en línea por aceptar (arriba, con borde de acento), la orden actual y su total.',
    primaryAction: 'Enviar a cocina y cobrar · total.',
    Screen: CounterScreen,
  },
  {
    id: 'admin-producto',
    role: 'Administración',
    title: 'Editor de producto',
    device: DESKTOP,
    atAGlance:
      'Datos del platillo, grupos de opciones con sus reglas, la tabla de precios por combinación con «Mixto» y dónde se vende.',
    primaryAction: 'Guardar producto.',
    Screen: ProductEditorScreen,
  },
];
