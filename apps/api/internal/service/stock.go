// Package service contiene las reglas de STOCK, sin dependencias de HTTP ni SQL.
package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	CantidadMaxima       int64 = 1_000_000_000
	UbicacionPrincipalID       = "00000000-0000-4000-8000-000000000001"
)

var (
	ErrNoEncontrado = errors.New("recurso no encontrado")
	ErrSinStock     = errors.New("stock insuficiente")
	ErrConflicto    = errors.New("clave de idempotencia reutilizada con otro contenido")
	ErrVersion      = errors.New("la existencia cambió; consulte su versión actual")
	ErrProveedor    = errors.New("el catálogo de Productos no está disponible")
	ErrInvalido     = errors.New("solicitud inválida")
)

type Opciones struct {
	PermitirSaldoNegativo bool
}

type ConfiguracionServicio struct {
	PermitirSaldoNegativo bool `json:"permitir_saldo_negativo"`
}

type Ubicacion struct {
	ID       string    `json:"id"`
	Nombre   string    `json:"nombre"`
	Tipo     string    `json:"tipo"`
	Activa   bool      `json:"activa"`
	CreadoEn time.Time `json:"creado_en"`
}

type ResultadoUbicaciones struct {
	Datos []Ubicacion `json:"datos"`
	Total int64       `json:"total"`
}

type SolicitudUbicacion struct {
	Nombre string `json:"nombre"`
	Tipo   string `json:"tipo"`
}

type SolicitudActualizacionUbicacion struct {
	Nombre *string `json:"nombre,omitempty"`
	Tipo   *string `json:"tipo,omitempty"`
	Activa *bool   `json:"activa,omitempty"`
}

type Existencia struct {
	ProductoID      string    `json:"producto_id"`
	UbicacionID     string    `json:"ubicacion_id"`
	UbicacionNombre string    `json:"ubicacion_nombre"`
	Cantidad        int64     `json:"cantidad"`
	Version         int64     `json:"version"`
	StockMinimo     *int64    `json:"stock_minimo,omitempty"`
	BajoMinimo      bool      `json:"bajo_minimo"`
	ActualizadoEn   time.Time `json:"actualizado_en"`
}

type AlertaStockMinimo struct {
	ProductoID      string    `json:"producto_id"`
	UbicacionID     string    `json:"ubicacion_id"`
	UbicacionNombre string    `json:"ubicacion_nombre"`
	Cantidad        int64     `json:"cantidad"`
	StockMinimo     int64     `json:"stock_minimo"`
	Deficit         int64     `json:"deficit"`
	Version         int64     `json:"version"`
	ActualizadoEn   time.Time `json:"actualizado_en"`
}

type ResultadoAlertas struct {
	Datos []AlertaStockMinimo `json:"datos"`
	Total int64               `json:"total"`
}

type SolicitudStockMinimo struct {
	UbicacionID string `json:"ubicacion_id,omitempty"`
	Minimo      int64  `json:"minimo"`
}

type Movimiento struct {
	ID                     string    `json:"id"`
	ProductoID             string    `json:"producto_id"`
	UbicacionID            string    `json:"ubicacion_id"`
	UbicacionRelacionadaID string    `json:"ubicacion_relacionada_id,omitempty"`
	Tipo                   string    `json:"tipo"`
	Cantidad               int64     `json:"cantidad"`
	SaldoAnterior          int64     `json:"saldo_anterior"`
	SaldoPosterior         int64     `json:"saldo_posterior"`
	Motivo                 string    `json:"motivo"`
	Referencia             string    `json:"referencia"`
	ActorID                string    `json:"actor_id"`
	CreadoEn               time.Time `json:"creado_en"`
}

// En un ajuste Cantidad es el saldo final deseado (incluso cero o negativo si la instancia lo permite).
// En el movimiento resultante Cantidad siempre expresa la variación absoluta.
type SolicitudMovimiento struct {
	ProductoID      string `json:"producto_id"`
	UbicacionID     string `json:"ubicacion_id,omitempty"`
	Tipo            string `json:"tipo"`
	Cantidad        int64  `json:"cantidad"`
	VersionEsperada *int64 `json:"version_esperada,omitempty"`
	Motivo          string `json:"motivo"`
	Referencia      string `json:"referencia"`
}

type SolicitudTraslado struct {
	ProductoID         string `json:"producto_id"`
	UbicacionOrigenID  string `json:"ubicacion_origen_id"`
	UbicacionDestinoID string `json:"ubicacion_destino_id"`
	Cantidad           int64  `json:"cantidad"`
	Motivo             string `json:"motivo"`
	Referencia         string `json:"referencia"`
}

type Traslado struct {
	ID                 string     `json:"id"`
	ProductoID         string     `json:"producto_id"`
	UbicacionOrigenID  string     `json:"ubicacion_origen_id"`
	UbicacionDestinoID string     `json:"ubicacion_destino_id"`
	Cantidad           int64      `json:"cantidad"`
	Motivo             string     `json:"motivo"`
	Referencia         string     `json:"referencia"`
	ActorID            string     `json:"actor_id"`
	Salida             Movimiento `json:"salida"`
	Entrada            Movimiento `json:"entrada"`
	CreadoEn           time.Time  `json:"creado_en"`
}

type Filtro struct {
	ProductoID     string
	UbicacionID    string
	Tipo           string
	Limite         int
	Desplazamiento int
}

type ResultadoMovimientos struct {
	Datos []Movimiento `json:"datos"`
	Total int64        `json:"total"`
}

type ResultadoExistencias struct {
	Datos []Existencia `json:"datos"`
	Total int64        `json:"total"`
}

// Almacen ejecuta las operaciones de dominio con bloqueos adecuados y persiste
// su resultado junto con auditoría e idempotencia, en una sola transacción.
type Almacen interface {
	Consultar(context.Context, string, string) (Existencia, error)
	ConsultarMinimo(context.Context, string, string) (*int64, error)
	GuardarMinimo(context.Context, string, string, string, int64) (Existencia, error)
	Listar(context.Context, Filtro) (ResultadoExistencias, error)
	ListarBajoMinimo(context.Context, Filtro) (ResultadoAlertas, error)
	Historial(context.Context, Filtro) (ResultadoMovimientos, error)
	ObtenerUbicacion(context.Context, string) (Ubicacion, error)
	ListarUbicaciones(context.Context, bool, int, int) (ResultadoUbicaciones, error)
	CrearUbicacion(context.Context, Ubicacion) (Ubicacion, error)
	ActualizarUbicacion(context.Context, Ubicacion) (Ubicacion, error)
	BuscarMovimiento(context.Context, string, string) (Movimiento, string, error)
	BuscarTraslado(context.Context, string, string) (Traslado, string, error)
	Ejecutar(context.Context, string, string, string, string, string, func(Existencia) (Movimiento, error)) (Movimiento, error)
	EjecutarTraslado(context.Context, string, string, string, SolicitudTraslado, func(Existencia, Existencia) (Traslado, error)) (Traslado, error)
}

type Catalogo interface {
	Existe(context.Context, string) error
}

type Servicio struct {
	almacen               Almacen
	catalogo              Catalogo
	permitirSaldoNegativo bool
}

func Nuevo(almacen Almacen, catalogo Catalogo, opciones ...Opciones) *Servicio {
	var cfg Opciones
	if len(opciones) > 0 {
		cfg = opciones[0]
	}
	return &Servicio{
		almacen:               almacen,
		catalogo:              catalogo,
		permitirSaldoNegativo: cfg.PermitirSaldoNegativo,
	}
}

func (s *Servicio) Configuracion() ConfiguracionServicio {
	return ConfiguracionServicio{PermitirSaldoNegativo: s.permitirSaldoNegativo}
}

func (s *Servicio) Consultar(ctx context.Context, productoID, ubicacionID string) (Existencia, error) {
	id, err := normalizarUUID(productoID)
	if err != nil {
		return Existencia{}, err
	}
	ubID, err := normalizarUbicacionOPrincipal(ubicacionID)
	if err != nil {
		return Existencia{}, err
	}
	ubicacion, err := s.almacen.ObtenerUbicacion(ctx, ubID)
	if err != nil {
		return Existencia{}, err
	}
	existencia, err := s.almacen.Consultar(ctx, id, ubID)
	if !errors.Is(err, ErrNoEncontrado) {
		return existencia, err
	}
	if err := s.catalogo.Existe(ctx, id); err != nil {
		return Existencia{}, err
	}
	minimo, err := s.almacen.ConsultarMinimo(ctx, id, ubID)
	if err != nil {
		return Existencia{}, err
	}
	bajoMinimo := minimo != nil && 0 < *minimo
	return Existencia{
		ProductoID:      id,
		UbicacionID:     ubID,
		UbicacionNombre: ubicacion.Nombre,
		StockMinimo:     minimo,
		BajoMinimo:      bajoMinimo,
	}, nil
}

func (s *Servicio) Listar(ctx context.Context, filtro Filtro) (ResultadoExistencias, error) {
	filtro, err := normalizarFiltro(filtro)
	if err != nil {
		return ResultadoExistencias{}, err
	}
	if filtro.Tipo != "" {
		return ResultadoExistencias{}, fmt.Errorf("%w: el listado de existencias no filtra por tipo", ErrInvalido)
	}
	return s.almacen.Listar(ctx, filtro)
}

func (s *Servicio) ListarBajoMinimo(ctx context.Context, filtro Filtro) (ResultadoAlertas, error) {
	filtro, err := normalizarFiltro(filtro)
	if err != nil {
		return ResultadoAlertas{}, err
	}
	if filtro.Tipo != "" || filtro.ProductoID != "" {
		return ResultadoAlertas{}, fmt.Errorf("%w: el listado bajo mínimo solo filtra por ubicación", ErrInvalido)
	}
	return s.almacen.ListarBajoMinimo(ctx, filtro)
}

func (s *Servicio) ConfigurarMinimo(ctx context.Context, actorID, productoID string, solicitud SolicitudStockMinimo) (Existencia, error) {
	actor, err := normalizarUUID(actorID)
	if err != nil {
		return Existencia{}, err
	}
	id, err := normalizarUUID(productoID)
	if err != nil {
		return Existencia{}, err
	}
	ubID, err := normalizarUbicacionOPrincipal(solicitud.UbicacionID)
	if err != nil {
		return Existencia{}, err
	}
	if solicitud.Minimo < 0 || solicitud.Minimo > CantidadMaxima {
		return Existencia{}, fmt.Errorf("%w: el stock mínimo debe estar entre 0 y %d", ErrInvalido, CantidadMaxima)
	}
	if _, err := s.almacen.ObtenerUbicacion(ctx, ubID); err != nil {
		return Existencia{}, err
	}
	if err := s.catalogo.Existe(ctx, id); err != nil {
		return Existencia{}, err
	}
	return s.almacen.GuardarMinimo(ctx, actor, id, ubID, solicitud.Minimo)
}

func (s *Servicio) ListarUbicaciones(ctx context.Context, soloActivas bool, limite, desplazamiento int) (ResultadoUbicaciones, error) {
	filtro, err := normalizarFiltro(Filtro{Limite: limite, Desplazamiento: desplazamiento})
	if err != nil {
		return ResultadoUbicaciones{}, err
	}
	return s.almacen.ListarUbicaciones(ctx, soloActivas, filtro.Limite, filtro.Desplazamiento)
}

func (s *Servicio) CrearUbicacion(ctx context.Context, solicitud SolicitudUbicacion) (Ubicacion, error) {
	nombre := strings.TrimSpace(solicitud.Nombre)
	if !utf8.ValidString(nombre) || strings.ContainsRune(nombre, 0) ||
		utf8.RuneCountInString(nombre) < 2 || utf8.RuneCountInString(nombre) > 120 {
		return Ubicacion{}, fmt.Errorf("%w: el nombre de ubicación debe tener entre 2 y 120 caracteres", ErrInvalido)
	}
	tipo := strings.TrimSpace(solicitud.Tipo)
	if tipo == "" {
		tipo = "bodega"
	}
	if !tipoUbicacionValido(tipo) {
		return Ubicacion{}, fmt.Errorf("%w: tipo de ubicación no permitido", ErrInvalido)
	}
	id, err := nuevoUUID()
	if err != nil {
		return Ubicacion{}, err
	}
	return s.almacen.CrearUbicacion(ctx, Ubicacion{
		ID:       id,
		Nombre:   nombre,
		Tipo:     tipo,
		Activa:   true,
		CreadoEn: time.Now().UTC().Truncate(time.Microsecond),
	})
}

func (s *Servicio) ActualizarUbicacion(ctx context.Context, ubicacionID string, solicitud SolicitudActualizacionUbicacion) (Ubicacion, error) {
	id, err := normalizarUUID(ubicacionID)
	if err != nil {
		return Ubicacion{}, err
	}
	actual, err := s.almacen.ObtenerUbicacion(ctx, id)
	if err != nil {
		return Ubicacion{}, err
	}
	if solicitud.Nombre != nil {
		nombre := strings.TrimSpace(*solicitud.Nombre)
		if !utf8.ValidString(nombre) || strings.ContainsRune(nombre, 0) ||
			utf8.RuneCountInString(nombre) < 2 || utf8.RuneCountInString(nombre) > 120 {
			return Ubicacion{}, fmt.Errorf("%w: el nombre de ubicación debe tener entre 2 y 120 caracteres", ErrInvalido)
		}
		actual.Nombre = nombre
	}
	if solicitud.Tipo != nil {
		tipo := strings.TrimSpace(*solicitud.Tipo)
		if !tipoUbicacionValido(tipo) {
			return Ubicacion{}, fmt.Errorf("%w: tipo de ubicación no permitido", ErrInvalido)
		}
		actual.Tipo = tipo
	}
	if solicitud.Activa != nil {
		if id == UbicacionPrincipalID && !*solicitud.Activa {
			return Ubicacion{}, fmt.Errorf("%w: la ubicación principal no se puede desactivar", ErrInvalido)
		}
		actual.Activa = *solicitud.Activa
	}
	return s.almacen.ActualizarUbicacion(ctx, actual)
}

func (s *Servicio) Historial(ctx context.Context, filtro Filtro) (ResultadoMovimientos, error) {
	filtro, err := normalizarFiltro(filtro)
	if err != nil {
		return ResultadoMovimientos{}, err
	}
	return s.almacen.Historial(ctx, filtro)
}

func (s *Servicio) Mover(ctx context.Context, actorID, clave string, solicitud SolicitudMovimiento) (Movimiento, error) {
	actorID, solicitud, err := s.validarMovimiento(actorID, clave, solicitud)
	if err != nil {
		return Movimiento{}, err
	}
	huella, err := huellaSolicitud(solicitud)
	if err != nil {
		return Movimiento{}, err
	}
	// Un reintento confirmado debe poder responder aunque Productos esté caído.
	anterior, huellaAnterior, err := s.almacen.BuscarMovimiento(ctx, actorID, clave)
	if err == nil {
		if huellaAnterior != huella {
			return Movimiento{}, ErrConflicto
		}
		return anterior, nil
	}
	if !errors.Is(err, ErrNoEncontrado) {
		return Movimiento{}, err
	}
	ubicacion, err := s.almacen.ObtenerUbicacion(ctx, solicitud.UbicacionID)
	if err != nil {
		return Movimiento{}, err
	}
	if !ubicacion.Activa {
		return Movimiento{}, fmt.Errorf("%w: la ubicación está inactiva", ErrInvalido)
	}
	if err := s.catalogo.Existe(ctx, solicitud.ProductoID); err != nil {
		return Movimiento{}, err
	}
	return s.almacen.Ejecutar(ctx, actorID, clave, huella, solicitud.ProductoID, solicitud.UbicacionID, func(actual Existencia) (Movimiento, error) {
		return s.construirMovimiento(actorID, solicitud, actual)
	})
}

func (s *Servicio) Trasladar(ctx context.Context, actorID, clave string, solicitud SolicitudTraslado) (Traslado, error) {
	actorID, solicitud, err := validarTraslado(actorID, clave, solicitud)
	if err != nil {
		return Traslado{}, err
	}
	huella, err := huellaSolicitud(solicitud)
	if err != nil {
		return Traslado{}, err
	}
	anterior, huellaAnterior, err := s.almacen.BuscarTraslado(ctx, actorID, clave)
	if err == nil {
		if huellaAnterior != huella {
			return Traslado{}, ErrConflicto
		}
		return anterior, nil
	}
	if !errors.Is(err, ErrNoEncontrado) {
		return Traslado{}, err
	}
	origen, err := s.almacen.ObtenerUbicacion(ctx, solicitud.UbicacionOrigenID)
	if err != nil {
		return Traslado{}, err
	}
	if !origen.Activa {
		return Traslado{}, fmt.Errorf("%w: la ubicación de origen está inactiva", ErrInvalido)
	}
	destino, err := s.almacen.ObtenerUbicacion(ctx, solicitud.UbicacionDestinoID)
	if err != nil {
		return Traslado{}, err
	}
	if !destino.Activa {
		return Traslado{}, fmt.Errorf("%w: la ubicación de destino está inactiva", ErrInvalido)
	}
	if err := s.catalogo.Existe(ctx, solicitud.ProductoID); err != nil {
		return Traslado{}, err
	}
	return s.almacen.EjecutarTraslado(ctx, actorID, clave, huella, solicitud, func(actualOrigen, actualDestino Existencia) (Traslado, error) {
		return s.construirTraslado(actorID, solicitud, actualOrigen, actualDestino)
	})
}

func (s *Servicio) construirMovimiento(actorID string, solicitud SolicitudMovimiento, actual Existencia) (Movimiento, error) {
	saldo := actual.Cantidad
	switch solicitud.Tipo {
	case "entrada":
		if solicitud.Cantidad > CantidadMaxima-saldo {
			return Movimiento{}, fmt.Errorf("%w: el saldo excedería el máximo permitido", ErrInvalido)
		}
		saldo += solicitud.Cantidad
	case "salida":
		if !s.permitirSaldoNegativo && solicitud.Cantidad > saldo {
			return Movimiento{}, ErrSinStock
		}
		if saldo-solicitud.Cantidad < -CantidadMaxima {
			return Movimiento{}, fmt.Errorf("%w: el saldo excedería el mínimo permitido", ErrInvalido)
		}
		saldo -= solicitud.Cantidad
	case "ajuste":
		if *solicitud.VersionEsperada != actual.Version {
			return Movimiento{}, ErrVersion
		}
		if !s.permitirSaldoNegativo && solicitud.Cantidad < 0 {
			return Movimiento{}, fmt.Errorf("%w: esta instancia no permite saldo negativo", ErrInvalido)
		}
		saldo = solicitud.Cantidad
		if saldo == actual.Cantidad {
			return Movimiento{}, fmt.Errorf("%w: el ajuste debe cambiar la cantidad", ErrInvalido)
		}
	}
	cantidad := saldo - actual.Cantidad
	if cantidad < 0 {
		cantidad = -cantidad
	}
	id, err := nuevoUUID()
	if err != nil {
		return Movimiento{}, err
	}
	return Movimiento{
		ID: id, ProductoID: solicitud.ProductoID, UbicacionID: solicitud.UbicacionID,
		Tipo: solicitud.Tipo, Cantidad: cantidad, SaldoAnterior: actual.Cantidad,
		SaldoPosterior: saldo, Motivo: solicitud.Motivo, Referencia: solicitud.Referencia,
		ActorID: actorID, CreadoEn: time.Now().UTC().Truncate(time.Microsecond),
	}, nil
}

func (s *Servicio) construirTraslado(actorID string, solicitud SolicitudTraslado, actualOrigen, actualDestino Existencia) (Traslado, error) {
	if !s.permitirSaldoNegativo && solicitud.Cantidad > actualOrigen.Cantidad {
		return Traslado{}, ErrSinStock
	}
	nuevoOrigen := actualOrigen.Cantidad - solicitud.Cantidad
	if nuevoOrigen < -CantidadMaxima {
		return Traslado{}, fmt.Errorf("%w: el saldo de origen excedería el mínimo permitido", ErrInvalido)
	}
	if solicitud.Cantidad > CantidadMaxima-actualDestino.Cantidad {
		return Traslado{}, fmt.Errorf("%w: el saldo de destino excedería el máximo permitido", ErrInvalido)
	}
	nuevoDestino := actualDestino.Cantidad + solicitud.Cantidad
	trasladoID, err := nuevoUUID()
	if err != nil {
		return Traslado{}, err
	}
	salidaID, err := nuevoUUID()
	if err != nil {
		return Traslado{}, err
	}
	entradaID, err := nuevoUUID()
	if err != nil {
		return Traslado{}, err
	}
	ahora := time.Now().UTC().Truncate(time.Microsecond)
	salida := Movimiento{
		ID:                     salidaID,
		ProductoID:             solicitud.ProductoID,
		UbicacionID:            solicitud.UbicacionOrigenID,
		UbicacionRelacionadaID: solicitud.UbicacionDestinoID,
		Tipo:                   "salida",
		Cantidad:               solicitud.Cantidad,
		SaldoAnterior:          actualOrigen.Cantidad,
		SaldoPosterior:         nuevoOrigen,
		Motivo:                 solicitud.Motivo,
		Referencia:             solicitud.Referencia,
		ActorID:                actorID,
		CreadoEn:               ahora,
	}
	entrada := Movimiento{
		ID:                     entradaID,
		ProductoID:             solicitud.ProductoID,
		UbicacionID:            solicitud.UbicacionDestinoID,
		UbicacionRelacionadaID: solicitud.UbicacionOrigenID,
		Tipo:                   "entrada",
		Cantidad:               solicitud.Cantidad,
		SaldoAnterior:          actualDestino.Cantidad,
		SaldoPosterior:         nuevoDestino,
		Motivo:                 solicitud.Motivo,
		Referencia:             solicitud.Referencia,
		ActorID:                actorID,
		CreadoEn:               ahora,
	}
	return Traslado{
		ID:                 trasladoID,
		ProductoID:         solicitud.ProductoID,
		UbicacionOrigenID:  solicitud.UbicacionOrigenID,
		UbicacionDestinoID: solicitud.UbicacionDestinoID,
		Cantidad:           solicitud.Cantidad,
		Motivo:             solicitud.Motivo,
		Referencia:         solicitud.Referencia,
		ActorID:            actorID,
		Salida:             salida,
		Entrada:            entrada,
		CreadoEn:           ahora,
	}, nil
}

func (s *Servicio) validarMovimiento(actorID, clave string, solicitud SolicitudMovimiento) (string, SolicitudMovimiento, error) {
	actor, err := normalizarUUID(actorID)
	if err != nil {
		return "", solicitud, err
	}
	producto, err := normalizarUUID(solicitud.ProductoID)
	if err != nil {
		return "", solicitud, err
	}
	ubicacion, err := normalizarUbicacionOPrincipal(solicitud.UbicacionID)
	if err != nil {
		return "", solicitud, err
	}
	if err := validarClave(clave); err != nil {
		return "", solicitud, err
	}
	motivo, referencia, err := validarTextoMovimiento(solicitud.Motivo, solicitud.Referencia)
	if err != nil {
		return "", solicitud, err
	}
	solicitud.ProductoID = producto
	solicitud.UbicacionID = ubicacion
	solicitud.Motivo = motivo
	solicitud.Referencia = referencia
	if !tipoValido(solicitud.Tipo) {
		return "", solicitud, fmt.Errorf("%w: tipo de movimiento no permitido", ErrInvalido)
	}
	if solicitud.Tipo == "ajuste" {
		if solicitud.Cantidad < -CantidadMaxima || solicitud.Cantidad > CantidadMaxima {
			return "", solicitud, fmt.Errorf("%w: cantidad de ajuste fuera de los límites", ErrInvalido)
		}
		if !s.permitirSaldoNegativo && solicitud.Cantidad < 0 {
			return "", solicitud, fmt.Errorf("%w: esta instancia no permite saldo negativo", ErrInvalido)
		}
		if solicitud.VersionEsperada == nil || *solicitud.VersionEsperada < 0 {
			return "", solicitud, fmt.Errorf("%w: el ajuste requiere una versión esperada no negativa", ErrInvalido)
		}
	} else if solicitud.Cantidad < 1 || solicitud.Cantidad > CantidadMaxima {
		return "", solicitud, fmt.Errorf("%w: cantidad fuera de los límites", ErrInvalido)
	}
	return actor, solicitud, nil
}

func validarTraslado(actorID, clave string, solicitud SolicitudTraslado) (string, SolicitudTraslado, error) {
	actor, err := normalizarUUID(actorID)
	if err != nil {
		return "", solicitud, err
	}
	producto, err := normalizarUUID(solicitud.ProductoID)
	if err != nil {
		return "", solicitud, err
	}
	origen, err := normalizarUUID(solicitud.UbicacionOrigenID)
	if err != nil {
		return "", solicitud, err
	}
	destino, err := normalizarUUID(solicitud.UbicacionDestinoID)
	if err != nil {
		return "", solicitud, err
	}
	if origen == destino {
		return "", solicitud, fmt.Errorf("%w: el origen y destino del traslado deben ser distintos", ErrInvalido)
	}
	if err := validarClave(clave); err != nil {
		return "", solicitud, err
	}
	motivo, referencia, err := validarTextoMovimiento(solicitud.Motivo, solicitud.Referencia)
	if err != nil {
		return "", solicitud, err
	}
	if solicitud.Cantidad < 1 || solicitud.Cantidad > CantidadMaxima {
		return "", solicitud, fmt.Errorf("%w: cantidad de traslado fuera de los límites", ErrInvalido)
	}
	solicitud.ProductoID = producto
	solicitud.UbicacionOrigenID = origen
	solicitud.UbicacionDestinoID = destino
	solicitud.Motivo = motivo
	solicitud.Referencia = referencia
	return actor, solicitud, nil
}

func validarClave(clave string) error {
	if len(clave) < 8 || len(clave) > 128 {
		return fmt.Errorf("%w: la clave de idempotencia debe tener entre 8 y 128 caracteres", ErrInvalido)
	}
	for _, caracter := range clave {
		if caracter < 33 || caracter > 126 {
			return fmt.Errorf("%w: clave de idempotencia inválida", ErrInvalido)
		}
	}
	return nil
}

func validarTextoMovimiento(motivo, referencia string) (string, string, error) {
	motivo = strings.TrimSpace(motivo)
	referencia = strings.TrimSpace(referencia)
	if !utf8.ValidString(motivo) || !utf8.ValidString(referencia) ||
		strings.ContainsRune(motivo, 0) || strings.ContainsRune(referencia, 0) ||
		utf8.RuneCountInString(motivo) < 3 || utf8.RuneCountInString(motivo) > 500 ||
		utf8.RuneCountInString(referencia) > 200 {
		return "", "", fmt.Errorf("%w: motivo o referencia fuera de los límites", ErrInvalido)
	}
	return motivo, referencia, nil
}

func normalizarFiltro(filtro Filtro) (Filtro, error) {
	if filtro.ProductoID != "" {
		id, err := normalizarUUID(filtro.ProductoID)
		if err != nil {
			return filtro, err
		}
		filtro.ProductoID = id
	}
	if filtro.UbicacionID != "" {
		id, err := normalizarUUID(filtro.UbicacionID)
		if err != nil {
			return filtro, err
		}
		filtro.UbicacionID = id
	}
	if filtro.Tipo != "" && !tipoValido(filtro.Tipo) {
		return filtro, fmt.Errorf("%w: tipo de movimiento desconocido", ErrInvalido)
	}
	if filtro.Limite == 0 {
		filtro.Limite = 20
	}
	if filtro.Limite < 1 || filtro.Limite > 100 || filtro.Desplazamiento < 0 || filtro.Desplazamiento > 1_000_000 {
		return filtro, fmt.Errorf("%w: paginación fuera de los límites", ErrInvalido)
	}
	return filtro, nil
}

func normalizarUbicacionOPrincipal(valor string) (string, error) {
	if strings.TrimSpace(valor) == "" {
		return UbicacionPrincipalID, nil
	}
	return normalizarUUID(valor)
}

func tipoValido(tipo string) bool {
	return tipo == "entrada" || tipo == "salida" || tipo == "ajuste"
}

func tipoUbicacionValido(tipo string) bool {
	return tipo == "bodega" || tipo == "tienda" || tipo == "sucursal" || tipo == "otro"
}

func normalizarUUID(valor string) (string, error) {
	if len(valor) != 36 || valor[8] != '-' || valor[13] != '-' || valor[18] != '-' || valor[23] != '-' {
		return "", fmt.Errorf("%w: se requiere un UUID", ErrInvalido)
	}
	digitos := strings.ReplaceAll(valor, "-", "")
	if len(digitos) != 32 {
		return "", fmt.Errorf("%w: se requiere un UUID", ErrInvalido)
	}
	if _, err := hex.DecodeString(digitos); err != nil {
		return "", fmt.Errorf("%w: se requiere un UUID", ErrInvalido)
	}
	return strings.ToLower(valor), nil
}

func huellaSolicitud(solicitud any) (string, error) {
	datos, err := json.Marshal(solicitud)
	if err != nil {
		return "", err
	}
	huella := sha256.Sum256(datos)
	return hex.EncodeToString(huella[:]), nil
}

func nuevoUUID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", fmt.Errorf("generar identificador: %w", err)
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16]), nil
}
