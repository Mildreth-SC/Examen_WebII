package services

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/joancema/examen-jugueteria/internal/models"
	"github.com/joancema/examen-jugueteria/internal/storage"
)

// Test propio CP3: PedidoService con repositorios en memoria (fake).
func TestPedidoService_StockInsuficiente(t *testing.T) {
	juguetes := storage.NuevoJugueteMemoria()
	clientes := storage.NuevoClienteMemoria()
	pedidos := storage.NuevoPedidoMemoria()

	j := models.Juguete{Nombre: "Carro", PrecioUnitario: 8.5, Stock: 2, Activo: true}
	require.NoError(t, juguetes.Crear(&j))
	c := models.Cliente{Nombre: "Ana", Cedula: "1310000001", Telefono: "0990000001"}
	require.NoError(t, clientes.Crear(&c))

	svc := NuevoPedidoService(pedidos, juguetes, clientes)
	err := svc.Crear(&models.Pedido{JugueteID: j.ID, ClienteID: c.ID, Cantidad: 5})
	require.ErrorIs(t, err, ErrStockInsuficiente)
}
