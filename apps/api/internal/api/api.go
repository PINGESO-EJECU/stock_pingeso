package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/pingeso/stock/apps/api/internal/auth"
	"github.com/pingeso/stock/apps/api/internal/service"
)

type Opciones struct {
	Ambiente, Cookie, Frontend string
	Version                    string
	Validador                  *auth.Validador
	Listo                      func(context.Context) error
}

func Nuevo(s *service.Servicio, opciones Opciones) (http.Handler, huma.API) {
	mux := http.NewServeMux()
	configuracion := huma.DefaultConfig("STOCK · Grupo 8", "1.0.0")
	configuracion.DocsPath = "/api/docs"
	configuracion.OpenAPIPath = "/api/openapi"
	configuracion.SchemasPath = ""
	configuracion.Info.Description = "Entradas, salidas, ajustes con control de versión, ubicaciones, traslados, stock mínimo e historial de inventario. Productos es el dueño del catálogo."
	if opciones.Ambiente == "prod" {
		configuracion.DocsPath = ""
		configuracion.OpenAPIPath = ""
	}
	configuracion.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"sesion": {Type: "apiKey", In: "cookie", Name: opciones.Cookie, Description: "JWT emitido por Identidad en cookie HttpOnly, Secure, SameSite=Lax."},
		"bearer": {Type: "http", Scheme: "bearer", BearerFormat: "JWT", Description: "Para llamadas entre servicios: reenviar JWT del usuario."},
	}
	a := humago.New(mux, configuracion)
	a.UseMiddleware(autenticar(a, opciones))
	registrarSalud(a, opciones.Version, opciones.Listo)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		permitidos := ""
		switch r.URL.Path {
		case "/api/v1/existencias", "/api/v2/existencias", "/api/v1/existencias/bajo-minimo", "/api/v1/configuracion", "/healthz", "/readyz":
			permitidos = "GET, HEAD"
		case "/api/v1/movimientos", "/api/v2/movimientos", "/api/v1/ubicaciones":
			permitidos = "GET, HEAD, POST"
		case "/api/v1/traslados":
			permitidos = "POST"
		}
		if permitidos != "" {
			w.Header().Set("Allow", permitidos)
			escribirProblema(w, http.StatusMethodNotAllowed, "Método no permitido")
			return
		}
		escribirProblema(w, http.StatusNotFound, "Ruta no encontrada")
	})
	h := &handlers{servicio: s}
	huma.Register(a, operacion("obtener-configuracion", http.MethodGet, "/api/v1/configuracion", "Consultar configuración operativa de la instancia", "stock:consultar"), h.configuracion)
	huma.Register(a, operacion("listar-existencias", http.MethodGet, "/api/v1/existencias", "Listar existencias registradas", "stock:consultar"), h.listar)
	huma.Register(a, operacion("listar-bajo-minimo", http.MethodGet, "/api/v1/existencias/bajo-minimo", "Listar productos bajo stock mínimo", "stock:consultar"), h.bajoMinimo)
	huma.Register(a, operacion("consultar-existencia", http.MethodGet, "/api/v1/existencias/{producto_id}", "Consultar stock de un producto", "stock:consultar"), h.consultar)
	huma.Register(a, operacion("configurar-minimo", http.MethodPut, "/api/v1/existencias/{producto_id}/minimo", "Definir stock mínimo de un producto", "stock:administrar"), h.configurarMinimo)
	huma.Register(a, operacion("listar-ubicaciones", http.MethodGet, "/api/v1/ubicaciones", "Listar ubicaciones de inventario", "stock:consultar"), h.listarUbicaciones)
	opUb := operacion("crear-ubicacion", http.MethodPost, "/api/v1/ubicaciones", "Crear ubicación de inventario", "stock:administrar")
	opUb.DefaultStatus = http.StatusCreated
	huma.Register(a, opUb, h.crearUbicacion)
	huma.Register(a, operacion("actualizar-ubicacion", http.MethodPatch, "/api/v1/ubicaciones/{ubicacion_id}", "Actualizar ubicación de inventario", "stock:administrar"), h.actualizarUbicacion)
	huma.Register(a, operacion("listar-movimientos", http.MethodGet, "/api/v1/movimientos", "Consultar historial de movimientos", "stock:consultar"), h.historial)
	op := operacion("crear-movimiento", http.MethodPost, "/api/v1/movimientos", "Registrar entrada, salida o ajuste", "stock:operar")
	op.DefaultStatus = http.StatusCreated
	op.Description = "Entrada/salida requieren stock:operar; ajuste requiere stock:administrar y version_esperada. Repetir la misma clave, usuario y contenido devuelve el mismo movimiento (201); otra solicitud con esa clave devuelve 409. La reversa se registra como una operación inversa con una clave nueva y la referencia al movimiento original."
	op.Extensions = map[string]any{"x-permisos": map[string]string{"entrada": "stock:operar", "salida": "stock:operar", "ajuste": "stock:administrar"}}
	huma.Register(a, op, h.mover)
	opTr := operacion("crear-traslado", http.MethodPost, "/api/v1/traslados", "Trasladar stock entre ubicaciones", "stock:operar")
	opTr.DefaultStatus = http.StatusCreated
	opTr.Description = "Ejecuta de forma atómica una salida en ubicacion_origen_id y una entrada en ubicacion_destino_id usando Idempotency-Key."
	huma.Register(a, opTr, h.trasladar)

	// Contrato v2: soporta saldos negativos configurables en respuestas sin romper consumidores v1.
	huma.Register(a, operacion("listar-existencias-v2", http.MethodGet, "/api/v2/existencias", "Listar existencias registradas (v2, soporta saldo negativo)", "stock:consultar"), h.listarV2)
	huma.Register(a, operacion("consultar-existencia-v2", http.MethodGet, "/api/v2/existencias/{producto_id}", "Consultar stock de un producto (v2, soporta saldo negativo)", "stock:consultar"), h.consultarV2)
	huma.Register(a, operacion("listar-movimientos-v2", http.MethodGet, "/api/v2/movimientos", "Consultar historial de movimientos (v2, soporta saldo negativo)", "stock:consultar"), h.historialV2)
	opV2 := operacion("crear-movimiento-v2", http.MethodPost, "/api/v2/movimientos", "Registrar entrada, salida o ajuste (v2, soporta saldo negativo)", "stock:operar")
	opV2.DefaultStatus = http.StatusCreated
	opV2.Description = op.Description
	opV2.Extensions = op.Extensions
	huma.Register(a, opV2, h.moverV2)
	return mux, a
}

func operacion(id, metodo, ruta, resumen, permiso string) huma.Operation {
	return huma.Operation{OperationID: id, Method: metodo, Path: ruta, Summary: resumen, Tags: []string{"Stock"}, MaxBodyBytes: 16384, Errors: []int{400, 401, 403, 404, 409, 422, 500, 503}, Security: []map[string][]string{{"sesion": {}}, {"bearer": {}}}, Metadata: map[string]any{"permiso": permiso}, Extensions: map[string]any{"x-permiso": permiso}}
}

type handlers struct{ servicio *service.Servicio }

func (h *handlers) configuracion(_ context.Context, _ *struct{}) (*SalidaConfiguracion, error) {
	cfg := h.servicio.Configuracion()
	return &SalidaConfiguracion{Body: ConfiguracionServicio{PermitirSaldoNegativo: cfg.PermitirSaldoNegativo}}, nil
}
func (h *handlers) consultar(ctx context.Context, entrada *EntradaConsulta) (*SalidaExistencia, error) {
	existencia, err := h.servicio.Consultar(ctx, entrada.ProductoID, entrada.UbicacionID)
	if err != nil {
		return nil, traducir(err)
	}
	return &SalidaExistencia{Body: convertirExistencia(existencia)}, nil
}
func (h *handlers) listar(ctx context.Context, entrada *EntradaExistencias) (*SalidaExistencias, error) {
	r, err := h.servicio.Listar(ctx, service.Filtro{UbicacionID: entrada.UbicacionID, Limite: entrada.Limite, Desplazamiento: entrada.Desplazamiento})
	if err != nil {
		return nil, traducir(err)
	}
	datos := make([]Existencia, 0, len(r.Datos))
	for _, existencia := range r.Datos {
		datos = append(datos, convertirExistencia(existencia))
	}
	return &SalidaExistencias{Body: PaginaExistencias{Datos: datos, Total: r.Total}}, nil
}
func (h *handlers) bajoMinimo(ctx context.Context, entrada *EntradaExistencias) (*SalidaAlertas, error) {
	r, err := h.servicio.ListarBajoMinimo(ctx, service.Filtro{UbicacionID: entrada.UbicacionID, Limite: entrada.Limite, Desplazamiento: entrada.Desplazamiento})
	if err != nil {
		return nil, traducir(err)
	}
	datos := make([]AlertaStockMinimo, 0, len(r.Datos))
	for _, a := range r.Datos {
		datos = append(datos, AlertaStockMinimo{
			ProductoID: a.ProductoID, UbicacionID: a.UbicacionID, UbicacionNombre: a.UbicacionNombre,
			Cantidad: a.Cantidad, StockMinimo: a.StockMinimo, Deficit: a.Deficit,
			Version: a.Version, ActualizadoEn: a.ActualizadoEn,
		})
	}
	return &SalidaAlertas{Body: PaginaAlertas{Datos: datos, Total: r.Total}}, nil
}
func (h *handlers) configurarMinimo(ctx context.Context, entrada *EntradaStockMinimo) (*SalidaExistencia, error) {
	usuario := auth.Usuario(ctx)
	existencia, err := h.servicio.ConfigurarMinimo(ctx, usuario.ID, entrada.ProductoID, service.SolicitudStockMinimo{
		UbicacionID: entrada.Body.UbicacionID, Minimo: entrada.Body.Minimo,
	})
	if err != nil {
		return nil, traducir(err)
	}
	return &SalidaExistencia{Body: convertirExistencia(existencia)}, nil
}
func (h *handlers) listarUbicaciones(ctx context.Context, entrada *EntradaUbicaciones) (*SalidaUbicaciones, error) {
	r, err := h.servicio.ListarUbicaciones(ctx, entrada.SoloActivas, entrada.Limite, entrada.Desplazamiento)
	if err != nil {
		return nil, traducir(err)
	}
	datos := make([]Ubicacion, 0, len(r.Datos))
	for _, u := range r.Datos {
		datos = append(datos, convertirUbicacion(u))
	}
	return &SalidaUbicaciones{Body: PaginaUbicaciones{Datos: datos, Total: r.Total}}, nil
}
func (h *handlers) crearUbicacion(ctx context.Context, entrada *EntradaCrearUbicacion) (*SalidaUbicacion, error) {
	u, err := h.servicio.CrearUbicacion(ctx, service.SolicitudUbicacion{Nombre: entrada.Body.Nombre, Tipo: entrada.Body.Tipo})
	if err != nil {
		return nil, traducir(err)
	}
	return &SalidaUbicacion{Body: convertirUbicacion(u)}, nil
}
func (h *handlers) actualizarUbicacion(ctx context.Context, entrada *EntradaActualizarUbicacion) (*SalidaUbicacion, error) {
	u, err := h.servicio.ActualizarUbicacion(ctx, entrada.UbicacionID, service.SolicitudActualizacionUbicacion{
		Nombre: entrada.Body.Nombre, Tipo: entrada.Body.Tipo, Activa: entrada.Body.Activa,
	})
	if err != nil {
		return nil, traducir(err)
	}
	return &SalidaUbicacion{Body: convertirUbicacion(u)}, nil
}
func (h *handlers) historial(ctx context.Context, entrada *EntradaHistorial) (*SalidaMovimientos, error) {
	r, err := h.servicio.Historial(ctx, service.Filtro{
		ProductoID: entrada.ProductoID, UbicacionID: entrada.UbicacionID,
		Tipo: entrada.Tipo, Limite: entrada.Limite, Desplazamiento: entrada.Desplazamiento,
	})
	if err != nil {
		return nil, traducir(err)
	}
	datos := make([]Movimiento, 0, len(r.Datos))
	for _, movimiento := range r.Datos {
		datos = append(datos, convertirMovimiento(movimiento))
	}
	return &SalidaMovimientos{Body: PaginaMovimientos{Datos: datos, Total: r.Total}}, nil
}
func (h *handlers) mover(ctx context.Context, entrada *EntradaMovimiento) (*SalidaMovimiento, error) {
	usuario := auth.Usuario(ctx)
	permiso := "stock:operar"
	if entrada.Body.Tipo == "ajuste" {
		permiso = "stock:administrar"
	}
	if !usuario.Tiene(permiso) {
		return nil, huma.Error403Forbidden("No tiene permiso para este movimiento")
	}
	m, err := h.servicio.Mover(ctx, usuario.ID, entrada.Clave, service.SolicitudMovimiento{
		ProductoID: entrada.Body.ProductoID, UbicacionID: entrada.Body.UbicacionID,
		Tipo: entrada.Body.Tipo, Cantidad: entrada.Body.Cantidad,
		VersionEsperada: entrada.Body.VersionEsperada, Motivo: entrada.Body.Motivo,
		Referencia: entrada.Body.Referencia,
	})
	if err != nil {
		return nil, traducir(err)
	}
	return &SalidaMovimiento{Body: convertirMovimiento(m)}, nil
}
func (h *handlers) trasladar(ctx context.Context, entrada *EntradaTraslado) (*SalidaTraslado, error) {
	usuario := auth.Usuario(ctx)
	t, err := h.servicio.Trasladar(ctx, usuario.ID, entrada.Clave, service.SolicitudTraslado{
		ProductoID: entrada.Body.ProductoID, UbicacionOrigenID: entrada.Body.UbicacionOrigenID,
		UbicacionDestinoID: entrada.Body.UbicacionDestinoID, Cantidad: entrada.Body.Cantidad,
		Motivo: entrada.Body.Motivo, Referencia: entrada.Body.Referencia,
	})
	if err != nil {
		return nil, traducir(err)
	}
	return &SalidaTraslado{Body: Traslado{
		ID: t.ID, ProductoID: t.ProductoID,
		UbicacionOrigenID: t.UbicacionOrigenID, UbicacionDestinoID: t.UbicacionDestinoID,
		Cantidad: t.Cantidad, Motivo: t.Motivo, Referencia: t.Referencia,
		ActorID: t.ActorID, Salida: convertirMovimiento(t.Salida),
		Entrada: convertirMovimiento(t.Entrada), CreadoEn: t.CreadoEn,
	}}, nil
}

func convertirUbicacion(u service.Ubicacion) Ubicacion {
	return Ubicacion{ID: u.ID, Nombre: u.Nombre, Tipo: u.Tipo, Activa: u.Activa, CreadoEn: u.CreadoEn}
}
func convertirExistencia(e service.Existencia) Existencia {
	return Existencia{
		ProductoID: e.ProductoID, UbicacionID: e.UbicacionID, UbicacionNombre: e.UbicacionNombre,
		Cantidad: e.Cantidad, Version: e.Version, StockMinimo: e.StockMinimo,
		BajoMinimo: e.BajoMinimo, ActualizadoEn: e.ActualizadoEn,
	}
}
func convertirMovimiento(m service.Movimiento) Movimiento {
	return Movimiento{
		ID: m.ID, ProductoID: m.ProductoID, UbicacionID: m.UbicacionID,
		UbicacionRelacionadaID: m.UbicacionRelacionadaID,
		Tipo:                   m.Tipo, Cantidad: m.Cantidad,
		SaldoAnterior: m.SaldoAnterior, SaldoPosterior: m.SaldoPosterior,
		Motivo: m.Motivo, Referencia: m.Referencia, ActorID: m.ActorID, CreadoEn: m.CreadoEn,
	}
}
func convertirExistenciaV2(e service.Existencia) ExistenciaV2 {
	return ExistenciaV2{
		ProductoID: e.ProductoID, UbicacionID: e.UbicacionID, UbicacionNombre: e.UbicacionNombre,
		Cantidad: e.Cantidad, Version: e.Version, StockMinimo: e.StockMinimo,
		BajoMinimo: e.BajoMinimo, ActualizadoEn: e.ActualizadoEn,
	}
}
func convertirMovimientoV2(m service.Movimiento) MovimientoV2 {
	return MovimientoV2{
		ID: m.ID, ProductoID: m.ProductoID, UbicacionID: m.UbicacionID,
		UbicacionRelacionadaID: m.UbicacionRelacionadaID,
		Tipo:                   m.Tipo, Cantidad: m.Cantidad,
		SaldoAnterior: m.SaldoAnterior, SaldoPosterior: m.SaldoPosterior,
		Motivo: m.Motivo, Referencia: m.Referencia, ActorID: m.ActorID, CreadoEn: m.CreadoEn,
	}
}
func (h *handlers) consultarV2(ctx context.Context, entrada *EntradaConsulta) (*SalidaExistenciaV2, error) {
	r, err := h.consultar(ctx, entrada)
	if err != nil {
		return nil, err
	}
	return &SalidaExistenciaV2{Body: ExistenciaV2(r.Body)}, nil
}
func (h *handlers) listarV2(ctx context.Context, entrada *EntradaExistencias) (*SalidaExistenciasV2, error) {
	r, err := h.servicio.Listar(ctx, service.Filtro{UbicacionID: entrada.UbicacionID, Limite: entrada.Limite, Desplazamiento: entrada.Desplazamiento})
	if err != nil {
		return nil, traducir(err)
	}
	datos := make([]ExistenciaV2, 0, len(r.Datos))
	for _, existencia := range r.Datos {
		datos = append(datos, convertirExistenciaV2(existencia))
	}
	return &SalidaExistenciasV2{Body: PaginaExistenciasV2{Datos: datos, Total: r.Total}}, nil
}
func (h *handlers) historialV2(ctx context.Context, entrada *EntradaHistorial) (*SalidaMovimientosV2, error) {
	r, err := h.servicio.Historial(ctx, service.Filtro{
		ProductoID: entrada.ProductoID, UbicacionID: entrada.UbicacionID,
		Tipo: entrada.Tipo, Limite: entrada.Limite, Desplazamiento: entrada.Desplazamiento,
	})
	if err != nil {
		return nil, traducir(err)
	}
	datos := make([]MovimientoV2, 0, len(r.Datos))
	for _, movimiento := range r.Datos {
		datos = append(datos, convertirMovimientoV2(movimiento))
	}
	return &SalidaMovimientosV2{Body: PaginaMovimientosV2{Datos: datos, Total: r.Total}}, nil
}
func (h *handlers) moverV2(ctx context.Context, entrada *EntradaMovimiento) (*SalidaMovimientoV2, error) {
	r, err := h.mover(ctx, entrada)
	if err != nil {
		return nil, err
	}
	return &SalidaMovimientoV2{Body: MovimientoV2(r.Body)}, nil
}

func traducir(err error) error {
	switch {
	case errors.Is(err, service.ErrNoEncontrado):
		return huma.Error404NotFound("El recurso solicitado no existe")
	case errors.Is(err, service.ErrSinStock):
		return huma.Error409Conflict("Stock insuficiente")
	case errors.Is(err, service.ErrConflicto):
		return huma.Error409Conflict("Conflicto: la clave de idempotencia o el nombre ya fue utilizado")
	case errors.Is(err, service.ErrVersion):
		return huma.Error409Conflict("La existencia cambió; consulte la versión antes de ajustar")
	case errors.Is(err, service.ErrInvalido):
		return huma.Error422UnprocessableEntity("Solicitud inválida: verifique los datos enviados")
	case errors.Is(err, service.ErrProveedor):
		return huma.Error503ServiceUnavailable("Productos no está disponible; no se confirmó el movimiento")
	default:
		return huma.Error503ServiceUnavailable("No fue posible completar la operación; reintente con la misma clave")
	}
}

func registrarSalud(a huma.API, version string, listo func(context.Context) error) {
	huma.Register(a, huma.Operation{OperationID: "salud", Method: http.MethodGet, Path: "/healthz", Summary: "Comprobar proceso", Tags: []string{"Salud"}}, func(ctx context.Context, _ *struct{}) (*SalidaSalud, error) {
		r := &SalidaSalud{}
		r.Body.Estado = "ok"
		r.Body.Version = version
		return r, nil
	})
	huma.Register(a, huma.Operation{OperationID: "disponibilidad", Method: http.MethodGet, Path: "/readyz", Summary: "Comprobar PostgreSQL", Tags: []string{"Salud"}, Errors: []int{503}}, func(ctx context.Context, _ *struct{}) (*SalidaSalud, error) {
		if listo == nil || listo(ctx) != nil {
			return nil, huma.Error503ServiceUnavailable("PostgreSQL no disponible")
		}
		r := &SalidaSalud{}
		r.Body.Estado = "ok"
		r.Body.Version = version
		return r, nil
	})
}
