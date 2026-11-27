# ADR-0016: Código en inglés, documentación en español, mdBook

- **Estado:** Aceptado — sesión 0.1.1
- **Fecha:** 2026-11-27

## Contexto

el-machin y umami usaron identificadores en español (`pedidos`, `cuentas`); cargo-3d usa inglés en el código y
español en la documentación. Las librerías, la generación de código y la ayuda de la comunidad están en inglés; el
negocio, el personal y los clientes hablan español.

## Decisión

- Código, tablas, columnas, rutas de API y nombres de eventos en **inglés**, con un **glosario** obligatorio
  (`docs/src/conceptos/glosario.md`) que fija la traducción de cada término del negocio (orden = `order`,
  cuenta = `check`, comanda = `ticket`…).
- Comentarios, documentación, ADR, bitácora, textos de la interfaz y mensajes al usuario en **español de México**.
- Documentación en **mdBook** dentro de `docs/`, igual que cargo-3d.

## Alternativas consideradas

| Opción | A favor | En contra |
|---|---|---|
| **Código en inglés + glosario (elegida)** | Consistente con librerías y con cargo-3d | Traducir términos del negocio |
| Todo en español (anterior) | Cercano al negocio | Mezcla inevitable con inglés de librerías (`getPedidos`) |

## Consecuencias

- **Positivas:** código uniforme; el glosario evita que «pedido» signifique tres cosas.
- **Negativas:** hay que consultar el glosario al principio.
- **Revertir:** no aplica.
