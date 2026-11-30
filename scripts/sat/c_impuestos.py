"""Genera los INSERT de los catálogos de impuestos del SAT (CFDI 4.0) a partir del archivo del Anexo 20.

Catálogos y tablas:
    c_Impuesto    → taxes            (001 ISR, 002 IVA, 003 IEPS)
    c_TipoFactor  → tax_factor_types (Tasa, Cuota, Exento)
    c_TasaOCuota  → tax_rates        (valores fijos y rangos permitidos por impuesto y factor)
    c_ObjetoImp   → tax_objects      (01 a 08)

Cómo se usa (desde la raíz del repositorio), igual que c_moneda.py:

    python3 -m venv /tmp/sat-venv && /tmp/sat-venv/bin/pip install xlrd==2.0.1
    /tmp/sat-venv/bin/python -I scripts/sat/c_impuestos.py > salida.sql

Sin argumento lee docs/SAT/Anexo 20/v4.0/catCFDI_V_4_20261120.xls (no está en git).

Detalles del archivo que este script resuelve:
    - En c_Impuesto la clave viene como número (1.0); en el CFDI es de tres dígitos: «001».
    - En c_TasaOCuota el impuesto viene por nombre («IVA», «IEPS», «ISR», «IVA Crédito aplicado del
      50%»); se traduce a su clave y el nombre completo se guarda como etiqueta.
    - Los valores (0.160000, 72.1605) se guardan en millonésimas enteras (160000, 72160500): el SAT usa
      hasta seis decimales y Umami no usa decimales binarios para dinero ni tasas (ADR-0012).

Por qué así: cuando el SAT publique otra versión, se corre de nuevo y se escribe una migración NUEVA con
las diferencias; nunca se edita una migración ya aplicada.
"""

import sys
from decimal import Decimal  # Decimal exacto: 0.265 × 1 000 000 da 265000 sin errores de redondeo.

import xlrd  # Lee archivos .xls (Excel 97-2003), el formato en el que publica el SAT.

DEFAULT_XLS = "docs/SAT/Anexo 20/v4.0/catCFDI_V_4_20261120.xls"

# El nombre del impuesto en c_TasaOCuota → su clave de c_Impuesto.
TAX_BY_NAME = {
    "ISR": "001",
    "IVA": "002",
    "IVA Crédito aplicado del 50%": "002",
    "IEPS": "003",
}


def sql_text(value: str) -> str:
    """Pone un texto entre comillas simples para SQL, duplicando las comillas que traiga."""
    return "'" + value.replace("'", "''") + "'"


def sql_date(book, value) -> str:
    """Una fecha de Excel como fecha de SQL, o NULL si la celda está vacía."""
    if value == "":
        return "NULL"
    return "'" + xlrd.xldate_as_datetime(value, book.datemode).date().isoformat() + "'"


def yes(value) -> str:
    """«Si»/«Sí» → true; «No» → false (el SAT escribe las dos formas)."""
    v = str(value).strip().lower()
    if v in ("si", "sí"):
        return "true"
    if v == "no":
        return "false"
    raise ValueError(f"se esperaba Sí o No y llegó {value!r}")


def micros(value) -> str:
    """Un valor del SAT (0.16, 72.1605) en millonésimas enteras (160000, 72160500)."""
    # str() primero: Decimal(0.16) arrastraría el error binario del float; Decimal("0.16") es exacto.
    m = Decimal(str(value)) * 1_000_000
    if m != m.to_integral_value():
        raise ValueError(f"{value!r} tiene más de seis decimales")
    return str(int(m))


def rows(sheet, first):
    """Las filas de datos de una hoja desde `first`, sin las vacías."""
    for r in range(first, sheet.nrows):
        row = [sheet.cell_value(r, c) for c in range(sheet.ncols)]
        if any(str(v).strip() for v in row):
            yield row


def main(path: str) -> None:
    book = xlrd.open_workbook(path, on_demand=True)

    sh = book.sheet_by_name("c_Impuesto")
    out = []
    for code, name, withholding, transfer, scope, start, end in (r[:7] for r in rows(sh, 5)):
        out.append(
            f"  ({sql_text(f'{int(code):03d}')}, {sql_text(name.strip())}, {yes(withholding)}, {yes(transfer)}, "
            f"{sql_text(scope.strip().lower())}, {sql_date(book, start)}, {sql_date(book, end)})"
        )
    print("INSERT INTO taxes (code, name, allows_withholding, allows_transfer, scope, valid_from, valid_to) VALUES")
    print(",\n".join(out) + ";\n")

    sh = book.sheet_by_name("c_TipoFactor")
    out = [
        f"  ({sql_text(code.strip())}, {sql_date(book, start)}, {sql_date(book, end)})"
        for code, start, end in (r[:3] for r in rows(sh, 5))
    ]
    print("INSERT INTO tax_factor_types (code, valid_from, valid_to) VALUES")
    print(",\n".join(out) + ";\n")

    sh = book.sheet_by_name("c_TasaOCuota")
    out = []
    # Las filas 4 y 5 son el encabezado (en dos renglones: «c_TasaOCuota» arriba de «Valor mínimo | Valor máximo»).
    for kind, minimum, maximum, tax_name, factor, transfer, withholding, start, end in (r[:9] for r in rows(sh, 6)):
        is_range = kind.strip() == "Rango"
        out.append(
            f"  ({sql_text(TAX_BY_NAME[tax_name.strip()])}, {sql_text(tax_name.strip())}, {sql_text(factor.strip())}, "
            f"{'true' if is_range else 'false'}, {micros(minimum) if is_range else 'NULL'}, {micros(maximum)}, "
            f"{yes(transfer)}, {yes(withholding)}, {sql_date(book, start)}, {sql_date(book, end)})"
        )
    print(
        "INSERT INTO tax_rates (tax_code, label, factor_type, is_range, min_micros, max_micros, "
        "allows_transfer, allows_withholding, valid_from, valid_to) VALUES"
    )
    print(",\n".join(out) + ";\n")

    sh = book.sheet_by_name("c_ObjetoImp")
    out = [
        f"  ({sql_text(str(code).strip())}, {sql_text(name.strip())}, {sql_date(book, start)}, {sql_date(book, end)})"
        for code, name, start, end in (r[:4] for r in rows(sh, 5))
    ]
    print("INSERT INTO tax_objects (code, name, valid_from, valid_to) VALUES")
    print(",\n".join(out) + ";")


if __name__ == "__main__":
    if len(sys.argv) > 2:
        sys.exit("Uso: c_impuestos.py [ruta/a/catCFDI_V_4_AAAAMMDD.xls]")
    main(sys.argv[1] if len(sys.argv) == 2 else DEFAULT_XLS)
