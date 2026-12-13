# Integración de Stock (grupo 8) con Catálogo (grupo 2)

Cómo levantar Stock junto a Productos (grupo 3) en una máquina de desarrollo y qué debe usar Catálogo
para consultar existencias. Cada integrante prueba en su propia máquina: Catálogo clona este repositorio
y levanta Stock localmente. Los servicios publican solo en `127.0.0.1` (DAS, sección 4).

## Puertos

Catálogo usa 5120 y 5121, los mismos que Stock por defecto. Para probar en la misma máquina se publican
otros puertos del host; dentro del contenedor la API sigue en 8080.

| Servicio                | Variable           | Por defecto | Prueba con Catálogo |
| ----------------------- | ------------------ | ----------- | ------------------- |
| Web de Stock            | `STOCK_WEB_PORT`   | 5120        | 5180                |
| API de Stock            | `STOCK_API_PORT`   | 5121        | 5181                |
| Mocks de Identidad (\*) | `STOCK_MOCKS_PORT` | 5129        | 5189                |

(\*) Solo desarrollo local. Productos publica su API en 5131.

## 1. Levantar Stock

```sh
git clone https://github.com/PINGESO-EJECU/stock_pingeso && cd stock_pingeso
pnpm install
pnpm env:crear            # crea .env con una clave aleatoria; no se sube a git
printf '\nSTOCK_WEB_PORT=5180\nSTOCK_API_PORT=5181\nSTOCK_MOCKS_PORT=5189\n' >> .env
sed -i '/^FRONTEND_URL=/d' .env      # el origen CORS sigue a STOCK_WEB_PORT
docker compose up -d --build
curl -s http://127.0.0.1:5181/readyz
```

Con la configuración por defecto, `docker compose` incluye los mocks de Identidad y Productos
(`docker-compose.mocks.yaml`). Ver `docs/mocks.md`.

## 2. Conectar con el Productos real

Stock valida cada `producto_id` contra `GET /api/productos/{id}` del contrato oficial del grupo 3
(`contracts/externos/productos.yaml`, extracto del contrato de `PINGESO-EJECU/ejecu-productos`).

```sh
git clone https://github.com/PINGESO-EJECU/ejecu-productos && cd ejecu-productos
cp .env.example .env     # completar POSTGRES_USER, POSTGRES_PASSWORD y POSTGRES_DB
docker compose up --build -d
curl -s http://127.0.0.1:5131/healthz
```

Después, en el repositorio de Stock:

```sh
export COMPOSE_FILE=docker-compose.yaml:docker-compose.mocks.yaml:docker-compose.productos-real.yaml
docker compose up -d --build
```

`docker-compose.productos-real.yaml` une el backend de Stock a la red de Productos
(`ejecu-productos_default`) y apunta `PRODUCTOS_URL` a `http://ejecu-productos-backend-1:8080`.
Si clonaste Productos en una carpeta con otro nombre, ajusta el nombre del contenedor y de la red.
Ambos proyectos tienen servicios llamados `postgres` y `backend`; por eso la base de Stock se alcanza
con el alias `stock-postgres` y nunca con el nombre genérico.

## 3. Autenticación

Stock valida el JWT con JWKS y no relaja ninguna comprobación.

| Variable        | Qué debe valer                                                |
| --------------- | ------------------------------------------------------------- |
| `AUTH_JWKS_URL` | JWKS de Identidad (`/.well-known/jwks.json`)                  |
| `AUTH_ISSUER`   | Igual al claim `iss` (Identidad real: `base-tecnica-grupo6`)  |
| `AUTH_AUDIENCE` | `stock` (Identidad lo incluye en `aud`)                       |
| Token           | `Authorization: Bearer <JWT>` o cookie `sesion`               |
| Claims          | `iss`, `aud`, `sub` (UUID), `exp`, `iat` y `permisos` (lista) |
| Algoritmos      | `EdDSA` o `RS256`                                             |

Permisos que usa Stock:

| Operación                                 | Permiso             |
| ----------------------------------------- | ------------------- |
| Listar y consultar existencias, historial | `stock:consultar`   |
| Registrar entrada o salida                | `stock:operar`      |
| Registrar ajuste                          | `stock:administrar` |

**Catálogo necesita `stock:consultar`** en el token del usuario cuyo JWT reenvía a Stock.

En desarrollo local, el servicio `mocks` emite tokens con emisor `http://identidad-mock` y audiencia
`stock`: `GET http://127.0.0.1:5189/dev/token?perfil=admin|operacion|consulta`.

## 4. Prueba conjunta

```sh
TOKEN=$(curl -s "http://127.0.0.1:5189/dev/token?perfil=admin")
CLAVE="prueba-$(date +%s)"

# 1) Departamentos y categorías sembrados en Productos
curl -s http://127.0.0.1:5131/api/departamentos
curl -s http://127.0.0.1:5131/api/categorias

# 2) Crear un producto real (usar ids de los listados anteriores)
curl -s -X POST http://127.0.0.1:5131/api/productos \
  -H "Content-Type: application/json" \
  -d '{"nombre":"Café molido 1 kg (prueba)","departamento_id":"<id>","categoria_ids":["<id>"],
       "costo_unitario":12990,"precio_venta":15990,"tipo_impuesto":"IVA","permite_venta":true}'
# anotar el "id" devuelto: PRODUCTO_ID

# 3) Registrar existencias en Stock
curl -s -X POST http://127.0.0.1:5181/api/v1/movimientos \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -H "Idempotency-Key: $CLAVE" \
  -d '{"producto_id":"<PRODUCTO_ID>","tipo":"entrada","cantidad":25,
       "motivo":"Prueba integración Catálogo","referencia":"INT-001"}'

# 4) Lo que consume Catálogo (perfil con solo stock:consultar)
TOKEN=$(curl -s "http://127.0.0.1:5189/dev/token?perfil=consulta")
curl -s "http://127.0.0.1:5181/api/v1/existencias?limite=20" -H "Authorization: Bearer $TOKEN"
curl -s http://127.0.0.1:5181/api/v1/existencias/<PRODUCTO_ID> -H "Authorization: Bearer $TOKEN"
```

Casos de rechazo:

| Caso                                          | Respuesta esperada |
| --------------------------------------------- | ------------------ |
| Sin token                                     | 401                |
| Registrar movimiento con el perfil `consulta` | 403                |
| `producto_id` que no existe en Productos      | 404                |
| Productos no disponible                       | 503                |
| Misma `Idempotency-Key` con otro contenido    | 409                |

Los `id` de productos los asigna Productos al crearlos, por lo que cada máquina obtiene los suyos.
En la prueba de referencia se registraron 25 unidades de un producto creado en el Productos real.

## 5. Qué consume Catálogo

- `GET /api/v1/existencias?limite=&desplazamiento=` devuelve `{datos, total}` solo con productos que ya
  tienen movimientos.
- `GET /api/v1/existencias/{producto_id}` devuelve `cantidad`, `version` y `actualizado_en`; un producto
  válido sin movimientos responde cantidad 0.
- El contrato público está en `contracts/openapi.yaml` y la documentación en `/api/docs` (modos `dev` y `test`).

## 6. Integración con Base técnica (grupo 6)

Estado: **resuelto**. Probado el 12 de diciembre de 2026 con la Identidad real de G6 (URL provisoria).

- El claim `aud` incluye `stock`, por lo que `AUTH_AUDIENCE=stock`.
- Los permisos `stock:consultar`, `stock:operar` y `stock:administrar` están asignados a los roles.
- Compatible: `iss = base-tecnica-grupo6`, `sub` UUID, claim `permisos` como lista y firma EdDSA con JWKS.

Configuración de Stock para usar la Identidad real:

```sh
AUTH_JWKS_URL=<URL de Identidad>/.well-known/jwks.json
AUTH_ISSUER=base-tecnica-grupo6
AUTH_AUDIENCE=stock
```

Resultados de la prueba con login real:

| Perfil        | Acción                | Resultado |
| ------------- | --------------------- | --------- |
| Sin token     | Consultar existencias | 401       |
| Administrador | Consultar existencias | 200       |
| Auditor       | Consultar existencias | 200       |
| Auditor       | Registrar entrada     | 403       |
| Operador      | Registrar entrada     | 201       |
| Operador      | Registrar ajuste      | 403       |

La URL de Identidad usada en la prueba es provisoria. Cuando G6 entregue una estable, solo hay que
actualizar `AUTH_JWKS_URL`.
