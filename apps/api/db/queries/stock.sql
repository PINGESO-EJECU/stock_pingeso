-- name: ConsultarExistencia :one
SELECT e.producto_id::text AS producto_id,
       e.ubicacion_id::text AS ubicacion_id,
       u.nombre AS ubicacion_nombre,
       e.cantidad,
       e.version,
       sm.minimo AS stock_minimo,
       e.actualizado_en
FROM existencias e
JOIN ubicaciones u ON u.id = e.ubicacion_id
LEFT JOIN stock_minimos sm ON sm.producto_id = e.producto_id AND sm.ubicacion_id = e.ubicacion_id
WHERE e.producto_id = sqlc.arg(producto_id)::text::uuid
  AND e.ubicacion_id = sqlc.arg(ubicacion_id)::text::uuid;

-- name: ContarExistencias :one
SELECT count(*) FROM existencias
WHERE (sqlc.arg(producto_id)::text = '' OR producto_id::text = sqlc.arg(producto_id)::text)
  AND (sqlc.arg(ubicacion_id)::text = '' OR ubicacion_id::text = sqlc.arg(ubicacion_id)::text);

-- name: ListarExistencias :many
SELECT e.producto_id::text AS producto_id,
       e.ubicacion_id::text AS ubicacion_id,
       u.nombre AS ubicacion_nombre,
       e.cantidad,
       e.version,
       sm.minimo AS stock_minimo,
       e.actualizado_en
FROM existencias e
JOIN ubicaciones u ON u.id = e.ubicacion_id
LEFT JOIN stock_minimos sm ON sm.producto_id = e.producto_id AND sm.ubicacion_id = e.ubicacion_id
WHERE (sqlc.arg(producto_id)::text = '' OR e.producto_id::text = sqlc.arg(producto_id)::text)
  AND (sqlc.arg(ubicacion_id)::text = '' OR e.ubicacion_id::text = sqlc.arg(ubicacion_id)::text)
ORDER BY e.producto_id, u.nombre
LIMIT sqlc.arg(limite)::integer OFFSET sqlc.arg(desplazamiento)::integer;

-- name: ContarBajoMinimo :one
SELECT count(*)
FROM stock_minimos sm
LEFT JOIN existencias e ON e.producto_id = sm.producto_id AND e.ubicacion_id = sm.ubicacion_id
WHERE (sqlc.arg(ubicacion_id)::text = '' OR sm.ubicacion_id::text = sqlc.arg(ubicacion_id)::text)
  AND COALESCE(e.cantidad, 0) < sm.minimo;

-- name: ListarBajoMinimo :many
SELECT sm.producto_id::text AS producto_id,
       sm.ubicacion_id::text AS ubicacion_id,
       u.nombre AS ubicacion_nombre,
       COALESCE(e.cantidad, 0)::bigint AS cantidad,
       sm.minimo AS stock_minimo,
       (sm.minimo - COALESCE(e.cantidad, 0))::bigint AS deficit,
       COALESCE(e.version, 0)::bigint AS version,
       COALESCE(e.actualizado_en, sm.actualizado_en) AS actualizado_en
FROM stock_minimos sm
JOIN ubicaciones u ON u.id = sm.ubicacion_id
LEFT JOIN existencias e ON e.producto_id = sm.producto_id AND e.ubicacion_id = sm.ubicacion_id
WHERE (sqlc.arg(ubicacion_id)::text = '' OR sm.ubicacion_id::text = sqlc.arg(ubicacion_id)::text)
  AND COALESCE(e.cantidad, 0) < sm.minimo
ORDER BY (sm.minimo - COALESCE(e.cantidad, 0)) DESC, sm.producto_id, u.nombre
LIMIT sqlc.arg(limite)::integer OFFSET sqlc.arg(desplazamiento)::integer;

-- name: GuardarStockMinimo :one
INSERT INTO stock_minimos (producto_id, ubicacion_id, minimo, actor_id, actualizado_en)
VALUES (
    sqlc.arg(producto_id)::text::uuid,
    sqlc.arg(ubicacion_id)::text::uuid,
    sqlc.arg(minimo),
    sqlc.arg(actor_id)::text::uuid,
    sqlc.arg(actualizado_en)
)
ON CONFLICT (producto_id, ubicacion_id) DO UPDATE SET
    minimo = EXCLUDED.minimo,
    actor_id = EXCLUDED.actor_id,
    actualizado_en = EXCLUDED.actualizado_en
RETURNING producto_id::text AS producto_id, ubicacion_id::text AS ubicacion_id, minimo, actualizado_en;

-- name: ConsultarStockMinimo :one
SELECT minimo FROM stock_minimos
WHERE producto_id = sqlc.arg(producto_id)::text::uuid
  AND ubicacion_id = sqlc.arg(ubicacion_id)::text::uuid;

-- name: ContarUbicaciones :one
SELECT count(*) FROM ubicaciones
WHERE (sqlc.arg(solo_activas)::boolean = false OR activa = true);

-- name: ListarUbicaciones :many
SELECT id::text AS id, nombre, tipo, activa, creado_en
FROM ubicaciones
WHERE (sqlc.arg(solo_activas)::boolean = false OR activa = true)
ORDER BY (id = '00000000-0000-4000-8000-000000000001') DESC, nombre ASC
LIMIT sqlc.arg(limite)::integer OFFSET sqlc.arg(desplazamiento)::integer;

-- name: ObtenerUbicacion :one
SELECT id::text AS id, nombre, tipo, activa, creado_en
FROM ubicaciones
WHERE id = sqlc.arg(id)::text::uuid;

-- name: CrearUbicacion :one
INSERT INTO ubicaciones (id, nombre, tipo, activa, creado_en)
VALUES (
    sqlc.arg(id)::text::uuid,
    sqlc.arg(nombre),
    sqlc.arg(tipo),
    true,
    sqlc.arg(creado_en)
)
RETURNING id::text AS id, nombre, tipo, activa, creado_en;

-- name: ActualizarUbicacion :one
UPDATE ubicaciones
SET nombre = sqlc.arg(nombre),
    tipo = sqlc.arg(tipo),
    activa = sqlc.arg(activa)
WHERE id = sqlc.arg(id)::text::uuid
RETURNING id::text AS id, nombre, tipo, activa, creado_en;

-- name: ContarMovimientos :one
SELECT count(*) FROM movimientos
WHERE (sqlc.arg(producto_id)::text = '' OR producto_id::text = sqlc.arg(producto_id)::text)
  AND (sqlc.arg(ubicacion_id)::text = '' OR ubicacion_id::text = sqlc.arg(ubicacion_id)::text)
  AND (sqlc.arg(tipo)::text = '' OR tipo = sqlc.arg(tipo)::text);

-- name: ListarMovimientos :many
SELECT id::text AS id, producto_id::text AS producto_id, ubicacion_id::text AS ubicacion_id,
       COALESCE(ubicacion_relacionada_id::text, '')::text AS ubicacion_relacionada_id,
       tipo, cantidad, saldo_anterior, saldo_posterior, motivo, referencia,
       actor_id::text AS actor_id, creado_en
FROM movimientos
WHERE (sqlc.arg(producto_id)::text = '' OR producto_id::text = sqlc.arg(producto_id)::text)
  AND (sqlc.arg(ubicacion_id)::text = '' OR ubicacion_id::text = sqlc.arg(ubicacion_id)::text)
  AND (sqlc.arg(tipo)::text = '' OR tipo = sqlc.arg(tipo)::text)
ORDER BY creado_en DESC, id DESC
LIMIT sqlc.arg(limite)::integer OFFSET sqlc.arg(desplazamiento)::integer;

-- name: BuscarMovimiento :one
SELECT id::text AS id, producto_id::text AS producto_id, ubicacion_id::text AS ubicacion_id,
       COALESCE(ubicacion_relacionada_id::text, '')::text AS ubicacion_relacionada_id,
       tipo, cantidad, saldo_anterior, saldo_posterior, motivo, referencia,
       actor_id::text AS actor_id, creado_en, huella
FROM movimientos
WHERE actor_id = sqlc.arg(actor_id)::text::uuid AND clave_idempotencia = sqlc.arg(clave_idempotencia)::text;

-- name: BuscarTraslado :one
SELECT id::text AS id, producto_id::text AS producto_id,
       ubicacion_origen_id::text AS ubicacion_origen_id,
       ubicacion_destino_id::text AS ubicacion_destino_id,
       cantidad, motivo, referencia, actor_id::text AS actor_id,
       movimiento_salida_id::text AS movimiento_salida_id,
       movimiento_entrada_id::text AS movimiento_entrada_id,
       creado_en, huella
FROM traslados
WHERE actor_id = sqlc.arg(actor_id)::text::uuid AND clave_idempotencia = sqlc.arg(clave_idempotencia)::text;

-- name: ObtenerMovimientoPorID :one
SELECT id::text AS id, producto_id::text AS producto_id, ubicacion_id::text AS ubicacion_id,
       COALESCE(ubicacion_relacionada_id::text, '')::text AS ubicacion_relacionada_id,
       tipo, cantidad, saldo_anterior, saldo_posterior, motivo, referencia,
       actor_id::text AS actor_id, creado_en
FROM movimientos
WHERE id = sqlc.arg(id)::text::uuid;

-- name: InsertarTraslado :exec
INSERT INTO traslados (
    id, producto_id, ubicacion_origen_id, ubicacion_destino_id, cantidad,
    motivo, referencia, actor_id, clave_idempotencia, huella,
    movimiento_salida_id, movimiento_entrada_id, creado_en
) VALUES (
    sqlc.arg(id)::text::uuid, sqlc.arg(producto_id)::text::uuid,
    sqlc.arg(ubicacion_origen_id)::text::uuid, sqlc.arg(ubicacion_destino_id)::text::uuid,
    sqlc.arg(cantidad), sqlc.arg(motivo), sqlc.arg(referencia),
    sqlc.arg(actor_id)::text::uuid, sqlc.arg(clave_idempotencia), sqlc.arg(huella),
    sqlc.arg(movimiento_salida_id)::text::uuid, sqlc.arg(movimiento_entrada_id)::text::uuid,
    sqlc.arg(creado_en)
);

-- name: BloquearIdempotencia :exec
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(recurso)::text, 0));

-- name: CrearExistencia :exec
INSERT INTO existencias (producto_id, ubicacion_id)
VALUES (sqlc.arg(producto_id)::text::uuid, sqlc.arg(ubicacion_id)::text::uuid)
ON CONFLICT (producto_id, ubicacion_id) DO NOTHING;

-- name: BloquearExistencia :one
SELECT producto_id::text AS producto_id, ubicacion_id::text AS ubicacion_id, cantidad, version, actualizado_en
FROM existencias
WHERE producto_id = sqlc.arg(producto_id)::text::uuid
  AND ubicacion_id = sqlc.arg(ubicacion_id)::text::uuid
FOR UPDATE;

-- name: ActualizarExistencia :exec
UPDATE existencias SET cantidad = sqlc.arg(cantidad), version = version + 1,
    actualizado_en = sqlc.arg(actualizado_en)
WHERE producto_id = sqlc.arg(producto_id)::text::uuid
  AND ubicacion_id = sqlc.arg(ubicacion_id)::text::uuid;

-- name: InsertarMovimiento :exec
INSERT INTO movimientos (
    id, producto_id, ubicacion_id, ubicacion_relacionada_id, tipo, cantidad,
    saldo_anterior, saldo_posterior, motivo, referencia, actor_id,
    clave_idempotencia, huella, creado_en
) VALUES (
    sqlc.arg(id)::text::uuid, sqlc.arg(producto_id)::text::uuid,
    sqlc.arg(ubicacion_id)::text::uuid,
    NULLIF(sqlc.arg(ubicacion_relacionada_id)::text, '')::uuid,
    sqlc.arg(tipo), sqlc.arg(cantidad), sqlc.arg(saldo_anterior),
    sqlc.arg(saldo_posterior), sqlc.arg(motivo), sqlc.arg(referencia),
    sqlc.arg(actor_id)::text::uuid, sqlc.arg(clave_idempotencia),
    sqlc.arg(huella), sqlc.arg(creado_en)
);

-- name: InsertarAuditoria :exec
INSERT INTO auditoria (movimiento_id, actor_id, accion, datos, creado_en)
SELECT id, actor_id, tipo,
    jsonb_build_object('producto_id', producto_id, 'ubicacion_id', ubicacion_id,
        'ubicacion_relacionada_id', ubicacion_relacionada_id,
        'cantidad', cantidad, 'saldo_anterior', saldo_anterior,
        'saldo_posterior', saldo_posterior, 'motivo', motivo,
        'referencia', referencia), creado_en
FROM movimientos WHERE id = sqlc.arg(movimiento_id)::text::uuid;
