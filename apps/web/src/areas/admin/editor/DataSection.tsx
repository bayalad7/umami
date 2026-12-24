/**
 * Los datos del producto en el editor: nombre, descripción, sección, estación, impuestos, foto y si está a la venta.
 *
 * @packageDocumentation
 */

import type { EditorProduct } from '@umami/domain';
import { Card, SectionTitle, Select, Switch, TextArea, TextField } from '@umami/ui';

import type { MenuCategory, TaxProfile } from '../../../menu/api';
import { optionsOf, stationKindLabels } from '../../../menu/labels';

/** Props de {@link DataSection}. */
export interface DataSectionProps {
  readonly doc: EditorProduct;
  readonly onChange: (patch: Partial<EditorProduct>) => void;
  readonly categories: readonly MenuCategory[];
  readonly taxProfiles: readonly TaxProfile[];
  /** Los datos inválidos que respondió el servidor, por JSON Pointer (`/name`…). */
  readonly fieldErrors: ReadonlyMap<string, string>;
}

/**
 * Si una dirección se puede mostrar como foto: `https://` y bien escrita. La revisión de verdad la hace el servidor;
 * esto solo evita pedirle al navegador una imagen de una dirección a medio escribir.
 */
export function isPhotoUrl(url: string | null): url is string {
  return url !== null && url.startsWith('https://') && URL.canParse(url);
}

/** La tarjeta «Datos». */
export function DataSection({
  doc,
  onChange,
  categories,
  taxProfiles,
  fieldErrors,
}: DataSectionProps) {
  const vigentes = categories.filter((c) => c.archived_at === null || c.id === doc.category_id);
  return (
    <Card className="grid gap-3">
      <SectionTitle>Datos</SectionTitle>
      <TextField
        label="Nombre"
        value={doc.name}
        onChange={(name) => {
          onChange({ name });
        }}
        maxLength={120}
        isRequired
        errorMessage={fieldErrors.get('/name')}
      />
      <TextArea
        label="Descripción"
        description="La ve el cliente debajo del nombre. Opcional."
        value={doc.description ?? ''}
        onChange={(text) => {
          // Vacía es «sin descripción» (null), como la guarda el servidor.
          onChange({ description: text === '' ? null : text });
        }}
        maxLength={500}
        errorMessage={fieldErrors.get('/description')}
      />
      <div className="grid gap-3 md:grid-cols-2">
        <Select
          label="Sección"
          value={doc.category_id}
          onChange={(category_id) => {
            onChange({ category_id });
          }}
          options={vigentes.map((c) => ({
            id: c.id,
            label: c.name,
            ...(c.archived_at === null ? {} : { description: 'Archivada', isDisabled: true }),
          }))}
          errorMessage={fieldErrors.get('/category_id')}
        />
        <Select
          label="Estación de preparación"
          value={doc.station_kind}
          onChange={(kind) => {
            onChange({ station_kind: kind as EditorProduct['station_kind'] });
          }}
          options={optionsOf(stationKindLabels)}
          description="Cada sucursal elige cuál de sus estaciones de este tipo lo prepara."
        />
      </div>
      <Select
        label="Impuestos"
        value={doc.tax_profile_id}
        onChange={(tax_profile_id) => {
          onChange({ tax_profile_id });
        }}
        options={taxProfiles.map((t) => ({
          id: t.id,
          label: t.name,
          description: t.included_in_price ? 'Incluidos en el precio' : 'Se suman al precio',
        }))}
        errorMessage={fieldErrors.get('/tax_profile_id')}
      />
      <TextField
        label="Foto (dirección https)"
        type="url"
        icon="image"
        placeholder="https://…"
        description="Por ahora, la dirección de una foto ya publicada. Subir fotos a Umami llega más adelante."
        value={doc.image_url ?? ''}
        onChange={(text) => {
          onChange({ image_url: text.trim() === '' ? null : text.trim() });
        }}
        maxLength={2048}
        errorMessage={fieldErrors.get('/image_url')}
      />
      {isPhotoUrl(doc.image_url) && (
        // alt vacío no: la foto es del platillo y se describe con su nombre.
        <img
          src={doc.image_url}
          alt={`Foto de ${doc.name || 'el producto'}`}
          className="aspect-video w-full max-w-sm rounded-md bg-surface-sunken object-cover"
        />
      )}
      <Switch
        label="A la venta"
        description={
          doc.active
            ? 'Los clientes lo ven en el menú de las sucursales que lo venden.'
            : 'No se ofrece en ninguna sucursal; sigue aquí para cuando regrese.'
        }
        isSelected={doc.active}
        onChange={(active) => {
          onChange({ active });
        }}
      />
    </Card>
  );
}
