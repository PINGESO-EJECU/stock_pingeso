package api

import "time"

const patronUUID = `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`

type Existencia struct {
	ProductoID      string    `json:"producto_id" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$" example:"11111111-1111-4111-8111-111111111111"`
	UbicacionID     string    `json:"ubicacion_id" format:"uuid" example:"00000000-0000-4000-8000-000000000001"`
	UbicacionNombre string    `json:"ubicacion_nombre" example:"Principal"`
	Cantidad        int64     `json:"cantidad" minimum:"0" maximum:"1000000000" example:"20"`
	Version         int64     `json:"version" minimum:"0" example:"1"`
	StockMinimo     *int64    `json:"stock_minimo,omitempty" minimum:"0" maximum:"1000000000" example:"5"`
	BajoMinimo      bool      `json:"bajo_minimo" example:"false"`
	ActualizadoEn   time.Time `json:"actualizado_en" doc:"Instante UTC del último movimiento. Valor cero si aún no hay movimientos."`
}

type ExistenciaV2 struct {
	ProductoID      string    `json:"producto_id" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$" example:"11111111-1111-4111-8111-111111111111"`
	UbicacionID     string    `json:"ubicacion_id" format:"uuid" example:"00000000-0000-4000-8000-000000000001"`
	UbicacionNombre string    `json:"ubicacion_nombre" example:"Principal"`
	Cantidad        int64     `json:"cantidad" minimum:"-1000000000" maximum:"1000000000" example:"20"`
	Version         int64     `json:"version" minimum:"0" example:"1"`
	StockMinimo     *int64    `json:"stock_minimo,omitempty" minimum:"0" maximum:"1000000000" example:"5"`
	BajoMinimo      bool      `json:"bajo_minimo" example:"false"`
	ActualizadoEn   time.Time `json:"actualizado_en" doc:"Instante UTC del último movimiento. Valor cero si aún no hay movimientos."`
}

type AlertaStockMinimo struct {
	ProductoID      string    `json:"producto_id" format:"uuid"`
	UbicacionID     string    `json:"ubicacion_id" format:"uuid"`
	UbicacionNombre string    `json:"ubicacion_nombre"`
	Cantidad        int64     `json:"cantidad" minimum:"-1000000000" maximum:"1000000000"`
	StockMinimo     int64     `json:"stock_minimo" minimum:"0" maximum:"1000000000"`
	Deficit         int64     `json:"deficit" minimum:"1"`
	Version         int64     `json:"version" minimum:"0"`
	ActualizadoEn   time.Time `json:"actualizado_en"`
}

type Ubicacion struct {
	ID       string    `json:"id" format:"uuid"`
	Nombre   string    `json:"nombre" minLength:"2" maxLength:"120" example:"Bodega Central"`
	Tipo     string    `json:"tipo" enum:"bodega,tienda,sucursal,otro" example:"bodega"`
	Activa   bool      `json:"activa" example:"true"`
	CreadoEn time.Time `json:"creado_en"`
}

type Movimiento struct {
	ID                     string    `json:"id" format:"uuid"`
	ProductoID             string    `json:"producto_id" format:"uuid"`
	UbicacionID            string    `json:"ubicacion_id" format:"uuid"`
	UbicacionRelacionadaID string    `json:"ubicacion_relacionada_id,omitempty" format:"uuid"`
	Tipo                   string    `json:"tipo" enum:"entrada,salida,ajuste" example:"entrada"`
	Cantidad               int64     `json:"cantidad" minimum:"1" maximum:"1000000000" doc:"Magnitud absoluta de la variación de stock; en ajustes el saldo objetivo está en saldo_posterior."`
	SaldoAnterior          int64     `json:"saldo_anterior" minimum:"0" maximum:"1000000000"`
	SaldoPosterior         int64     `json:"saldo_posterior" minimum:"0" maximum:"1000000000"`
	Motivo                 string    `json:"motivo" minLength:"3" maxLength:"500" example:"Reposición de mercadería"`
	Referencia             string    `json:"referencia" maxLength:"200" example:"OC-2026-001"`
	ActorID                string    `json:"actor_id" format:"uuid"`
	CreadoEn               time.Time `json:"creado_en"`
}

type MovimientoV2 struct {
	ID                     string    `json:"id" format:"uuid"`
	ProductoID             string    `json:"producto_id" format:"uuid"`
	UbicacionID            string    `json:"ubicacion_id" format:"uuid"`
	UbicacionRelacionadaID string    `json:"ubicacion_relacionada_id,omitempty" format:"uuid"`
	Tipo                   string    `json:"tipo" enum:"entrada,salida,ajuste" example:"entrada"`
	Cantidad               int64     `json:"cantidad" minimum:"1" maximum:"1000000000" doc:"Magnitud absoluta de la variación de stock; en ajustes el saldo objetivo está en saldo_posterior."`
	SaldoAnterior          int64     `json:"saldo_anterior" minimum:"-1000000000" maximum:"1000000000"`
	SaldoPosterior         int64     `json:"saldo_posterior" minimum:"-1000000000" maximum:"1000000000"`
	Motivo                 string    `json:"motivo" minLength:"3" maxLength:"500" example:"Reposición de mercadería"`
	Referencia             string    `json:"referencia" maxLength:"200" example:"OC-2026-001"`
	ActorID                string    `json:"actor_id" format:"uuid"`
	CreadoEn               time.Time `json:"creado_en"`
}

type Traslado struct {
	ID                 string     `json:"id" format:"uuid"`
	ProductoID         string     `json:"producto_id" format:"uuid"`
	UbicacionOrigenID  string     `json:"ubicacion_origen_id" format:"uuid"`
	UbicacionDestinoID string     `json:"ubicacion_destino_id" format:"uuid"`
	Cantidad           int64      `json:"cantidad" minimum:"1" maximum:"1000000000"`
	Motivo             string     `json:"motivo"`
	Referencia         string     `json:"referencia"`
	ActorID            string     `json:"actor_id" format:"uuid"`
	Salida             Movimiento `json:"salida"`
	Entrada            Movimiento `json:"entrada"`
	CreadoEn           time.Time  `json:"creado_en"`
}

type ConfiguracionServicio struct {
	PermitirSaldoNegativo bool `json:"permitir_saldo_negativo"`
}

type EntradaConsulta struct {
	ProductoID  string `path:"producto_id" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$" example:"11111111-1111-4111-8111-111111111111"`
	UbicacionID string `query:"ubicacion_id" required:"false" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"`
}
type EntradaListado struct {
	Limite         int `query:"limite" default:"20" minimum:"1" maximum:"100"`
	Desplazamiento int `query:"desplazamiento" default:"0" minimum:"0" maximum:"1000000"`
}
type EntradaExistencias struct {
	EntradaListado
	UbicacionID string `query:"ubicacion_id" required:"false" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"`
}
type EntradaUbicaciones struct {
	EntradaListado
	SoloActivas bool `query:"solo_activas" default:"false"`
}
type EntradaHistorial struct {
	EntradaListado
	ProductoID  string `query:"producto_id" required:"false" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"`
	UbicacionID string `query:"ubicacion_id" required:"false" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"`
	Tipo        string `query:"tipo" required:"false" enum:"entrada,salida,ajuste"`
}
type SolicitudMovimiento struct {
	ProductoID      string `json:"producto_id" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$" example:"11111111-1111-4111-8111-111111111111"`
	UbicacionID     string `json:"ubicacion_id,omitempty" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$" doc:"Opcional; si se omite se usa la ubicación Principal."`
	Tipo            string `json:"tipo" enum:"entrada,salida,ajuste" example:"entrada"`
	Cantidad        int64  `json:"cantidad" minimum:"-1000000000" maximum:"1000000000" example:"5" doc:"Para entradas/salidas, mayor que cero. Para ajustes, nuevo saldo absoluto."`
	VersionEsperada *int64 `json:"version_esperada,omitempty" minimum:"0" doc:"Obligatoria para ajustes: versión de la existencia consultada."`
	Motivo          string `json:"motivo" minLength:"3" maxLength:"500" example:"Reposición de mercadería"`
	Referencia      string `json:"referencia,omitempty" maxLength:"200" example:"OC-2026-001"`
}
type EntradaMovimiento struct {
	Clave string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" pattern:"^[A-Za-z0-9._:-]+$" example:"ingreso-oc-2026-001"`
	Body  SolicitudMovimiento
}
type SolicitudTraslado struct {
	ProductoID         string `json:"producto_id" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"`
	UbicacionOrigenID  string `json:"ubicacion_origen_id" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"`
	UbicacionDestinoID string `json:"ubicacion_destino_id" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"`
	Cantidad           int64  `json:"cantidad" minimum:"1" maximum:"1000000000" example:"5"`
	Motivo             string `json:"motivo" minLength:"3" maxLength:"500" example:"Traslado a tienda"`
	Referencia         string `json:"referencia,omitempty" maxLength:"200" example:"TR-2026-001"`
}
type EntradaTraslado struct {
	Clave string `header:"Idempotency-Key" required:"true" minLength:"8" maxLength:"128" pattern:"^[A-Za-z0-9._:-]+$" example:"traslado-001"`
	Body  SolicitudTraslado
}
type SolicitudUbicacion struct {
	Nombre string `json:"nombre" minLength:"2" maxLength:"120" example:"Tienda Centro"`
	Tipo   string `json:"tipo,omitempty" enum:"bodega,tienda,sucursal,otro" default:"bodega" example:"tienda"`
}
type EntradaCrearUbicacion struct {
	Body SolicitudUbicacion
}
type SolicitudActualizacionUbicacion struct {
	Nombre *string `json:"nombre,omitempty" minLength:"2" maxLength:"120"`
	Tipo   *string `json:"tipo,omitempty" enum:"bodega,tienda,sucursal,otro"`
	Activa *bool   `json:"activa,omitempty"`
}
type EntradaActualizarUbicacion struct {
	UbicacionID string `path:"ubicacion_id" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"`
	Body        SolicitudActualizacionUbicacion
}
type SolicitudStockMinimo struct {
	UbicacionID string `json:"ubicacion_id,omitempty" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"`
	Minimo      int64  `json:"minimo" minimum:"0" maximum:"1000000000" example:"10"`
}
type EntradaStockMinimo struct {
	ProductoID string `path:"producto_id" format:"uuid" pattern:"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"`
	Body       SolicitudStockMinimo
}

type SalidaExistencia struct{ Body Existencia }
type SalidaExistenciaV2 struct{ Body ExistenciaV2 }
type PaginaExistencias struct {
	Datos []Existencia `json:"datos"`
	Total int64        `json:"total" minimum:"0"`
}
type SalidaExistencias struct{ Body PaginaExistencias }
type PaginaExistenciasV2 struct {
	Datos []ExistenciaV2 `json:"datos"`
	Total int64          `json:"total" minimum:"0"`
}
type SalidaExistenciasV2 struct{ Body PaginaExistenciasV2 }
type PaginaAlertas struct {
	Datos []AlertaStockMinimo `json:"datos"`
	Total int64               `json:"total" minimum:"0"`
}
type SalidaAlertas struct{ Body PaginaAlertas }
type PaginaUbicaciones struct {
	Datos []Ubicacion `json:"datos"`
	Total int64       `json:"total" minimum:"0"`
}
type SalidaUbicaciones struct{ Body PaginaUbicaciones }
type SalidaUbicacion struct{ Body Ubicacion }
type PaginaMovimientos struct {
	Datos []Movimiento `json:"datos"`
	Total int64        `json:"total" minimum:"0"`
}
type SalidaMovimientos struct{ Body PaginaMovimientos }
type SalidaMovimiento struct{ Body Movimiento }
type PaginaMovimientosV2 struct {
	Datos []MovimientoV2 `json:"datos"`
	Total int64          `json:"total" minimum:"0"`
}
type SalidaMovimientosV2 struct{ Body PaginaMovimientosV2 }
type SalidaMovimientoV2 struct{ Body MovimientoV2 }
type SalidaTraslado struct{ Body Traslado }
type SalidaConfiguracion struct{ Body ConfiguracionServicio }
type SalidaSalud struct {
	Body struct {
		Estado  string `json:"estado" example:"ok"`
		Version string `json:"version" example:"a1b2c3d"`
	}
}
