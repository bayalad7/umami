-- name: GetCurrency :one
-- Una moneda por su clave del SAT (MXN, USD…).
SELECT code, name, decimals, variation_percent, valid_from, valid_to
FROM currencies
WHERE code = $1;
