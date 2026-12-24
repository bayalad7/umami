// GENERADO por packages/ui/scripts/tokens.mjs a partir de src/styles/tokens.css. NO se edita a mano:
// se cambia tokens.css y se corre `pnpm --filter @umami/ui tokens`. El CI falla si este archivo queda viejo.

/**
 * Tokens de Umami UI como datos de TypeScript, para pantallas que no leen CSS (React Native / Expo, ADR-0009).
 *
 * Cómo funciona: los colores van en hexadecimal sRGB, uno por tema (React Native no entiende OKLCH ni light-dark());
 * las medidas van en píxeles como números (React Native no usa rem).
 *
 * Por qué así: las pantallas web usan tokens.css directamente (con Tailwind); este archivo existe solo para quien no
 * puede. Las sombras no están aquí: React Native las describe con otras propiedades y se definirán en el sprint 3.5.
 *
 * Conceptos de TypeScript que aparecen aquí:
 * - `as const`: le dice a TypeScript que estos valores no cambian; así el tipo de `colors.light.ink` es el texto
 *   exacto «#16213A» y no un `string` cualquiera, y los nombres de los tokens se vuelven tipos.
 * - `typeof` y `keyof`: `keyof typeof colors.light` es la unión de todos los nombres de color
 *   ('surface-canvas' | 'ink' | …). Escribir un nombre que no existe es un error al compilar.
 */

/** Los tres temas de Umami UI: claro (caja y administración), oscuro (según el sistema) y cocina (alto contraste). */
export const themeNames = ['light', 'dark', 'kitchen'] as const;

/** Nombre de un tema: 'light' | 'dark' | 'kitchen'. `(typeof themeNames)[number]` = «cualquier elemento del arreglo». */
export type ThemeName = (typeof themeNames)[number];

/** Colores por tema, en hexadecimal. Mismos nombres que en tokens.css, sin el prefijo «--color-». */
export const colors = {
  light: {
    'surface-canvas': '#F5F3F0',
    'surface-raised': '#FEFDFC',
    'surface-sunken': '#EAE7E3',
    'surface-overlay': '#FEFDFC',
    ink: '#16213A',
    'ink-secondary': '#424C5F',
    'ink-muted': '#616877',
    'ink-inverse': '#F5F3F0',
    accent: '#D6336C',
    'on-accent': '#FFFFFF',
    'accent-text': '#C62160',
    'accent-hover': '#BF1F5C',
    'accent-subtle': '#FFE6EA',
    'border-subtle': '#DCD8D3',
    'border-strong': '#808693',
    'border-focus': '#C62160',
    'status-pending': '#6E7789',
    'status-pending-on': '#FFFFFF',
    'status-pending-subtle': '#E7EFFE',
    'status-pending-text': '#5B6375',
    'status-preparing': '#2F77CC',
    'status-preparing-on': '#FFFFFF',
    'status-preparing-subtle': '#E4F0FF',
    'status-preparing-text': '#1762B6',
    'status-ready': '#05893E',
    'status-ready-on': '#FFFFFF',
    'status-ready-subtle': '#DCF7E1',
    'status-ready-text': '#007835',
    'status-delivered': '#73777E',
    'status-delivered-on': '#FFFFFF',
    'status-delivered-subtle': '#EAEFF7',
    'status-delivered-text': '#60636A',
    'status-cancelled': '#D24100',
    'status-cancelled-on': '#FFFFFF',
    'error-hover': '#B93200',
    'status-cancelled-subtle': '#FEE9E3',
    'status-cancelled-text': '#AC3400',
    'status-late': '#FCAB05',
    'status-late-on': '#16213A',
    'status-late-subtle': '#FFEBD2',
    'status-late-text': '#865900',
    success: '#05893E',
    'success-on': '#FFFFFF',
    'success-subtle': '#DCF7E1',
    'success-text': '#007835',
    warning: '#FCAB05',
    'warning-on': '#16213A',
    'warning-subtle': '#FFEBD2',
    'warning-text': '#865900',
    error: '#D24100',
    'error-on': '#FFFFFF',
    'error-subtle': '#FEE9E3',
    'error-text': '#AC3400',
    info: '#2F77CC',
    'info-on': '#FFFFFF',
    'info-subtle': '#E4F0FF',
    'info-text': '#1762B6',
    brand: '#16213A',
    'on-brand': '#F5F3F0',
    'brand-stripe': '#16213A',
  },
  dark: {
    'surface-canvas': '#0C1323',
    'surface-raised': '#151E31',
    'surface-sunken': '#060C19',
    'surface-overlay': '#1E273B',
    ink: '#F1EEEA',
    'ink-secondary': '#C0C4CC',
    'ink-muted': '#A0A5AE',
    'ink-inverse': '#0C1323',
    accent: '#FA618E',
    'on-accent': '#060C19',
    'accent-text': '#FE799C',
    'accent-hover': '#FF7DA2',
    'accent-subtle': '#4A1D29',
    'border-subtle': '#2E3545',
    'border-strong': '#6A7281',
    'border-focus': '#FE799C',
    'status-pending': '#9BA5B8',
    'status-pending-on': '#060C19',
    'status-pending-subtle': '#222938',
    'status-pending-text': '#B0B8C7',
    'status-preparing': '#60A7FF',
    'status-preparing-on': '#060C19',
    'status-preparing-subtle': '#172A41',
    'status-preparing-text': '#86BAFE',
    'status-ready': '#53BE70',
    'status-ready-on': '#060C19',
    'status-ready-subtle': '#15301B',
    'status-ready-text': '#7CCD8E',
    'status-delivered': '#A1A5AC',
    'status-delivered-on': '#060C19',
    'status-delivered-subtle': '#26292F',
    'status-delivered-text': '#B4B7BE',
    'status-cancelled': '#FF754A',
    'status-cancelled-on': '#060C19',
    'error-hover': '#FF926E',
    'status-cancelled-subtle': '#3E1F16',
    'status-cancelled-text': '#FF9878',
    'status-late': '#DB9400',
    'status-late-on': '#060C19',
    'status-late-subtle': '#372508',
    'status-late-text': '#EAAA46',
    success: '#53BE70',
    'success-on': '#060C19',
    'success-subtle': '#15301B',
    'success-text': '#7CCD8E',
    warning: '#DB9400',
    'warning-on': '#060C19',
    'warning-subtle': '#372508',
    'warning-text': '#EAAA46',
    error: '#FF754A',
    'error-on': '#060C19',
    'error-subtle': '#3E1F16',
    'error-text': '#FF9878',
    info: '#60A7FF',
    'info-on': '#060C19',
    'info-subtle': '#172A41',
    'info-text': '#86BAFE',
    brand: '#F1EEEA',
    'on-brand': '#0C1323',
    'brand-stripe': '#F1EEEA',
  },
  kitchen: {
    'surface-canvas': '#05070C',
    'surface-raised': '#10141B',
    'surface-sunken': '#020306',
    'surface-overlay': '#191D24',
    ink: '#FCFCFC',
    'ink-secondary': '#C0C4CC',
    'ink-muted': '#A3A8B1',
    'ink-inverse': '#05070C',
    accent: '#FF85A4',
    'on-accent': '#020306',
    'accent-text': '#FF9CB3',
    'accent-hover': '#FF9FB8',
    'accent-subtle': '#411522',
    'border-subtle': '#3A3D44',
    'border-strong': '#777E8D',
    'border-focus': '#FF9CB3',
    'status-pending': '#9BA5B8',
    'status-pending-on': '#020306',
    'status-pending-subtle': '#181F2E',
    'status-pending-text': '#B0B8C7',
    'status-preparing': '#60A7FF',
    'status-preparing-on': '#020306',
    'status-preparing-subtle': '#0E2036',
    'status-preparing-text': '#86BAFE',
    'status-ready': '#53BE70',
    'status-ready-on': '#020306',
    'status-ready-subtle': '#0B2612',
    'status-ready-text': '#7CCD8E',
    'status-delivered': '#A1A5AC',
    'status-delivered-on': '#020306',
    'status-delivered-subtle': '#1C1F25',
    'status-delivered-text': '#B4B7BE',
    'status-cancelled': '#FF754A',
    'status-cancelled-on': '#020306',
    'error-hover': '#FF926E',
    'status-cancelled-subtle': '#33160D',
    'status-cancelled-text': '#FF9878',
    'status-late': '#DB9400',
    'status-late-on': '#020306',
    'status-late-subtle': '#2D1B00',
    'status-late-text': '#EAAA46',
    success: '#53BE70',
    'success-on': '#020306',
    'success-subtle': '#0B2612',
    'success-text': '#7CCD8E',
    warning: '#DB9400',
    'warning-on': '#020306',
    'warning-subtle': '#2D1B00',
    'warning-text': '#EAAA46',
    error: '#FF754A',
    'error-on': '#020306',
    'error-subtle': '#33160D',
    'error-text': '#FF9878',
    info: '#60A7FF',
    'info-on': '#020306',
    'info-subtle': '#0E2036',
    'info-text': '#86BAFE',
    brand: '#FCFCFC',
    'on-brand': '#05070C',
    'brand-stripe': '#FCFCFC',
  },
} as const;

/** Nombre de cualquier token de color (por ejemplo 'ink' o 'status-ready'). */
export type ColorToken = keyof typeof colors.light;

/** Familias tipográficas (nombres para cargar la fuente en cada plataforma). */
export const fontFamily = { sans: 'Atkinson Hyperlegible Next', mono: 'monospace' } as const;

/** Escala de tamaños de letra: tamaño e interlineado en píxeles. */
export const text = {
  xs: {
    fontSize: 12,
    lineHeight: 16,
  },
  sm: {
    fontSize: 14,
    lineHeight: 20,
  },
  base: {
    fontSize: 16,
    lineHeight: 24,
  },
  lg: {
    fontSize: 18,
    lineHeight: 25.6,
  },
  xl: {
    fontSize: 20,
    lineHeight: 28,
  },
  '2xl': {
    fontSize: 24,
    lineHeight: 32,
  },
  '3xl': {
    fontSize: 30,
    lineHeight: 36,
  },
  '4xl': {
    fontSize: 36,
    lineHeight: 40,
  },
  '5xl': {
    fontSize: 48,
    lineHeight: 52,
  },
  '6xl': {
    fontSize: 60,
    lineHeight: 64,
  },
} as const;

/** Pesos de letra. */
export const fontWeight = {
  regular: 400,
  medium: 500,
  semibold: 600,
  bold: 700,
} as const;

/** Espacios en píxeles: `space[4]` = 16. */
export const space = {
  '0': 0,
  '1': 4,
  '2': 8,
  '3': 12,
  '4': 16,
  '5': 20,
  '6': 24,
  '8': 32,
  '10': 40,
  '12': 48,
  '16': 64,
  '20': 80,
  '24': 96,
} as const;

/** Radios en píxeles. */
export const radius = {
  sm: 6,
  md: 10,
  lg: 14,
  xl: 20,
  full: 9999,
} as const;

/** Tamaños táctiles mínimos en píxeles: 48 para el personal, 44 para clientes. */
export const touch = { staff: 48, customer: 44 } as const;
