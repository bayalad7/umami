/**
 * Las variables de `.env` que llegan a la página (`import.meta.env`). Vite solo deja pasar las que empiezan con `VITE_`.
 *
 * Concepto — archivo `.d.ts`: solo tipos, sin código. Aquí se le agrega un campo al tipo que ya trae Vite.
 */
interface ImportMetaEnv {
  /** El estilo del mapa (ADR-0032). Vacía o sin ella: OpenFreeMap. */
  readonly VITE_MAP_STYLE_URL?: string;
}
