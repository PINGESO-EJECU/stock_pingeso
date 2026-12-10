import crearCliente from 'openapi-fetch'
import type { paths } from '../../generado/api'
import { exigirRespuesta, type TipoMovimiento } from '../compartido/tipos'

export function crearApiHistorial(apiBaseUrl: string) {
  const cliente = crearCliente<paths>({ baseUrl: apiBaseUrl, credentials: 'include' })
  return {
    async listar(
      productoId: string,
      tipo: TipoMovimiento | '',
      desplazamiento: number,
      ubicacionId = '',
    ) {
      return exigirRespuesta(
        await cliente.GET('/api/v2/movimientos', {
          params: {
            query: {
              limite: 10,
              desplazamiento,
              ...(productoId ? { producto_id: productoId } : {}),
              ...(tipo ? { tipo } : {}),
              ...(ubicacionId ? { ubicacion_id: ubicacionId } : {}),
            },
          },
          signal: AbortSignal.timeout(5000),
        }),
      )
    },
  }
}
