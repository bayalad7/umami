"""Genera los INSERT de la tabla `currencies` a partir del catálogo c_Moneda del SAT.

Cómo se usa (desde la raíz del repositorio):

    python3 -m venv /tmp/sat-venv && /tmp/sat-venv/bin/pip install xlrd==2.0.1
    /tmp/sat-venv/bin/python -I scripts/sat/c_moneda.py > salida.sql
    /tmp/sat-venv/bin/python -I scripts/sat/c_moneda.py otra/ruta/catCFDI_V_4_AAAAMMDD.xls > salida.sql

Sin argumento lee el catálogo vigente de docs/SAT/Anexo 20/v4.0/ (DEFAULT_XLS). El archivo se descarga
de la página del Anexo 20 del SAT (http://omawww.sat.gob.mx/tramitesyservicios/Paginas/anexo_20.htm)
y se guarda en esa carpeta, que no se sube al repositorio (pesa unos 50 MB; .gitignore): la migración
anota su nombre y su suma SHA-256. Los demás catálogos los genera c_impuestos.py con el mismo archivo.

Por qué así: el catálogo es público y cambia pocas veces. Cuando cambie, se genera de nuevo y se
escribe una migración NUEVA con las diferencias; nunca se edita una migración ya aplicada.
"""

import sys

import xlrd  # Lee archivos .xls (Excel 97-2003), el formato en el que publica el SAT.

# El catálogo vigente, en la carpeta local de archivos del SAT (no está en git).
DEFAULT_XLS = "docs/SAT/Anexo 20/v4.0/catCFDI_V_4_20261120.xls"

# Las primeras filas de la hoja son el título y la versión del catálogo; los datos empiezan en la 6.
FIRST_DATA_ROW = 5


def sql_text(value: str) -> str:
    """Pone un texto entre comillas simples para SQL, duplicando las comillas que traiga (Pa'anga)."""
    return "'" + value.replace("'", "''") + "'"


def main(path: str) -> None:
    book = xlrd.open_workbook(path, on_demand=True)
    sheet = book.sheet_by_name("c_Moneda")
    rows = []
    for r in range(FIRST_DATA_ROW, sheet.nrows):
        code, name, decimals, variation, valid_from, valid_to = (
            sheet.cell_value(r, c) for c in range(6)
        )
        code = str(code).strip()
        if not code:
            continue  # Fila vacía al final de la hoja.
        # Excel guarda las fechas como número de días; xlrd las convierte con el modo de fecha del libro.
        start = xlrd.xldate_as_datetime(valid_from, book.datemode).date().isoformat()
        end = (
            sql_text(xlrd.xldate_as_datetime(valid_to, book.datemode).date().isoformat())
            if valid_to != ""
            else "NULL"
        )
        pct = str(int(variation)) if variation != "" else "NULL"
        rows.append(
            f"  ({sql_text(code)}, {sql_text(name.strip())}, {int(decimals)}, {pct}, '{start}', {end})"
        )
    print(
        "INSERT INTO currencies (code, name, decimals, variation_percent, valid_from, valid_to) VALUES"
    )
    print(",\n".join(rows) + ";")


if __name__ == "__main__":
    if len(sys.argv) > 2:
        sys.exit("Uso: c_moneda.py [ruta/a/catCFDI_V_4_AAAAMMDD.xls]")
    main(sys.argv[1] if len(sys.argv) == 2 else DEFAULT_XLS)
