-- Dos correcciones de la revisión de la 1.4.3 (pedidos en línea):
--   - quién abrió un día cerrado o cambió su motivo quedaba sin registro: created_by es solo de quien lo cerró primero;
--   - los impuestos copiados en una venta no cambian nunca, así que la API no necesita permiso para modificarlos.
--
-- Va aparte y no dentro de la 00014 y la 00015 porque esas ya se habían aplicado en una base de desarrollo.

-- +goose Up
ALTER TABLE closed_days ADD COLUMN updated_by uuid NULL REFERENCES users (id);
COMMENT ON COLUMN closed_days.updated_by IS 'Quién hizo el último cambio: cerrar el día, cambiar el motivo o volver a abrirlo (users.id); nulo si lo hizo la semilla o el sistema, o si fue antes de la migración 00016.';

REVOKE UPDATE ON order_item_taxes FROM umami_app;

-- +goose Down
GRANT UPDATE ON order_item_taxes TO umami_app;
ALTER TABLE closed_days DROP COLUMN updated_by;
