-- Catálogos de impuestos del SAT (CFDI 4.0): c_Impuesto, c_TipoFactor, c_TasaOCuota y c_ObjetoImp. Con ellos se arma
-- el perfil de impuesto de cada producto (tax_profiles y tax_profile_lines, migración 00005).
--
-- Fuente: catCFDI_V_4_20261120.xls, página del Anexo 20 del SAT, descargado el 2026-11-29 y guardado localmente en
-- docs/SAT/Anexo 20/v4.0/ (no está en git).
-- SHA-256 del archivo: b8c156b356d378ab1f31b319a74b8caf04267b33edf04c910b9715474af96571.
-- Los INSERT los generó scripts/sat/c_impuestos.py.
--
-- Catálogos globales (ADR-0023 §13): sin prefijo sat_, sin company_id ni RLS; la API solo los lee.

-- +goose Up

CREATE TABLE taxes (
  code char(3) PRIMARY KEY CHECK (code ~ '^[0-9]{3}$'),
  name text NOT NULL CHECK (name <> ''),
  allows_withholding boolean NOT NULL,
  allows_transfer boolean NOT NULL,
  scope text NOT NULL CHECK (scope IN ('federal', 'local')),
  valid_from date NOT NULL,
  valid_to date NULL CHECK (valid_to IS NULL OR valid_to >= valid_from),
  -- Llave para tax_profile_lines: un impuesto trasladado (también exento) tiene que permitir el traslado.
  UNIQUE (code, allows_transfer)
);

COMMENT ON TABLE taxes IS 'Catálogo c_Impuesto del SAT (CFDI 4.0): los impuestos que se pueden trasladar o retener en una factura.';
COMMENT ON COLUMN taxes.code IS 'Clave del impuesto en el catálogo c_Impuesto, tres dígitos: 001 ISR, 002 IVA, 003 IEPS.';
COMMENT ON COLUMN taxes.name IS 'Nombre del impuesto tal como lo publica el SAT.';
COMMENT ON COLUMN taxes.allows_withholding IS 'Verdadero si el SAT permite retener este impuesto (columna «Retención»).';
COMMENT ON COLUMN taxes.allows_transfer IS 'Verdadero si el SAT permite trasladar este impuesto (columna «Traslado»). El ISR solo se retiene.';
COMMENT ON COLUMN taxes.scope IS 'federal o local, según el SAT.';
COMMENT ON COLUMN taxes.valid_from IS 'Fecha de inicio de vigencia en el catálogo del SAT.';
COMMENT ON COLUMN taxes.valid_to IS 'Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente.';

CREATE TABLE tax_factor_types (
  code text PRIMARY KEY CHECK (code <> ''),
  valid_from date NOT NULL,
  valid_to date NULL CHECK (valid_to IS NULL OR valid_to >= valid_from)
);

COMMENT ON TABLE tax_factor_types IS 'Catálogo c_TipoFactor del SAT (CFDI 4.0): cómo se calcula un impuesto: Tasa (un porcentaje del importe), Cuota (una cantidad por unidad) o Exento (no se cobra).';
COMMENT ON COLUMN tax_factor_types.code IS 'Clave del catálogo c_TipoFactor: Tasa, Cuota o Exento (así, con mayúscula inicial, va en el CFDI).';
COMMENT ON COLUMN tax_factor_types.valid_from IS 'Fecha de inicio de vigencia en el catálogo del SAT.';
COMMENT ON COLUMN tax_factor_types.valid_to IS 'Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente.';

-- c_TasaOCuota no tiene una clave propia: cada renglón es un impuesto con un factor y un valor fijo o un rango. El id lo
-- pone PostgreSQL y el UNIQUE de abajo es la llave natural del renglón (NULLS NOT DISTINCT: dos renglones fijos sin
-- valor mínimo cuentan como iguales si todo lo demás es igual).
CREATE TABLE tax_rates (
  id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  tax_code char(3) NOT NULL REFERENCES taxes (code),
  label text NOT NULL CHECK (label <> ''),
  factor_type text NOT NULL REFERENCES tax_factor_types (code),
  is_range boolean NOT NULL,
  min_micros bigint NULL CHECK (min_micros >= 0),
  max_micros bigint NOT NULL CHECK (max_micros >= 0),
  allows_transfer boolean NOT NULL,
  allows_withholding boolean NOT NULL,
  valid_from date NOT NULL,
  valid_to date NULL CHECK (valid_to IS NULL OR valid_to >= valid_from),
  -- Un rango tiene mínimo y máximo; un valor fijo, solo el valor (en max_micros).
  CHECK ((is_range AND min_micros IS NOT NULL AND min_micros <= max_micros) OR (NOT is_range AND min_micros IS NULL)),
  UNIQUE NULLS NOT DISTINCT (tax_code, label, factor_type, is_range, min_micros, max_micros),
  -- Llave para tax_profile_lines: el renglón elegido tiene que ser del mismo impuesto y factor, y permitir el traslado.
  UNIQUE (id, tax_code, factor_type, allows_transfer)
);

COMMENT ON TABLE tax_rates IS 'Catálogo c_TasaOCuota del SAT (CFDI 4.0): los valores de tasa o cuota permitidos para cada impuesto y factor, fijos o en un rango, y si sirven para traslado o retención.';
COMMENT ON COLUMN tax_rates.id IS 'Número del renglón, puesto por PostgreSQL (el catálogo del SAT no tiene una clave propia).';
COMMENT ON COLUMN tax_rates.tax_code IS 'Impuesto del renglón (taxes.code). «IVA Crédito aplicado del 50%» es IVA (002).';
COMMENT ON COLUMN tax_rates.label IS 'El impuesto como lo escribe el SAT en este catálogo («IVA», «IEPS», «IVA Crédito aplicado del 50%»).';
COMMENT ON COLUMN tax_rates.factor_type IS 'Tipo de factor del renglón (tax_factor_types.code): Tasa o Cuota.';
COMMENT ON COLUMN tax_rates.is_range IS 'Verdadero si el renglón es un rango (cualquier valor de min_micros a max_micros); falso si es un valor fijo (max_micros).';
COMMENT ON COLUMN tax_rates.min_micros IS 'Valor mínimo del rango en millonésimas (0.000000 = 0); nulo en un valor fijo.';
COMMENT ON COLUMN tax_rates.max_micros IS 'Valor fijo, o máximo del rango, en millonésimas: 0.160000 (16 %) = 160000; una cuota de 72.1605 = 72160500. Entero, sin decimales (ADR-0012).';
COMMENT ON COLUMN tax_rates.allows_transfer IS 'Verdadero si este valor se puede usar para trasladar el impuesto.';
COMMENT ON COLUMN tax_rates.allows_withholding IS 'Verdadero si este valor se puede usar para retener el impuesto (las retenciones se resuelven en la factura, sesión 3.1).';
COMMENT ON COLUMN tax_rates.valid_from IS 'Fecha de inicio de vigencia en el catálogo del SAT.';
COMMENT ON COLUMN tax_rates.valid_to IS 'Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente.';

CREATE TABLE tax_objects (
  code char(2) PRIMARY KEY CHECK (code ~ '^[0-9]{2}$'),
  name text NOT NULL CHECK (name <> ''),
  valid_from date NOT NULL,
  valid_to date NULL CHECK (valid_to IS NULL OR valid_to >= valid_from)
);

COMMENT ON TABLE tax_objects IS 'Catálogo c_ObjetoImp del SAT (CFDI 4.0): si un concepto de la factura es objeto de impuesto y cómo se desglosa.';
COMMENT ON COLUMN tax_objects.code IS 'Clave del catálogo c_ObjetoImp, dos dígitos: 01 no objeto, 02 sí objeto de impuesto…';
COMMENT ON COLUMN tax_objects.name IS 'Descripción tal como la publica el SAT.';
COMMENT ON COLUMN tax_objects.valid_from IS 'Fecha de inicio de vigencia en el catálogo del SAT.';
COMMENT ON COLUMN tax_objects.valid_to IS 'Fecha de fin de vigencia en el catálogo del SAT; nula mientras siga vigente.';

GRANT SELECT ON taxes, tax_factor_types, tax_rates, tax_objects TO umami_app;

INSERT INTO taxes (code, name, allows_withholding, allows_transfer, scope, valid_from, valid_to) VALUES
  ('001', 'ISR', true, false, 'federal', '2022-01-01', NULL),
  ('002', 'IVA', true, true, 'federal', '2022-01-01', NULL),
  ('003', 'IEPS', true, true, 'federal', '2022-01-01', NULL);

INSERT INTO tax_factor_types (code, valid_from, valid_to) VALUES
  ('Tasa', '2022-01-01', NULL),
  ('Cuota', '2022-01-01', NULL),
  ('Exento', '2022-01-01', NULL);

INSERT INTO tax_rates (tax_code, label, factor_type, is_range, min_micros, max_micros, allows_transfer, allows_withholding, valid_from, valid_to) VALUES
  ('002', 'IVA', 'Tasa', false, NULL, 0, true, false, '2022-01-01', NULL),
  ('002', 'IVA', 'Tasa', false, NULL, 160000, true, false, '2022-01-01', NULL),
  ('002', 'IVA', 'Tasa', true, 0, 160000, false, true, '2022-01-01', NULL),
  ('002', 'IVA Crédito aplicado del 50%', 'Tasa', false, NULL, 80000, true, false, '2022-01-01', NULL),
  ('003', 'IEPS', 'Tasa', false, NULL, 265000, true, true, '2022-01-01', NULL),
  ('003', 'IEPS', 'Tasa', false, NULL, 300000, true, true, '2022-01-01', NULL),
  ('003', 'IEPS', 'Tasa', false, NULL, 530000, true, true, '2022-01-01', NULL),
  ('003', 'IEPS', 'Tasa', false, NULL, 500000, true, true, '2022-01-01', NULL),
  ('003', 'IEPS', 'Tasa', false, NULL, 1600000, true, true, '2022-01-01', NULL),
  ('003', 'IEPS', 'Tasa', false, NULL, 304000, true, true, '2022-01-01', NULL),
  ('003', 'IEPS', 'Tasa', false, NULL, 250000, true, true, '2022-01-01', NULL),
  ('003', 'IEPS', 'Tasa', false, NULL, 90000, true, true, '2022-01-01', NULL),
  ('003', 'IEPS', 'Tasa', false, NULL, 80000, true, true, '2022-01-01', NULL),
  ('003', 'IEPS', 'Tasa', false, NULL, 70000, true, true, '2022-01-01', NULL),
  ('003', 'IEPS', 'Tasa', false, NULL, 60000, true, true, '2022-01-01', NULL),
  ('003', 'IEPS', 'Tasa', false, NULL, 30000, true, false, '2022-01-01', NULL),
  ('003', 'IEPS', 'Tasa', false, NULL, 0, true, false, '2022-01-01', NULL),
  ('003', 'IEPS', 'Cuota', true, 0, 72160500, true, true, '2026-01-01', NULL),
  ('001', 'ISR', 'Tasa', true, 0, 350000, false, true, '2022-01-01', NULL);

INSERT INTO tax_objects (code, name, valid_from, valid_to) VALUES
  ('01', 'No objeto de impuesto.', '2022-01-01', NULL),
  ('02', 'Sí objeto de impuesto.', '2022-01-01', NULL),
  ('03', 'Sí objeto del impuesto y no obligado al desglose.', '2022-01-01', NULL),
  ('04', 'Sí objeto del impuesto y no causa impuesto.', '2022-10-07', NULL),
  ('05', 'Sí objeto del impuesto, IVA crédito PODEBI.', '2023-12-06', NULL),
  ('06', 'Sí objeto del IVA, No traslado IVA.', '2024-12-13', NULL),
  ('07', 'No traslado del IVA, Sí desglose IEPS.', '2024-12-13', NULL),
  ('08', 'No traslado del IVA, No desglose IEPS.', '2024-12-13', NULL);

-- +goose Down
DROP TABLE tax_objects;
DROP TABLE tax_rates;
DROP TABLE tax_factor_types;
DROP TABLE taxes;
