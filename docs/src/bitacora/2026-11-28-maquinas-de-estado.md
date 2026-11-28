# 28 nov 2026 · Máquinas de estado

**Sesión:** 0.3.2 · **Área:** docs, infra

## Qué se hizo

- **`conceptos/estados.md`:** una máquina de estados por entidad (orden, artículo, comanda, cuenta, pago, entrega y
  turno), con diagrama Mermaid, tabla de transiciones (quién la hace, si pide PIN del administrador, evento y casos
  que la justifican), la proyección de la orden hacia el cliente, una tabla que recorre los 35 casos contra las
  transiciones, las contradicciones entre casos (X1 a X5), los huecos (H1 a H7) y las decisiones (D1 a D5). La aceptación
  del pedido en línea es el tramo inicial de la orden.
- **«Retrasado» es una condición, no un estado.** Junto con «sin atender», «retenida por pago», «por cobrar» y otras, se
  calcula del estado, el reloj o el dinero y no se guarda. Propuesta para `@umami/ui` y los bocetos (cinco estados más
  un `LateBadge`; «Pidió la cuenta» con color propio): no se aplicó, va a P-037.
- **P-023 cerrado:** las siete situaciones de `ux/referentes.md` pasaron a reglas (reloj por comanda en 0, «agregado»,
  cancelado distinto de retrasado, plato fuerte retenido, umbrales de fábrica por estación, tinta por estado, pago
  dividido cancelado) y a cuatro casos nuevos en borrador: CU-036 retrasos, CU-037 plato fuerte retenido, CU-038
  cancelar un pago de una cuenta dividida y CU-039 entrega que no se pudo hacer.
- **ADR-0021 (diagramas Mermaid):** `mdbook-mermaid` 0.17.1 (trae Mermaid 11.6.0). `docs/book.toml`, los dos
  JavaScript de terceros en `docs/`, `.prettierignore`, fila en ADR-0017, guía de instalación con las sumas SHA-256 y un
  paso nuevo en el CI que descarga el binario de Linux y comprueba su suma.
- **Ajustes a casos validados (de nombres y aclaraciones):** CU-001, CU-003, CU-004, CU-006, CU-008, CU-016, CU-018,
  CU-024, CU-027 y CU-030 (estados con nombres definitivos, cuenta nueva al agregar algo a una cuenta pagada, envío fuera
  de la cuenta, fórmula del efectivo sin contar dos veces el del repartidor, entrega fallida) y la regla de precio en
  `operacion.md`.
- **`/revisar`** encontró 7 importantes y 5 menores (ninguno bloqueante). Se corrigieron 11. El 12 (que el CI no probaba
  el paso nuevo si solo cambiaba `ci.yml`) no hacía falta: el CI ya revisa todo cuando cambia un workflow.

## Decisiones

- **Mermaid** para los diagramas (decisión de Benjamín, con su ADR).
- **Aceptación del pedido como tramo de la orden**, no como máquina aparte.
- **Una entrega fallida que no se reintenta la anula solo el administrador**, como pérdida del negocio (D5).
- **El envío no entra a la cuenta del restaurante:** el total de la orden es consumo + envío, y la cuenta es el consumo.
- **Una orden cerrada no acepta artículos:** lo que pidan después es una orden nueva; si la cuenta ya se pagó con la
  orden abierta, se abre una cuenta nueva sin autorización.
- Los umbrales de retraso de fábrica (frío 20 min, caliente 20, barra 10) son **propuestas mías**, no de la
  entrevista (P-038).

## Verificación

- `mdbook build docs` sin errores, con `mdbook-mermaid` 0.17.1 en el `PATH` (avisa que fue compilado contra mdBook 0.5.0
  y corre en 0.5.4; sin efecto, anotado en ADR-0021).
- Los 7 diagramas se interpretan con el Mermaid del libro (comprobado con jsdom; el verificador también detecta
  diagramas inválidos). No se revisó cómo se dibujan en el navegador.
- `prettier --check .` sin diferencias.
- **No verificado:** el paso nuevo del CI (primera ejecución al hacer push) ni `mdbook build` en la terminal de
  Benjamín (falta instalar el binario: P-040).
- No hubo cambios de Go, TypeScript ni contratos.

## Pendientes

P-037, P-038, P-039 y P-040 (nuevos); P-023 (cerrado). P-031 a P-036 siguen abiertos de la sesión anterior.
