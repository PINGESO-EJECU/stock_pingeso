package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

type catalogoStub struct{}

func (catalogoStub) Existe(context.Context, string) error { return nil }

type claveExistencia struct {
	productoID  string
	ubicacionID string
}

type almacenMemoria struct {
	ubicaciones map[string]Ubicacion
	existencias map[claveExistencia]Existencia
	minimos     map[claveExistencia]int64
}

func nuevoAlmacenMemoria() *almacenMemoria {
	return &almacenMemoria{
		ubicaciones: map[string]Ubicacion{
			UbicacionPrincipalID: {
				ID:       UbicacionPrincipalID,
				Nombre:   "Principal",
				Tipo:     "bodega",
				Activa:   true,
				CreadoEn: time.Now().UTC(),
			},
		},
		existencias: map[claveExistencia]Existencia{},
		minimos:     map[claveExistencia]int64{},
	}
}

func (a *almacenMemoria) Consultar(_ context.Context, productoID, ubicacionID string) (Existencia, error) {
	ex, ok := a.existencias[claveExistencia{productoID, ubicacionID}]
	if !ok {
		return Existencia{}, ErrNoEncontrado
	}
	return ex, nil
}

func (a *almacenMemoria) ConsultarMinimo(_ context.Context, productoID, ubicacionID string) (*int64, error) {
	m, ok := a.minimos[claveExistencia{productoID, ubicacionID}]
	if !ok {
		return nil, nil
	}
	return &m, nil
}

func (a *almacenMemoria) GuardarMinimo(_ context.Context, productoID, ubicacionID, nombre string, minimo int64) (Existencia, error) {
	k := claveExistencia{productoID, ubicacionID}
	a.minimos[k] = minimo
	ex, ok := a.existencias[k]
	if !ok {
		ex = Existencia{ProductoID: productoID, UbicacionID: ubicacionID, UbicacionNombre: nombre}
	}
	ex.StockMinimo = &minimo
	ex.BajoMinimo = ex.Cantidad < minimo
	a.existencias[k] = ex
	return ex, nil
}

func (*almacenMemoria) Listar(context.Context, Filtro) (ResultadoExistencias, error) {
	return ResultadoExistencias{}, nil
}

func (*almacenMemoria) ListarBajoMinimo(context.Context, Filtro) (ResultadoAlertas, error) {
	return ResultadoAlertas{}, nil
}

func (*almacenMemoria) Historial(context.Context, Filtro) (ResultadoMovimientos, error) {
	return ResultadoMovimientos{}, nil
}

func (a *almacenMemoria) ObtenerUbicacion(_ context.Context, id string) (Ubicacion, error) {
	u, ok := a.ubicaciones[id]
	if !ok {
		return Ubicacion{}, ErrNoEncontrado
	}
	return u, nil
}

func (*almacenMemoria) ListarUbicaciones(context.Context, bool, int, int) (ResultadoUbicaciones, error) {
	return ResultadoUbicaciones{}, nil
}

func (a *almacenMemoria) CrearUbicacion(_ context.Context, u Ubicacion) (Ubicacion, error) {
	u.ID = "22222222-2222-4222-8222-222222222222"
	a.ubicaciones[u.ID] = u
	return u, nil
}

func (a *almacenMemoria) ActualizarUbicacion(_ context.Context, u Ubicacion) (Ubicacion, error) {
	a.ubicaciones[u.ID] = u
	return u, nil
}

func (*almacenMemoria) BuscarMovimiento(context.Context, string, string) (Movimiento, string, error) {
	return Movimiento{}, "", ErrNoEncontrado
}

func (*almacenMemoria) BuscarTraslado(context.Context, string, string) (Traslado, string, error) {
	return Traslado{}, "", ErrNoEncontrado
}

func (a *almacenMemoria) Ejecutar(_ context.Context, _, _, _, productoID, ubicacionID string, fn func(Existencia) (Movimiento, error)) (Movimiento, error) {
	k := claveExistencia{productoID, ubicacionID}
	actual, ok := a.existencias[k]
	if !ok {
		actual = Existencia{
			ProductoID:      productoID,
			UbicacionID:     ubicacionID,
			UbicacionNombre: a.ubicaciones[ubicacionID].Nombre,
		}
	}
	mov, err := fn(actual)
	if err != nil {
		return Movimiento{}, err
	}
	actual.Cantidad = mov.SaldoPosterior
	actual.Version++
	a.existencias[k] = actual
	return mov, nil
}

func (a *almacenMemoria) EjecutarTraslado(_ context.Context, _, _, _ string, sol SolicitudTraslado, fn func(Existencia, Existencia) (Traslado, error)) (Traslado, error) {
	ko := claveExistencia{sol.ProductoID, sol.UbicacionOrigenID}
	kd := claveExistencia{sol.ProductoID, sol.UbicacionDestinoID}
	orig := a.existencias[ko]
	orig.ProductoID = sol.ProductoID
	orig.UbicacionID = sol.UbicacionOrigenID
	orig.UbicacionNombre = a.ubicaciones[sol.UbicacionOrigenID].Nombre
	dest := a.existencias[kd]
	dest.ProductoID = sol.ProductoID
	dest.UbicacionID = sol.UbicacionDestinoID
	dest.UbicacionNombre = a.ubicaciones[sol.UbicacionDestinoID].Nombre
	tr, err := fn(orig, dest)
	if err != nil {
		return Traslado{}, err
	}
	orig.Cantidad = tr.Salida.SaldoPosterior
	orig.Version++
	dest.Cantidad = tr.Entrada.SaldoPosterior
	dest.Version++
	a.existencias[ko] = orig
	a.existencias[kd] = dest
	return tr, nil
}

func TestSaldoNegativoConfigurable(t *testing.T) {
	ctx := context.Background()
	prod := "11111111-1111-4111-8111-111111111111"
	actor := "99999999-9999-4999-8999-999999999999"

	srvEstricto := Nuevo(nuevoAlmacenMemoria(), catalogoStub{}, Opciones{PermitirSaldoNegativo: false})
	_, err := srvEstricto.Mover(ctx, actor, "clave-prueba-1", SolicitudMovimiento{
		ProductoID: prod,
		Tipo:       "salida",
		Cantidad:   3,
		Motivo:     "Venta sin stock",
	})
	if !errors.Is(err, ErrSinStock) {
		t.Fatalf("esperaba ErrSinStock con saldo negativo deshabilitado, obtuvo %v", err)
	}

	srvFlexible := Nuevo(nuevoAlmacenMemoria(), catalogoStub{}, Opciones{PermitirSaldoNegativo: true})
	mov, err := srvFlexible.Mover(ctx, actor, "clave-prueba-2", SolicitudMovimiento{
		ProductoID: prod,
		Tipo:       "salida",
		Cantidad:   3,
		Motivo:     "Venta en vitrina",
	})
	if err != nil {
		t.Fatalf("no esperaba error con saldo negativo habilitado: %v", err)
	}
	if mov.SaldoPosterior != -3 {
		t.Fatalf("esperaba saldo -3, obtuvo %d", mov.SaldoPosterior)
	}
}

func TestTrasladoYStockMinimo(t *testing.T) {
	ctx := context.Background()
	prod := "11111111-1111-4111-8111-111111111111"
	actor := "99999999-9999-4999-8999-999999999999"
	srv := Nuevo(nuevoAlmacenMemoria(), catalogoStub{})

	destino, err := srv.CrearUbicacion(ctx, SolicitudUbicacion{Nombre: "Sucursal Norte", Tipo: "sucursal"})
	if err != nil {
		t.Fatalf("error creando ubicación: %v", err)
	}
	if _, err := srv.Mover(ctx, actor, "clave-entrada-1", SolicitudMovimiento{
		ProductoID: prod,
		Tipo:       "entrada",
		Cantidad:   10,
		Motivo:     "Ingreso inicial",
	}); err != nil {
		t.Fatal(err)
	}
	tr, err := srv.Trasladar(ctx, actor, "clave-traslado-1", SolicitudTraslado{
		ProductoID:         prod,
		UbicacionOrigenID:  UbicacionPrincipalID,
		UbicacionDestinoID: destino.ID,
		Cantidad:           4,
		Motivo:             "Envío a sucursal",
	})
	if err != nil {
		t.Fatalf("error en traslado: %v", err)
	}
	if tr.Salida.SaldoPosterior != 6 || tr.Entrada.SaldoPosterior != 4 {
		t.Fatalf("saldos inesperados tras traslado: salida=%d entrada=%d", tr.Salida.SaldoPosterior, tr.Entrada.SaldoPosterior)
	}
	ex, err := srv.ConfigurarMinimo(ctx, actor, prod, SolicitudStockMinimo{
		UbicacionID: destino.ID,
		Minimo:      10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !ex.BajoMinimo {
		t.Fatal("esperaba BajoMinimo=true cuando cantidad(4) < stock_minimo(10)")
	}
}
