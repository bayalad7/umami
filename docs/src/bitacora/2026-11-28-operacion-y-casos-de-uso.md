# 28 nov 2026 · Operación real de El Machín y casos de uso

**Sesión:** 0.3.1 · **Área:** docs

## Qué se hizo

- Entrevista a Benjamín en los 8 bloques del prompt (pedidos, sala y mostrador, cocina y barra, caja, reparto,
  plataformas, facturación y lo que más falla), con preguntas de opción múltiple y una captura de boceto por bloque.
  Cada bloque cerró con un resumen confirmado. Se añadió una ronda sobre administración.
- Como apoyo se leyeron el menú público (`menu-default.json` de `bayalad7/el-machin`, solo en una carpeta temporal) y
  el tarifario de fábrica del código de `api/comun.php`; Benjamín confirmó que el tarifario sigue igual.
- `conceptos/operacion.md` reescrito: mapa por rol con sus casos, operación real de El Machín (cómo se atiende,
  canales, quién atiende, sala, cocina, caja, reparto, facturación), tabla de lo que más falla y reglas transversales.
- **35 casos de uso** en `docs/src/casos/` (8 carpetas): CU-001 a CU-025 son flujos felices por rol y CU-026 a CU-035
  los 10 casos de error más importantes. Redactados con la guía de voz, con índice en `casos/README.md` y entradas en
  `SUMMARY.md`. Sin datos personales de clientes.
- 8 términos nuevos en el glosario (alias del cliente, quién atendió, orden programada, hora estimada, fondo de caja,
  salida de caja, liquidación del repartidor, tarifa de lluvia).
- `/revisar` encontró 4 importantes y 4 menores (ninguno bloqueante); se corrigieron los ocho:
  - el envío «aparte del consumo» estaba como regla confirmada y pasó a «Por verificar» (P-034);
  - se agregó el permiso «Atender pedidos» para que las cuatro personas atiendan a sus clientes con roles fijos;
  - los casos de cocina ya no prometen trabajo en la 1.5 (se decide en P-032);
  - la fórmula del efectivo esperado del corte quedó sin ambigüedad, con las propinas y un ejemplo ($965.00);
  - «Orden programada» en el glosario, la regla del pulpo «solo combinado» en CU-001 y P-035 ampliado.

## Decisiones

- **Operación (de Benjamín):**
  - comer aquí en un espacio provisional con hasta 5 mesas; mostrador ya existe; local formal a corto plazo;
  - las 4 personas que ofrecen por WhatsApp pasan hoy el pedido a un grupo de WhatsApp; con Umami lo reemplaza el
    panel de pedidos y los «grupos» de clientes se reemplazan por alias y «quién atendió»;
  - tres estaciones como meta (frío, caliente, barra); captura desde cualquier dispositivo;
  - cobro solo en efectivo y transferencia (se revisa en el banco); una persona en caja, con fondo y pagos a
    proveedores; propinas libres que se juntan y se reparten;
  - reparto por proveedor externo; en efectivo el repartidor paga el pedido al negocio y cobra pedido + envío; con
    transferencia el negocio le paga el envío; sin distancia máxima; la tarifa de lluvia la pide el proveedor;
  - plataformas con el local nuevo; facturación con autofactura y desde caja; el contador hace la global;
  - roles fijos y **solo el administrador autoriza** lo delicado; el problema que más duele: errores al anotar.
- Los bocetos de cliente, mesero, cocina y caja se quedan como están (validados por Benjamín).
- Los 35 casos pasaron a «Validado con El Machín» con el visto bueno de Benjamín por rol. Después de la validación,
  la revisión cambió algunos (permiso «Atender pedidos», envío como propuesta): quedan anotados en P-034 y P-036.
- Los nombres de estado de los casos son provisionales; la sesión 0.3.2 parte de ellos para `estados.md`.

## Verificación

- `mdbook build docs` sin avisos y `prettier --check` de `docs/src/**/*.md` sin diferencias.
- No hubo cambios de Go, TypeScript ni contratos.

## Pendientes

P-031, P-032, P-033, P-034, P-035 y P-036 (nuevos). P-023 sigue agendado para la 0.3.2.
