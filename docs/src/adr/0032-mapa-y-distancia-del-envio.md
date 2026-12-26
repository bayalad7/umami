# ADR-0032: Mapa y distancia del envío

- **Estado:** Aceptado — sesión 1.4.5 (Benjamín aprobó el plan; la elección del mapa sale de la investigación del mismo día)
- **Fecha:** 2026-12-25

## Contexto

El cliente a domicilio tiene que ver cuánto cuesta el envío antes de confirmar (CU-001). Hacen falta dos cosas distintas:
un **mapa** para que marque a dónde se lleva y una **distancia** para buscar en el tarifario de la sucursal (CU-017).

El Machín cobra con el tarifario de su proveedor, sobre la línea recta por un factor de calles (1.3), y Benjamín confirmó
que sigue igual. El repositorio es público y el sistema se va a vender a otros restaurantes: el costo y los términos de
uso tienen que servir también para eso.

## Decisión

1. **Mapa: MapLibre GL JS con los mapas de OpenFreeMap** (datos de OpenStreetMap). Dependencia nueva: `maplibre-gl`, solo en
   `apps/pedidos`. Se descarga cuando el cliente elige domicilio y abre el mapa; quien pasa a recoger no la descarga.
2. **La dirección del estilo del mapa es configuración**, no va escrita en la pantalla: cambiar de proveedor es cambiar una
   URL (`VITE_MAP_STYLE_URL`, que se lee al compilar `apps/pedidos` y es pública).
3. **Distancia: línea recta × factor de calles de la sucursal.** La calcula solo el servidor (`internal/delivery`) y no hay
   motor de rutas. Los casos están en `contracts/examples/delivery/`, que pasan Go y una implementación de referencia con
   otra fórmula.
4. **Sin buscador de direcciones.** El cliente usa su GPS o marca el punto, y escribe su dirección. El marcador está quieto al
   centro y se mueve el mapa, con el dedo o con las flechas del teclado. Si el GPS puede fallar por más de 100 m, se abre el
   mapa para revisarlo (CU-044).
5. **El mapa nunca detiene un pedido.** Sin ubicación, sin mapa, sin tarifario o más lejos que la distancia máxima, el
   pedido se acepta con el envío por confirmar (`null`) y el restaurante lo confirma.
6. **La tarifa de lluvia** se guarda como la hora a la que termina, no como «encendida»: se apaga sola sin un trabajo
   programado. Dura 2 horas de fábrica y solo aplica a entregas del día de operación en curso.
7. **La ubicación se manda en el cuerpo de la petición** (`POST`), para que no quede en direcciones ni registros.

## Alternativas consideradas

Costos con 1 000 y 10 000 pedidos al mes, consultados el 2026-12-25. Suponen, por pedido, 4 aperturas del mapa, 3 rutas,
2 búsquedas y 160 archivos de mapa; no están medidos.

| Opción | 1 000 | 10 000 | A favor | En contra |
|---|---|---|---|---|
| **MapLibre + OpenFreeMap + línea recta (elegida)** | $0 | $0 | Uso comercial permitido, sin llave ni cookies | Sin garantía de servicio; librería pesada |
| MapLibre + mapa propio (PMTiles) | $0 | $0 | No depende de terceros | Hay que actualizar un archivo grande. Es el plan B |
| Leaflet + servidor de OpenStreetMap | $0 | $0 | Librería ligera | Pueden retirar el acceso a un servicio comercial |
| OSRM o Valhalla propios | $0 si cabe en el servidor | Igual | Distancia por calle | Memoria, actualizaciones y precios distintos a los del proveedor |
| Google Maps Platform | $0 | 360 USD + IVA | Rutas, mapa y búsqueda juntos | Obliga a usar su mapa y no encontramos permiso para guardar la distancia |
| Mapbox | 10 USD | 100 USD | Nivel gratis amplio | Amarra a su mapa |
| Stadia | 20 USD | 68 USD | Mapa, búsqueda y rutas | Restringe la caché |
| MapTiler, solo mapa | 30 USD | 195 USD | Compatible con MapLibre | De pago desde el primer pedido |

## Consecuencias

- **Positivas:** no cuesta por pedido, y el precio es el mismo que cobra el proveedor de reparto.
- **Peso medido:** 262 kB de JavaScript y 10 kB de CSS comprimidos, más un *worker* de 506 kB sin comprimir. Solo los baja quien
  abre el mapa. En Chrome, con el mapa real, se vio entre 2.4 y 6 s.
- **Negativas:** necesita WebGL2; sin él, el pedido sigue sin mapa. OpenFreeMap puede interrumpirse sin aviso. Un río o una autopista entre los dos puntos hacen el viaje más
  largo de lo que se cobra: lo corrige quien atiende (CU-033).
- **Privacidad:** el proveedor del mapa ve la dirección IP del cliente y la zona que mira, no su nombre, teléfono ni
  domicilio escrito. Tiene que estar en el aviso de privacidad (P-007).
- **Atribución:** «© OpenStreetMap» tiene que verse siempre en el mapa.
- **Cuándo cambiar:** al mapa propio, si una caída afecta pedidos o antes de vender el sistema (fase 4); a rutas por calle,
  si un proveedor cobra por distancia real o si se corrigen muchos envíos.
- **Para revertirla:** el mapa vive en un solo componente de `apps/pedidos`; la distancia, en una función de Go.

## Fuentes

- OpenFreeMap: [uso](https://openfreemap.org/), [términos](https://openfreemap.org/tos/) y
  [privacidad](https://openfreemap.org/privacy/).
- OpenStreetMap: [política de su servidor de mapas](https://operations.osmfoundation.org/policies/tiles/) y
  [atribución](https://osmfoundation.org/wiki/Licence/Attribution_Guidelines).
- MapLibre: [licencia](https://raw.githubusercontent.com/maplibre/maplibre-gl-js/main/LICENSE.txt).
- Precios: [Google](https://developers.google.com/maps/billing-and-pricing/pricing), [Mapbox](https://www.mapbox.com/pricing),
  [MapTiler](https://www.maptiler.com/cloud/pricing/) y [Stadia](https://stadiamaps.com/pricing/).
- Google: [términos por servicio](https://cloud.google.com/maps-platform/terms/maps-service-terms).
