# Contrato API — STOCK (Grupo 8)

- **Repositorio:** `https://github.com/PINGESO-EJECU/stock_pingeso`
- **Contrato OpenAPI 3.1:** [`contracts/openapi.yaml`](../contracts/openapi.yaml) (en
  `API_ENV=dev` o `test` también disponible en `/api/docs` y `/api/openapi`)
- **Versión del contrato:** `1.0.0`
- **Alcance:** STOCK administra existencias, movimientos (entradas, salidas, ajustes) e
  historial/auditoría. El catálogo de productos pertenece a **Productos (Grupo 3)**.

---

## 1. Cómo consumir el servicio

### Puertos y URLs locales

- **API directa:** `http://127.0.0.1:5121` (si se levanta junto a otro servicio que use
  `5120/5121`, ajustar `STOCK_API_PORT` y `STOCK_WEB_PORT`, por ej. `5181` y `5180`,
  según [`docs/integracion-catalogo.md`](integracion-catalogo.md)).
- **Proxy web:** `http://localhost:5120` (reenvía `/api/*` al backend manteniendo un solo
  origen para cookies).
- **Mock local sin levantar Go/PostgreSQL:** `pnpm mock:stock` levanta Prism en
  `http://127.0.0.1:5122` desde `contracts/openapi.yaml`.

### Generación de cliente tipado (recomendado)

Copiar `contracts/openapi.yaml` del repositorio `stock_pingeso` a
`contracts/externos/stock.yaml` en el repositorio consumidor y generar el cliente:

- **Backend Go:** `oapi-codegen` v2.8.2
- **Frontend TS:** `openapi-typescript` v7.13.0 + `openapi-fetch` v0.15.2

### Headers importantes

- `Authorization: Bearer <JWT>` (llamadas servicio-a-servicio) **o** cookie `sesion`
  (navegador).
- `X-Request-Id`: identificador de correlación; propagarlo en todas las llamadas entre
  servicios.
- `Idempotency-Key`: **obligatorio** en `POST /api/v1/movimientos`.
- `Content-Type: application/json` en `POST`.
- `Origin`: cuando se usa cookie de sesión en `POST`, debe coincidir con `FRONTEND_URL`.

### Microcomponentes UI (opcional para grupos cliente)

El paquete `@pingeso-ejecu/stock-ui` exporta `ConsultaStock`, `MovimientoStock` e
`HistorialStock`, que reciben `apiBaseUrl` y `permisos` (ej.
`['stock:consultar', 'stock:operar']`).

---

## 2. Autenticación y permisos

STOCK **no emite sesiones ni recibe contraseñas**. Valida JWT firmados con **EdDSA** o
**RS256** contra el JWKS del servicio de Identidad (Grupo 6):

- **Emisor (`AUTH_ISSUER`):** `base-tecnica-grupo6` (en mocks locales de
  `docker-compose.mocks.yaml`: `http://identidad-mock`)
- **Audiencia (`AUTH_AUDIENCE`):** `stock`
- **Claims requeridos en el JWT:** `iss`, `aud`, `sub` (UUID del actor), `exp` (y
  `iat`/`nbf` si aplica) y `permisos` (lista de strings).

### Formas de envío

1. **Entre servicios (Backend → STOCK):** header `Authorization: Bearer <JWT>`.
2. **Desde navegador (Frontend → Proxy → STOCK):** cookie `sesion` (`HttpOnly`, `Secure`,
   `SameSite=Lax`). Está prohibido guardar tokens en `localStorage` o `sessionStorage`.

### Permisos (explícitos, sin herencia automática)

Cada permiso habilita únicamente sus operaciones; `stock:administrar` por sí solo **no**
incluye `consultar` ni `operar`:

| Permiso             | Operaciones habilitadas                                                                       |
| ------------------- | --------------------------------------------------------------------------------------------- |
| `stock:consultar`   | `GET /api/v1/existencias`, `GET /api/v1/existencias/{producto_id}`, `GET /api/v1/movimientos` |
| `stock:operar`      | `POST /api/v1/movimientos` con `tipo = "entrada"` o `"salida"`                                |
| `stock:administrar` | `POST /api/v1/movimientos` con `tipo = "ajuste"`                                              |

_(Los endpoints `/healthz` y `/readyz` no requieren autenticación.)_

---

## 3. Convenciones del servicio

- **Formato:** JSON (`application/json`). Errores bajo **RFC 9457**
  (`application/problem+json`) sin exponer trazas ni detalles SQL internos.
- **Identificadores:** todos los IDs (`producto_id`, `id`, `actor_id`) son `UUID`
  (`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`).
- **Cantidades:** enteros `int64` en unidades (`0` a `1_000_000_000`). No se permiten
  decimales.
- **Fechas:** formato `RFC 3339` (`date-time`) en **UTC**.
- **Idempotencia:** `POST /api/v1/movimientos` exige `Idempotency-Key`. Reintentar con la
  **misma clave, mismo usuario y mismo body** devuelve el movimiento original (`201`) sin
  duplicar ni volver a descontar. Reutilizar la clave con distinto contenido devuelve
  `409 Conflict`.
- **Control de concurrencia optimista en ajustes:** todo `ajuste` requiere
  `version_esperada` (obtenida previamente al consultar el stock). Si la versión cambió en
  el intertanto, devuelve `409 Conflict`.
- **Inmutabilidad del historial:** no existe `DELETE` ni `PUT`/`PATCH`. Para revertir una
  operación confirmada se registra un movimiento inverso (`entrada` ↔ `salida`) con nueva
  `Idempotency-Key` y `referencia` al movimiento original.
- **Manejo de errores esperado en consumidores:**
  - `401`: falta token o token inválido/expirado.
  - `403`: permiso faltante u `Origin` no permitido.
  - `404`: producto inexistente en Productos (G3).
  - `409`: stock insuficiente, `version_esperada` obsoleta o `Idempotency-Key` usada con
    otro body.
  - `422`: error de validación de campos o reglas de negocio (ej. `cantidad <= 0` en
    entrada/salida o falta `version_esperada` en ajuste).
  - `503`: servicio de Productos o base PostgreSQL no disponibles (reintentar escritura
    usando la **misma** `Idempotency-Key`).

---

## 4. Listado completo de endpoints

### 4.1 Salud del proceso — `GET /healthz`

- **Auth / Permiso:** Público (sin autenticación).
- **Parámetros:** Ninguno.
- **Retorno `200 OK` (`SalidaSaludBody`):**

  ```json
  { "estado": "ok", "version": "a1b2c3d" }
  ```

### 4.2 Disponibilidad con base de datos — `GET /readyz`

- **Auth / Permiso:** Público (sin autenticación).
- **Parámetros:** Ninguno.
- **Retorno `200 OK` (`SalidaSaludBody`):** `{ "estado": "ok", "version": "a1b2c3d" }`
- **Errores:** `500`, `503` (`ErrorModel` si PostgreSQL no responde).

---

### 4.3 Listar existencias — `GET /api/v1/existencias`

Lista paginada de existencias de productos que ya tienen al menos un movimiento
registrado.

- **Auth / Permiso:** `sesion` o `bearer` · permiso `stock:consultar`
- **Query parameters:**
  - `limite` (`integer`, opcional, default `20`, mín `1`, máx `100`)
  - `desplazamiento` (`integer`, opcional, default `0`, mín `0`, máx `1000000`)
- **Retorno `200 OK` (`PaginaExistencias`):**

  ```json
  {
    "datos": [
      {
        "producto_id": "11111111-1111-4111-8111-111111111111",
        "cantidad": 20,
        "version": 1,
        "actualizado_en": "2026-12-15T20:00:00Z"
      }
    ],
    "total": 1
  }
  ```

- **Errores (`application/problem+json`):** `400`, `401`, `403`, `404`, `409`, `422`, `500`,
  `503`.

---

### 4.4 Consultar stock de un producto — `GET /api/v1/existencias/{producto_id}`

Devuelve la existencia actual de un producto. Si el producto existe en Productos pero aún
no tiene movimientos, retorna `cantidad: 0` y `version: 0`.

- **Auth / Permiso:** `sesion` o `bearer` · permiso `stock:consultar`
- **Path parameters:**
  - `producto_id` (`string`, `uuid`, **requerido**)
- **Retorno `200 OK` (`Existencia`):**

  ```json
  {
    "producto_id": "11111111-1111-4111-8111-111111111111",
    "cantidad": 20,
    "version": 1,
    "actualizado_en": "2026-12-15T20:00:00Z"
  }
  ```

- **Errores (`application/problem+json`):** `400`, `401`, `403`, `404` (producto
  inexistente), `409`, `422`, `500`, `503`.

---

### 4.5 Consultar historial de movimientos — `GET /api/v1/movimientos`

Lista paginada y filtrable del historial de movimientos.

- **Auth / Permiso:** `sesion` o `bearer` · permiso `stock:consultar`
- **Query parameters:**
  - `limite` (`integer`, opcional, default `20`, mín `1`, máx `100`)
  - `desplazamiento` (`integer`, opcional, default `0`, mín `0`, máx `1000000`)
  - `producto_id` (`string`, `uuid`, opcional)
  - `tipo` (`string`, opcional, enum: `"entrada" | "salida" | "ajuste"`)
- **Retorno `200 OK` (`PaginaMovimientos`):**

  ```json
  {
    "datos": [
      {
        "id": "3fa85f64-5717-4562-b3fc-2c963f66afa6",
        "producto_id": "11111111-1111-4111-8111-111111111111",
        "tipo": "entrada",
        "cantidad": 5,
        "saldo_anterior": 15,
        "saldo_posterior": 20,
        "motivo": "Reposición de mercadería",
        "referencia": "OC-2026-001",
        "actor_id": "20000000-0000-4000-8000-000000000001",
        "creado_en": "2026-12-15T20:00:00Z"
      }
    ],
    "total": 1
  }
  ```

- **Errores (`application/problem+json`):** `400`, `401`, `403`, `404`, `409`, `422`, `500`,
  `503`.

---

### 4.6 Registrar entrada, salida o ajuste — `POST /api/v1/movimientos`

Valida el producto contra Productos (G3), ejecuta la operación atómicamente con auditoría e
idempotencia, y retorna el movimiento creado.

- **Auth / Permiso:** `sesion` o `bearer`
  - `entrada` / `salida` → requiere `stock:operar`
  - `ajuste` → requiere `stock:administrar`
- **Headers requeridos:**
  - `Idempotency-Key` (`string`, **requerido**, largo `8..128`, patrón
    `^[A-Za-z0-9._:-]+$`, ej. `"ingreso-oc-2026-001"`)
- **Request Body (`SolicitudMovimiento`, JSON, máx. 16 KB):**
  - `producto_id` (`string`, `uuid`, **requerido**)
  - `tipo` (`string`, **requerido**, enum: `"entrada" | "salida" | "ajuste"`)
  - `cantidad` (`integer` int64, **requerido**, rango `0..1000000000`; en
    `entrada`/`salida` debe ser `>= 1`, en `ajuste` representa el **nuevo saldo final**
    deseado, pudiendo ser `0`)
  - `motivo` (`string`, **requerido**, largo `3..500`)
  - `referencia` (`string`, opcional, máx. `200` caracteres)
  - `version_esperada` (`integer` int64, mín `0`, **obligatorio cuando `tipo = "ajuste"`**)
- **Ejemplo Body (entrada/salida):**

  ```json
  {
    "producto_id": "11111111-1111-4111-8111-111111111111",
    "tipo": "salida",
    "cantidad": 2,
    "motivo": "Venta en caja",
    "referencia": "VTA-001"
  }
  ```

- **Ejemplo Body (ajuste):**

  ```json
  {
    "producto_id": "11111111-1111-4111-8111-111111111111",
    "tipo": "ajuste",
    "cantidad": 18,
    "version_esperada": 1,
    "motivo": "Conteo físico semanal",
    "referencia": "INV-2026-12"
  }
  ```

- **Retorno `201 Created` (`Movimiento`):**

  ```json
  {
    "id": "3fa85f64-5717-4562-b3fc-2c963f66afa6",
    "producto_id": "11111111-1111-4111-8111-111111111111",
    "tipo": "salida",
    "cantidad": 2,
    "saldo_anterior": 20,
    "saldo_posterior": 18,
    "motivo": "Venta en caja",
    "referencia": "VTA-001",
    "actor_id": "20000000-0000-4000-8000-000000000001",
    "creado_en": "2026-12-15T20:05:00Z"
  }
  ```

  _(Nota: en un `ajuste`, `saldo_posterior` queda en el saldo objetivo enviado y
  `cantidad` en la respuesta refleja la variación absoluta.)_

- **Errores (`application/problem+json`):** `400`, `401`, `403`, `404` (producto no
  existe), `409` (sin stock suficiente / versión obsoleta / conflicto de
  `Idempotency-Key`), `422` (payload inválido o falta `version_esperada`), `500`, `503`
  (Productos o PostgreSQL no disponibles).

---

### Formato estándar de error (`ErrorModel`, `application/problem+json`)

```json
{
  "type": "about:blank",
  "title": "Conflict",
  "status": 409,
  "detail": "stock insuficiente",
  "instance": "",
  "errors": null
}
```

---

## 5. Sugerencia específica para el Grupo 4 (`Pingeso-Historial-e-inventario-Grupo-de-desarrollo-4`)

En la revisión de los contratos de la organización `PINGESO-EJECU`, su archivo
`contracts/externos/stock.yaml` aún apunta a una ruta antigua (`/api/existencias`) que
**no coincide** con la API real de STOCK.

Para quedar alineados antes del ensamblaje:

1. Reemplazar `contracts/externos/stock.yaml` por el contrato oficial
   `contracts/openapi.yaml` del repositorio `PINGESO-EJECU/stock_pingeso`.
2. Regenerar su cliente desde ese archivo (`oapi-codegen` / `openapi-typescript`).
3. Actualizar las llamadas para usar las rutas versionadas oficiales:
   - `GET /api/v1/existencias` (listado paginado)
   - `GET /api/v1/existencias/{producto_id}` (existencia puntual)
   - `GET /api/v1/movimientos` (historial de movimientos)
   - `POST /api/v1/movimientos` (si necesitan registrar ajustes/entradas/salidas)
4. Enviar siempre JWT válido con audiencia `stock` y permiso `stock:consultar` (y
   `stock:administrar` o `stock:operar` si realizan escrituras), además de
   `Idempotency-Key` en los `POST` y `X-Request-Id` para trazabilidad.
