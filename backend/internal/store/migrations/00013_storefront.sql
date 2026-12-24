-- La página de pedidos (ADR-0029, sesión 1.4.1): la marca del restaurante (logo y color, de la empresa) y la dirección
-- pública de cada sucursal (slug), con la que la web de pedidos encuentra su página sin saber el id.
--
-- Cómo funciona: la página es pública, así que no hay sesión de la que salga la empresa. La única puerta antes de
-- saberla es open_storefront, que con la dirección devuelve SOLO la empresa y la sucursal (igual que
-- open_branch_company de la 00011). Con ellas, Go declara la empresa y lee la marca, la sucursal y el menú con RLS normal.
--
-- Por qué así: la dirección es única en todo Umami (dos restaurantes no pueden compartir /el-faro), y un índice único
-- lo impone aunque RLS esconda las sucursales de otras empresas: la unicidad la revisa PostgreSQL sobre toda la tabla.
-- Las palabras reservadas (v1, assets, admin…) las revisa Go (internal/storefront): son una lista que cambia con las
-- rutas, y la base no tiene por qué conocerlas.

-- +goose Up

ALTER TABLE companies
  ADD COLUMN logo_url text NULL CHECK (logo_url ~ '^https://[^\s]+$' AND char_length(logo_url) <= 2048),
  ADD COLUMN brand_color text NULL CHECK (brand_color ~ '^#[0-9a-f]{6}$');
COMMENT ON COLUMN companies.logo_url IS
  'Dirección https del logo del restaurante (hasta 2048 caracteres), para la web de pedidos; nula si no tiene y la página muestra solo el nombre. Subir imágenes a Umami llega en la 1.6.1 (P-076). ADR-0029.';
COMMENT ON COLUMN companies.brand_color IS
  'Color del restaurante en hexadecimal y minúsculas (#rrggbb), para la web de pedidos; nulo si no tiene y se usa el acento de Umami. Con poco contraste se usa solo de adorno. ADR-0029.';

ALTER TABLE branches
  ADD COLUMN slug text NULL CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) BETWEEN 3 AND 40);
COMMENT ON COLUMN branches.slug IS
  'Dirección pública de la página de pedidos de la sucursal (/el-machin): de 3 a 40 letras minúsculas sin acentos, números y guiones sueltos; única en todo Umami entre las sucursales no archivadas. Nula si la sucursal no tiene página. ADR-0029.';

-- Única entre las no archivadas: archivar una sucursal libera su dirección.
CREATE UNIQUE INDEX branches_slug_key ON branches (slug) WHERE archived_at IS NULL;
COMMENT ON INDEX branches_slug_key IS
  'Dirección pública única en todo Umami (de cualquier empresa) entre las sucursales no archivadas. ADR-0029.';

-- La función corre como umami_owner y lee branches con la política definer_functions_read de la 00011.
CREATE FUNCTION public.open_storefront(p_slug text)
  RETURNS TABLE (company_id uuid, branch_id uuid)
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
  AS $$ SELECT b.company_id, b.id FROM public.branches b WHERE b.slug = lower(p_slug) AND b.archived_at IS NULL $$;
COMMENT ON FUNCTION public.open_storefront(text) IS
  'Empresa y sucursal de una dirección pública (sin importar mayúsculas), si la sucursal no está archivada; ninguna fila si no. Para la página de pedidos (ADR-0029), que no tiene sesión de la que salga la empresa.';
REVOKE ALL ON FUNCTION public.open_storefront(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.open_storefront(text) TO umami_app;

-- +goose Down
DROP FUNCTION public.open_storefront(text);
DROP INDEX branches_slug_key;
ALTER TABLE branches DROP COLUMN slug;
ALTER TABLE companies DROP COLUMN brand_color, DROP COLUMN logo_url;
