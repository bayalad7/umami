// Punto de entrada del bundle del Design System «Umami UI» (scripts/design-system.mjs lo compila).
//
// Cómo funciona: Vite empaqueta este archivo en UN script clásico que asigna `window.UmamiUI`. Las vistas previas
// del Design System lo usan así:
//   const { React, createRoot, Button } = window.UmamiUI;
//   createRoot(raiz).render(React.createElement(Button, null, 'Cobrar'));
//
// Por qué incluye React: React 19 ya no publica la versión «script suelto» (UMD) que el Design System carga por
// omisión desde una CDN; por eso React viaja dentro del bundle y se expone aquí (ADR-0020).

import * as React from 'react';
import { createRoot } from 'react-dom/client';

import './bundle.css';

export { React, createRoot };
export {
  Button,
  IconButton,
  Icon,
  Logo,
  Money,
  StatusBadge,
  LateBadge,
  TextField,
  ChoiceGroup,
  Choice,
  Stepper,
  RepeatChoiceGroup,
  RepeatChoice,
  PinPad,
  Select,
  Switch,
  TextArea,
  MoneyField,
  ConfirmDialog,
  Sheet,
  Card,
  SectionTitle,
  SumRow,
  BottomBar,
  DishTile,
  formatMoney,
  appIcons,
} from '../src';
