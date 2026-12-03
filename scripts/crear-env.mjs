// Crea .env para desarrollo local a partir de .env.example, sólo si todavía no existe.
// Usuario de PostgreSQL "stock" y contraseña aleatoria: cada equipo tiene su propia base
// local, así que ninguna credencial se comparte ni se sube al repositorio.
import { randomBytes } from 'node:crypto'
import { existsSync, readFileSync, writeFileSync } from 'node:fs'

const raiz = new URL('../', import.meta.url)
const destino = new URL('.env', raiz)
const lineasMocks = [
  'COMPOSE_FILE=docker-compose.yaml:docker-compose.mocks.yaml',
  'COMPOSE_PATH_SEPARATOR=:',
]

if (existsSync(destino)) {
  const actual = readFileSync(destino, 'utf8')
  console.log('.env ya existe; no se modifica.')
  if (!/^COMPOSE_FILE=/m.test(actual)) {
    console.log(
      'Para que "docker compose" incluya los mocks sin -f, agregar a .env:\n  ' +
        lineasMocks.join('\n  '),
    )
  }
  process.exit(0)
}

const plantilla = readFileSync(new URL('.env.example', raiz), 'utf8')
for (const marcador of [
  'replace-with-stock-user',
  'replace-with-a-long-random-password',
]) {
  if (!plantilla.includes(marcador)) {
    console.error(`.env.example ya no contiene ${marcador}; revisar este script.`)
    process.exit(1)
  }
}

const contenido = plantilla
  .replaceAll('replace-with-stock-user', 'stock')
  .replaceAll('replace-with-a-long-random-password', randomBytes(24).toString('hex'))

writeFileSync(destino, contenido, { encoding: 'utf8', flag: 'wx', mode: 0o600 })
console.log('.env creado desde .env.example (usuario "stock" y contraseña aleatoria).')
