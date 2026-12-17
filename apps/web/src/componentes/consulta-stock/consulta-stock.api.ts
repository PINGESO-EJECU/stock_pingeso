import crearCliente from 'openapi-fetch'
import type { paths } from '../../generado/api'
import { exigirRespuesta } from '../compartido/tipos'

export function crearApiConsulta(apiBaseUrl: string) {
  const cliente = crearCliente<paths>({ baseUrl: apiBaseUrl, credentials: 'include' })
  return {
    async listar(desplazamiento = 0, ubicacionId = '') {
      return exigirRespuesta(
        await cliente.GET('/api/v2/existencias', {
          params: {
            query: {
              limite: 10,
              desplazamiento,
              ...(ubicacionId ? { ubicacion_id: ubicacionId } : {}),
            },
          },
          signal: AbortSignal.timeout(5000),
        }),
      )
    },
    async listarBajoMinimo(desplazamiento = 0, ubicacionId = '') {
      return exigirRespuesta(
        await cliente.GET('/api/v1/existencias/bajo-minimo', {
          params: {
            query: {
              limite: 10,
              desplazamiento,
              ...(ubicacionId ? { ubicacion_id: ubicacionId } : {}),
            },
          },
          signal: AbortSignal.timeout(5000),
        }),
      )
    },
    async consultar(productoId: string, ubicacionId = '') {
      return exigirRespuesta(
        await cliente.GET('/api/v2/existencias/{producto_id}', {
          params: {
            path: { producto_id: productoId },
            query: ubicacionId ? { ubicacion_id: ubicacionId } : undefined,
          },
          signal: AbortSignal.timeout(5000),
        }),
      )
    },
  }
}
