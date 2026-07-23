package services

import (
	"github.com/joancema/examen-jugueteria/internal/models"
	"github.com/joancema/examen-jugueteria/internal/storage"
)

// TAREA (CP2): Implemente PedidoService con las 5 reglas de negocio.
//
// Las reglas están A LA VISTA en las pantallas (carpeta pantallas/) y los
// tests de acceptance/reglas_test.go las verifican una por una. Devuelva los
// errores de dominio de errores.go: los tests los comprueban con errors.Is.
//
// Reglas:
//   - NO cambie el nombre del tipo, del constructor ni las firmas de los métodos.
//   - Observe que el service recibe TRES repositories: necesita consultar
//     Juguete y Cliente para validar, y actualizar Juguete al cancelar.
type PedidoService struct {
	pedidos  storage.PedidoRepository
	juguetes storage.JugueteRepository
	clientes storage.ClienteRepository
}

func NuevoPedidoService(
	pedidos storage.PedidoRepository,
	juguetes storage.JugueteRepository,
	clientes storage.ClienteRepository,
) *PedidoService {
	return &PedidoService{
		pedidos:  pedidos,
		juguetes: juguetes,
		clientes: clientes,
	}
}

// Crear registra un nuevo pedido aplicando R1, R2 y R3.
// TODO (R1): el juguete debe existir y estar activo; el cliente debe existir.
// TODO (R2): la cantidad no puede superar el stock disponible del juguete.
// TODO (R3): calcule el total (observe en las pantallas cuándo aplica descuento).
// TODO: al crear, el stock del juguete se descuenta (mire la pantalla 01
// antes y después de crear un pedido; R5 es la operación inversa).
func (s *PedidoService) Crear(a *models.Pedido) error {
	if a.Cantidad == 0 {
		return ErrDatosInvalidos
	}

	juguete, ok := s.juguetes.ObtenerPorID(a.JugueteID)
	if !ok || !juguete.Activo {
		return ErrReferenciaInvalida
	}

	if _, ok := s.clientes.ObtenerPorID(a.ClienteID); !ok {
		return ErrReferenciaInvalida
	}

	if a.Cantidad > juguete.Stock {
		return ErrStockInsuficiente
	}

	total := float64(a.Cantidad) * juguete.PrecioUnitario
	if a.Cantidad >= 5 {
		total *= 0.9 // 10% de descuento desde 5 unidades
	}
	a.Total = total
	a.Estado = models.EstadoPendiente

	if err := s.pedidos.Crear(a); err != nil {
		return err
	}

	juguete.Stock -= a.Cantidad
	return s.juguetes.Actualizar(&juguete)
}

func (s *PedidoService) ObtenerPorID(id uint) (models.Pedido, error) {
	a, ok := s.pedidos.ObtenerPorID(id)
	if !ok {
		return models.Pedido{}, ErrNoEncontrado
	}
	return a, nil
}

func (s *PedidoService) Listar() ([]models.Pedido, error) {
	return s.pedidos.Listar()
}

// Cancelar cancela un pedido aplicando R4 y R5.
// TODO (R4): solo se puede cancelar un pedido en estado PENDIENTE.
// TODO (R5): al cancelar, la cantidad se repone al stock del juguete.
func (s *PedidoService) Cancelar(id uint) error {
	pedido, ok := s.pedidos.ObtenerPorID(id)
	if !ok {
		return ErrNoEncontrado
	}

	if pedido.Estado != models.EstadoPendiente {
		return ErrEstadoInvalido
	}

	pedido.Estado = models.EstadoCancelado
	if err := s.pedidos.Actualizar(&pedido); err != nil {
		return err
	}

	juguete, ok := s.juguetes.ObtenerPorID(pedido.JugueteID)
	if !ok {
		return ErrReferenciaInvalida
	}
	juguete.Stock += pedido.Cantidad
	return s.juguetes.Actualizar(&juguete)
}
