-- +goose Up
CREATE TABLE ubicaciones (
    id uuid PRIMARY KEY,
    nombre varchar(120) NOT NULL UNIQUE CHECK (char_length(trim(nombre)) BETWEEN 2 AND 120),
    tipo varchar(40) NOT NULL DEFAULT 'bodega' CHECK (tipo IN ('bodega', 'tienda', 'sucursal', 'otro')),
    activa boolean NOT NULL DEFAULT true,
    creado_en timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO ubicaciones (id, nombre, tipo, activa)
VALUES ('00000000-0000-4000-8000-000000000001', 'Principal', 'bodega', true)
ON CONFLICT (id) DO NOTHING;

ALTER TABLE movimientos DROP CONSTRAINT IF EXISTS movimientos_producto_id_fkey;

ALTER TABLE existencias
    ADD COLUMN ubicacion_id uuid NOT NULL DEFAULT '00000000-0000-4000-8000-000000000001' REFERENCES ubicaciones(id);

ALTER TABLE existencias DROP CONSTRAINT IF EXISTS existencias_pkey;
ALTER TABLE existencias ADD PRIMARY KEY (producto_id, ubicacion_id);

ALTER TABLE existencias DROP CONSTRAINT IF EXISTS existencias_cantidad_check;
ALTER TABLE existencias ADD CONSTRAINT existencias_cantidad_check CHECK (cantidad BETWEEN -1000000000 AND 1000000000);

CREATE INDEX existencias_ubicacion_idx ON existencias (ubicacion_id, producto_id);

ALTER TABLE movimientos
    ADD COLUMN ubicacion_id uuid NOT NULL DEFAULT '00000000-0000-4000-8000-000000000001' REFERENCES ubicaciones(id),
    ADD COLUMN ubicacion_relacionada_id uuid NULL REFERENCES ubicaciones(id);

ALTER TABLE movimientos
    ADD CONSTRAINT movimientos_existencia_fkey FOREIGN KEY (producto_id, ubicacion_id) REFERENCES existencias(producto_id, ubicacion_id);

ALTER TABLE movimientos DROP CONSTRAINT IF EXISTS movimientos_saldo_anterior_check;
ALTER TABLE movimientos ADD CONSTRAINT movimientos_saldo_anterior_check CHECK (saldo_anterior BETWEEN -1000000000 AND 1000000000);

ALTER TABLE movimientos DROP CONSTRAINT IF EXISTS movimientos_saldo_posterior_check;
ALTER TABLE movimientos ADD CONSTRAINT movimientos_saldo_posterior_check CHECK (saldo_posterior BETWEEN -1000000000 AND 1000000000);

CREATE INDEX movimientos_ubicacion_fecha ON movimientos (ubicacion_id, creado_en DESC, id DESC);

CREATE TABLE stock_minimos (
    producto_id uuid NOT NULL,
    ubicacion_id uuid NOT NULL DEFAULT '00000000-0000-4000-8000-000000000001' REFERENCES ubicaciones(id),
    minimo bigint NOT NULL CHECK (minimo BETWEEN 0 AND 1000000000),
    actor_id uuid NOT NULL,
    actualizado_en timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (producto_id, ubicacion_id)
);

CREATE INDEX stock_minimos_ubicacion_idx ON stock_minimos (ubicacion_id, producto_id);

CREATE TABLE traslados (
    id uuid PRIMARY KEY,
    producto_id uuid NOT NULL,
    ubicacion_origen_id uuid NOT NULL REFERENCES ubicaciones(id),
    ubicacion_destino_id uuid NOT NULL REFERENCES ubicaciones(id),
    cantidad bigint NOT NULL CHECK (cantidad BETWEEN 1 AND 1000000000),
    motivo varchar(500) NOT NULL CHECK (char_length(motivo) BETWEEN 3 AND 500),
    referencia varchar(200) NOT NULL DEFAULT '',
    actor_id uuid NOT NULL,
    clave_idempotencia varchar(128) NOT NULL CHECK (char_length(clave_idempotencia) BETWEEN 8 AND 128),
    huella char(64) NOT NULL CHECK (huella ~ '^[a-f0-9]{64}$'),
    movimiento_salida_id uuid NOT NULL REFERENCES movimientos(id),
    movimiento_entrada_id uuid NOT NULL REFERENCES movimientos(id),
    creado_en timestamptz NOT NULL,
    UNIQUE (actor_id, clave_idempotencia),
    CHECK (ubicacion_origen_id <> ubicacion_destino_id)
);

-- +goose Down
DROP TABLE IF EXISTS traslados;
DROP TABLE IF EXISTS stock_minimos;
DROP INDEX IF EXISTS movimientos_ubicacion_fecha;
ALTER TABLE movimientos DROP CONSTRAINT IF EXISTS movimientos_saldo_posterior_check;
ALTER TABLE movimientos ADD CONSTRAINT movimientos_saldo_posterior_check CHECK (saldo_posterior BETWEEN 0 AND 1000000000);
ALTER TABLE movimientos DROP CONSTRAINT IF EXISTS movimientos_saldo_anterior_check;
ALTER TABLE movimientos ADD CONSTRAINT movimientos_saldo_anterior_check CHECK (saldo_anterior BETWEEN 0 AND 1000000000);
ALTER TABLE movimientos DROP CONSTRAINT IF EXISTS movimientos_existencia_fkey;
ALTER TABLE movimientos DROP COLUMN IF EXISTS ubicacion_relacionada_id;
ALTER TABLE movimientos DROP COLUMN IF EXISTS ubicacion_id;
DROP INDEX IF EXISTS existencias_ubicacion_idx;
ALTER TABLE existencias DROP CONSTRAINT IF EXISTS existencias_cantidad_check;
ALTER TABLE existencias ADD CONSTRAINT existencias_cantidad_check CHECK (cantidad BETWEEN 0 AND 1000000000);
ALTER TABLE existencias DROP CONSTRAINT IF EXISTS existencias_pkey;
ALTER TABLE existencias ADD PRIMARY KEY (producto_id);
ALTER TABLE existencias DROP COLUMN IF EXISTS ubicacion_id;
ALTER TABLE movimientos ADD CONSTRAINT movimientos_producto_id_fkey FOREIGN KEY (producto_id) REFERENCES existencias(producto_id);
DROP TABLE IF EXISTS ubicaciones;
