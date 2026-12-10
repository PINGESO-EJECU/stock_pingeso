// Package store persiste STOCK mediante las consultas generadas por sqlc.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pingeso/stock/apps/api/internal/repository"
	"github.com/pingeso/stock/apps/api/internal/service"
)

type Store struct {
	pool      *pgxpool.Pool
	consultas *repository.Queries
}

var _ service.Almacen = (*Store)(nil)

func Nuevo(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, consultas: repository.New(pool)}
}

func (s *Store) Consultar(ctx context.Context, productoID, ubicacionID string) (service.Existencia, error) {
	fila, err := s.consultas.ConsultarExistencia(ctx, repository.ConsultarExistenciaParams{
		ProductoID: productoID, UbicacionID: ubicacionID,
	})
	if err != nil {
		return service.Existencia{}, traducirError(err)
	}
	return existenciaDesdeValores(fila.ProductoID, fila.UbicacionID, fila.UbicacionNombre, fila.Cantidad, fila.Version, fila.StockMinimo, fila.ActualizadoEn), nil
}

func (s *Store) ConsultarMinimo(ctx context.Context, productoID, ubicacionID string) (*int64, error) {
	minimo, err := s.consultas.ConsultarStockMinimo(ctx, repository.ConsultarStockMinimoParams{
		ProductoID: productoID, UbicacionID: ubicacionID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &minimo, nil
}

func (s *Store) GuardarMinimo(ctx context.Context, actorID, productoID, ubicacionID string, minimo int64) (service.Existencia, error) {
	var resultado service.Existencia
	err := s.leer(ctx, func(consultas *repository.Queries) error {
		return nil
	})
	_ = err
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return service.Existencia{}, err
	}
	defer revertir(tx)
	consultas := s.consultas.WithTx(tx)
	ahora := time.Now().UTC().Truncate(time.Microsecond)
	if _, err := consultas.GuardarStockMinimo(ctx, repository.GuardarStockMinimoParams{
		ProductoID: productoID, UbicacionID: ubicacionID, Minimo: minimo,
		ActorID: actorID, ActualizadoEn: ahora,
	}); err != nil {
		return service.Existencia{}, traducirError(err)
	}
	fila, err := consultas.ConsultarExistencia(ctx, repository.ConsultarExistenciaParams{
		ProductoID: productoID, UbicacionID: ubicacionID,
	})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return service.Existencia{}, err
		}
		ub, errUb := consultas.ObtenerUbicacion(ctx, ubicacionID)
		if errUb != nil {
			return service.Existencia{}, traducirError(errUb)
		}
		m := minimo
		resultado = service.Existencia{
			ProductoID: productoID, UbicacionID: ubicacionID, UbicacionNombre: ub.Nombre,
			Cantidad: 0, Version: 0, StockMinimo: &m, BajoMinimo: 0 < minimo,
		}
	} else {
		resultado = existenciaDesdeValores(fila.ProductoID, fila.UbicacionID, fila.UbicacionNombre, fila.Cantidad, fila.Version, fila.StockMinimo, fila.ActualizadoEn)
	}
	if err := tx.Commit(ctx); err != nil {
		return service.Existencia{}, err
	}
	return resultado, nil
}

func (s *Store) Listar(ctx context.Context, filtro service.Filtro) (service.ResultadoExistencias, error) {
	resultado := service.ResultadoExistencias{Datos: []service.Existencia{}}
	err := s.leer(ctx, func(consultas *repository.Queries) error {
		total, err := consultas.ContarExistencias(ctx, repository.ContarExistenciasParams{
			ProductoID: filtro.ProductoID, UbicacionID: filtro.UbicacionID,
		})
		if err != nil {
			return err
		}
		filas, err := consultas.ListarExistencias(ctx, repository.ListarExistenciasParams{
			ProductoID: filtro.ProductoID, UbicacionID: filtro.UbicacionID,
			Limite: int32(filtro.Limite), Desplazamiento: int32(filtro.Desplazamiento),
		})
		if err != nil {
			return err
		}
		resultado.Total = total
		for _, fila := range filas {
			resultado.Datos = append(resultado.Datos, existenciaDesdeValores(
				fila.ProductoID, fila.UbicacionID, fila.UbicacionNombre,
				fila.Cantidad, fila.Version, fila.StockMinimo, fila.ActualizadoEn,
			))
		}
		return nil
	})
	return resultado, err
}

func (s *Store) ListarBajoMinimo(ctx context.Context, filtro service.Filtro) (service.ResultadoAlertas, error) {
	resultado := service.ResultadoAlertas{Datos: []service.AlertaStockMinimo{}}
	err := s.leer(ctx, func(consultas *repository.Queries) error {
		total, err := consultas.ContarBajoMinimo(ctx, filtro.UbicacionID)
		if err != nil {
			return err
		}
		filas, err := consultas.ListarBajoMinimo(ctx, repository.ListarBajoMinimoParams{
			UbicacionID: filtro.UbicacionID, Limite: int32(filtro.Limite), Desplazamiento: int32(filtro.Desplazamiento),
		})
		if err != nil {
			return err
		}
		resultado.Total = total
		for _, fila := range filas {
			resultado.Datos = append(resultado.Datos, service.AlertaStockMinimo{
				ProductoID: fila.ProductoID, UbicacionID: fila.UbicacionID,
				UbicacionNombre: fila.UbicacionNombre, Cantidad: fila.Cantidad,
				StockMinimo: fila.StockMinimo, Deficit: fila.Deficit,
				Version: fila.Version, ActualizadoEn: fila.ActualizadoEn.UTC(),
			})
		}
		return nil
	})
	return resultado, err
}

func (s *Store) ObtenerUbicacion(ctx context.Context, id string) (service.Ubicacion, error) {
	fila, err := s.consultas.ObtenerUbicacion(ctx, id)
	if err != nil {
		return service.Ubicacion{}, traducirError(err)
	}
	return service.Ubicacion{
		ID: fila.ID, Nombre: fila.Nombre, Tipo: fila.Tipo, Activa: fila.Activa,
		CreadoEn: fila.CreadoEn.UTC(),
	}, nil
}

func (s *Store) ListarUbicaciones(ctx context.Context, soloActivas bool, limite, desplazamiento int) (service.ResultadoUbicaciones, error) {
	resultado := service.ResultadoUbicaciones{Datos: []service.Ubicacion{}}
	err := s.leer(ctx, func(consultas *repository.Queries) error {
		total, err := consultas.ContarUbicaciones(ctx, soloActivas)
		if err != nil {
			return err
		}
		filas, err := consultas.ListarUbicaciones(ctx, repository.ListarUbicacionesParams{
			SoloActivas: soloActivas, Limite: int32(limite), Desplazamiento: int32(desplazamiento),
		})
		if err != nil {
			return err
		}
		resultado.Total = total
		for _, fila := range filas {
			resultado.Datos = append(resultado.Datos, service.Ubicacion{
				ID: fila.ID, Nombre: fila.Nombre, Tipo: fila.Tipo, Activa: fila.Activa,
				CreadoEn: fila.CreadoEn.UTC(),
			})
		}
		return nil
	})
	return resultado, err
}

func (s *Store) CrearUbicacion(ctx context.Context, ub service.Ubicacion) (service.Ubicacion, error) {
	fila, err := s.consultas.CrearUbicacion(ctx, repository.CrearUbicacionParams{
		ID: ub.ID, Nombre: ub.Nombre, Tipo: ub.Tipo, CreadoEn: ub.CreadoEn,
	})
	if err != nil {
		return service.Ubicacion{}, traducirError(err)
	}
	return service.Ubicacion{
		ID: fila.ID, Nombre: fila.Nombre, Tipo: fila.Tipo, Activa: fila.Activa,
		CreadoEn: fila.CreadoEn.UTC(),
	}, nil
}

func (s *Store) ActualizarUbicacion(ctx context.Context, ub service.Ubicacion) (service.Ubicacion, error) {
	fila, err := s.consultas.ActualizarUbicacion(ctx, repository.ActualizarUbicacionParams{
		ID: ub.ID, Nombre: ub.Nombre, Tipo: ub.Tipo, Activa: ub.Activa,
	})
	if err != nil {
		return service.Ubicacion{}, traducirError(err)
	}
	return service.Ubicacion{
		ID: fila.ID, Nombre: fila.Nombre, Tipo: fila.Tipo, Activa: fila.Activa,
		CreadoEn: fila.CreadoEn.UTC(),
	}, nil
}

func (s *Store) Historial(ctx context.Context, filtro service.Filtro) (service.ResultadoMovimientos, error) {
	resultado := service.ResultadoMovimientos{Datos: []service.Movimiento{}}
	err := s.leer(ctx, func(consultas *repository.Queries) error {
		total, err := consultas.ContarMovimientos(ctx, repository.ContarMovimientosParams{
			ProductoID: filtro.ProductoID, UbicacionID: filtro.UbicacionID, Tipo: filtro.Tipo,
		})
		if err != nil {
			return err
		}
		filas, err := consultas.ListarMovimientos(ctx, repository.ListarMovimientosParams{
			ProductoID: filtro.ProductoID, UbicacionID: filtro.UbicacionID, Tipo: filtro.Tipo,
			Limite: int32(filtro.Limite), Desplazamiento: int32(filtro.Desplazamiento),
		})
		if err != nil {
			return err
		}
		resultado.Total = total
		for _, fila := range filas {
			resultado.Datos = append(resultado.Datos, movimientoDesdeFila(fila))
		}
		return nil
	})
	return resultado, err
}

// Ambas consultas de una página ven la misma instantánea, incluso si se
// registran movimientos concurrentes entre el conteo y la lectura de filas.
func (s *Store) leer(ctx context.Context, operacion func(*repository.Queries) error) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer revertir(tx)
	if err := operacion(s.consultas.WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) BuscarMovimiento(ctx context.Context, actorID, clave string) (service.Movimiento, string, error) {
	return buscarMovimiento(ctx, s.consultas, actorID, clave)
}

func buscarMovimiento(ctx context.Context, consultas *repository.Queries, actorID, clave string) (service.Movimiento, string, error) {
	fila, err := consultas.BuscarMovimiento(ctx, repository.BuscarMovimientoParams{
		ActorID: actorID, ClaveIdempotencia: clave,
	})
	if err != nil {
		return service.Movimiento{}, "", traducirError(err)
	}
	movimiento := service.Movimiento{
		ID: fila.ID, ProductoID: fila.ProductoID, UbicacionID: fila.UbicacionID,
		UbicacionRelacionadaID: fila.UbicacionRelacionadaID,
		Tipo:                   fila.Tipo, Cantidad: fila.Cantidad,
		SaldoAnterior: fila.SaldoAnterior, SaldoPosterior: fila.SaldoPosterior,
		Motivo: fila.Motivo, Referencia: fila.Referencia, ActorID: fila.ActorID,
		CreadoEn: fila.CreadoEn.UTC(),
	}
	return movimiento, fila.Huella, nil
}

func (s *Store) BuscarTraslado(ctx context.Context, actorID, clave string) (service.Traslado, string, error) {
	return buscarTraslado(ctx, s.consultas, actorID, clave)
}

func buscarTraslado(ctx context.Context, consultas *repository.Queries, actorID, clave string) (service.Traslado, string, error) {
	fila, err := consultas.BuscarTraslado(ctx, repository.BuscarTrasladoParams{
		ActorID: actorID, ClaveIdempotencia: clave,
	})
	if err != nil {
		return service.Traslado{}, "", traducirError(err)
	}
	sal, err := consultas.ObtenerMovimientoPorID(ctx, fila.MovimientoSalidaID)
	if err != nil {
		return service.Traslado{}, "", traducirError(err)
	}
	ent, err := consultas.ObtenerMovimientoPorID(ctx, fila.MovimientoEntradaID)
	if err != nil {
		return service.Traslado{}, "", traducirError(err)
	}
	return service.Traslado{
		ID:                 fila.ID,
		ProductoID:         fila.ProductoID,
		UbicacionOrigenID:  fila.UbicacionOrigenID,
		UbicacionDestinoID: fila.UbicacionDestinoID,
		Cantidad:           fila.Cantidad,
		Motivo:             fila.Motivo,
		Referencia:         fila.Referencia,
		ActorID:            fila.ActorID,
		Salida:             movimientoDesdeObtener(sal),
		Entrada:            movimientoDesdeObtener(ent),
		CreadoEn:           fila.CreadoEn.UTC(),
	}, fila.Huella, nil
}

func (s *Store) Ejecutar(ctx context.Context, actorID, clave, huella, productoID, ubicacionID string, operacion func(service.Existencia) (service.Movimiento, error)) (service.Movimiento, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return service.Movimiento{}, err
	}
	defer revertir(tx)
	consultas := s.consultas.WithTx(tx)
	if err := consultas.BloquearIdempotencia(ctx, "stock:"+actorID+":"+clave); err != nil {
		return service.Movimiento{}, err
	}
	anterior, huellaAnterior, err := buscarMovimiento(ctx, consultas, actorID, clave)
	if err == nil {
		if huellaAnterior != huella {
			return service.Movimiento{}, service.ErrConflicto
		}
		return anterior, nil
	}
	if !errors.Is(err, service.ErrNoEncontrado) {
		return service.Movimiento{}, err
	}
	if err := consultas.CrearExistencia(ctx, repository.CrearExistenciaParams{
		ProductoID: productoID, UbicacionID: ubicacionID,
	}); err != nil {
		return service.Movimiento{}, err
	}
	fila, err := consultas.BloquearExistencia(ctx, repository.BloquearExistenciaParams{
		ProductoID: productoID, UbicacionID: ubicacionID,
	})
	if err != nil {
		return service.Movimiento{}, err
	}
	movimiento, err := operacion(service.Existencia{
		ProductoID: fila.ProductoID, UbicacionID: fila.UbicacionID,
		Cantidad: fila.Cantidad, Version: fila.Version, ActualizadoEn: fila.ActualizadoEn.UTC(),
	})
	if err != nil {
		return service.Movimiento{}, err
	}
	if err := persistirMovimiento(ctx, consultas, movimiento, clave, huella); err != nil {
		return service.Movimiento{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return service.Movimiento{}, err
	}
	return movimiento, nil
}

func (s *Store) EjecutarTraslado(ctx context.Context, actorID, clave, huella string, solicitud service.SolicitudTraslado, operacion func(service.Existencia, service.Existencia) (service.Traslado, error)) (service.Traslado, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return service.Traslado{}, err
	}
	defer revertir(tx)
	consultas := s.consultas.WithTx(tx)
	if err := consultas.BloquearIdempotencia(ctx, "stock:traslado:"+actorID+":"+clave); err != nil {
		return service.Traslado{}, err
	}
	anterior, huellaAnterior, err := buscarTraslado(ctx, consultas, actorID, clave)
	if err == nil {
		if huellaAnterior != huella {
			return service.Traslado{}, service.ErrConflicto
		}
		return anterior, nil
	}
	if !errors.Is(err, service.ErrNoEncontrado) {
		return service.Traslado{}, err
	}
	for _, ub := range []string{solicitud.UbicacionOrigenID, solicitud.UbicacionDestinoID} {
		if err := consultas.CrearExistencia(ctx, repository.CrearExistenciaParams{
			ProductoID: solicitud.ProductoID, UbicacionID: ub,
		}); err != nil {
			return service.Traslado{}, err
		}
	}
	// Orden determinístico de bloqueo para evitar interbloqueos entre traslados opuestos.
	primeraUb, segundaUb := solicitud.UbicacionOrigenID, solicitud.UbicacionDestinoID
	if segundaUb < primeraUb {
		primeraUb, segundaUb = segundaUb, primeraUb
	}
	f1, err := consultas.BloquearExistencia(ctx, repository.BloquearExistenciaParams{ProductoID: solicitud.ProductoID, UbicacionID: primeraUb})
	if err != nil {
		return service.Traslado{}, err
	}
	f2, err := consultas.BloquearExistencia(ctx, repository.BloquearExistenciaParams{ProductoID: solicitud.ProductoID, UbicacionID: segundaUb})
	if err != nil {
		return service.Traslado{}, err
	}
	filaOrigen, filaDestino := f1, f2
	if primeraUb != solicitud.UbicacionOrigenID {
		filaOrigen, filaDestino = f2, f1
	}
	traslado, err := operacion(
		service.Existencia{ProductoID: filaOrigen.ProductoID, UbicacionID: filaOrigen.UbicacionID, Cantidad: filaOrigen.Cantidad, Version: filaOrigen.Version, ActualizadoEn: filaOrigen.ActualizadoEn.UTC()},
		service.Existencia{ProductoID: filaDestino.ProductoID, UbicacionID: filaDestino.UbicacionID, Cantidad: filaDestino.Cantidad, Version: filaDestino.Version, ActualizadoEn: filaDestino.ActualizadoEn.UTC()},
	)
	if err != nil {
		return service.Traslado{}, err
	}
	if err := persistirMovimiento(ctx, consultas, traslado.Salida, "traslado:"+traslado.ID+":s", huella); err != nil {
		return service.Traslado{}, err
	}
	if err := persistirMovimiento(ctx, consultas, traslado.Entrada, "traslado:"+traslado.ID+":e", huella); err != nil {
		return service.Traslado{}, err
	}
	if err := consultas.InsertarTraslado(ctx, repository.InsertarTrasladoParams{
		ID: traslado.ID, ProductoID: traslado.ProductoID,
		UbicacionOrigenID: traslado.UbicacionOrigenID, UbicacionDestinoID: traslado.UbicacionDestinoID,
		Cantidad: traslado.Cantidad, Motivo: traslado.Motivo, Referencia: traslado.Referencia,
		ActorID: actorID, ClaveIdempotencia: clave, Huella: huella,
		MovimientoSalidaID: traslado.Salida.ID, MovimientoEntradaID: traslado.Entrada.ID,
		CreadoEn: traslado.CreadoEn,
	}); err != nil {
		return service.Traslado{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return service.Traslado{}, err
	}
	return traslado, nil
}

func persistirMovimiento(ctx context.Context, consultas *repository.Queries, m service.Movimiento, clave, huella string) error {
	if err := consultas.ActualizarExistencia(ctx, repository.ActualizarExistenciaParams{
		Cantidad: m.SaldoPosterior, ActualizadoEn: m.CreadoEn, ProductoID: m.ProductoID, UbicacionID: m.UbicacionID,
	}); err != nil {
		return err
	}
	if err := consultas.InsertarMovimiento(ctx, repository.InsertarMovimientoParams{
		ID: m.ID, ProductoID: m.ProductoID, UbicacionID: m.UbicacionID,
		UbicacionRelacionadaID: m.UbicacionRelacionadaID,
		Tipo:                   m.Tipo, Cantidad: m.Cantidad,
		SaldoAnterior: m.SaldoAnterior, SaldoPosterior: m.SaldoPosterior,
		Motivo: m.Motivo, Referencia: m.Referencia, ActorID: m.ActorID,
		ClaveIdempotencia: clave, Huella: huella, CreadoEn: m.CreadoEn,
	}); err != nil {
		return err
	}
	return consultas.InsertarAuditoria(ctx, m.ID)
}

func existenciaDesdeValores(productoID, ubicacionID, ubicacionNombre string, cantidad, version int64, stockMinimo pgtype.Int8, actualizadoEn time.Time) service.Existencia {
	var minPtr *int64
	bajoMinimo := false
	if stockMinimo.Valid {
		v := stockMinimo.Int64
		minPtr = &v
		bajoMinimo = cantidad < v
	}
	return service.Existencia{
		ProductoID: productoID, UbicacionID: ubicacionID, UbicacionNombre: ubicacionNombre,
		Cantidad: cantidad, Version: version, StockMinimo: minPtr, BajoMinimo: bajoMinimo,
		ActualizadoEn: actualizadoEn.UTC(),
	}
}

func movimientoDesdeFila(fila repository.ListarMovimientosRow) service.Movimiento {
	return service.Movimiento{
		ID: fila.ID, ProductoID: fila.ProductoID, UbicacionID: fila.UbicacionID,
		UbicacionRelacionadaID: fila.UbicacionRelacionadaID,
		Tipo:                   fila.Tipo, Cantidad: fila.Cantidad,
		SaldoAnterior: fila.SaldoAnterior, SaldoPosterior: fila.SaldoPosterior,
		Motivo: fila.Motivo, Referencia: fila.Referencia, ActorID: fila.ActorID,
		CreadoEn: fila.CreadoEn.UTC(),
	}
}

func movimientoDesdeObtener(fila repository.ObtenerMovimientoPorIDRow) service.Movimiento {
	return service.Movimiento{
		ID: fila.ID, ProductoID: fila.ProductoID, UbicacionID: fila.UbicacionID,
		UbicacionRelacionadaID: fila.UbicacionRelacionadaID,
		Tipo:                   fila.Tipo, Cantidad: fila.Cantidad,
		SaldoAnterior: fila.SaldoAnterior, SaldoPosterior: fila.SaldoPosterior,
		Motivo: fila.Motivo, Referencia: fila.Referencia, ActorID: fila.ActorID,
		CreadoEn: fila.CreadoEn.UTC(),
	}
}

func traducirError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return service.ErrNoEncontrado
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return service.ErrConflicto
	}
	return err
}

func revertir(tx pgx.Tx) {
	ctx, cancelar := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelar()
	_ = tx.Rollback(ctx)
}
