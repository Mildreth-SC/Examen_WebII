package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/joancema/examen-jugueteria/internal/models"
	"github.com/joancema/examen-jugueteria/internal/services"
	"github.com/joancema/examen-jugueteria/internal/storage"
)

// Test propio CP3: PedidoHandler con httptest.
func TestPedidoHandler_CrearReferenciaInvalida(t *testing.T) {
	juguetes := storage.NuevoJugueteMemoria()
	clientes := storage.NuevoClienteMemoria()
	pedidos := storage.NuevoPedidoMemoria()

	c := models.Cliente{Nombre: "Ana", Cedula: "1310000001", Telefono: "0990000001"}
	require.NoError(t, clientes.Crear(&c))

	svc := services.NuevoPedidoService(pedidos, juguetes, clientes)
	h := NuevoPedidoHandler(svc)

	body := `{"juguete_id":99999,"cliente_id":1,"cantidad":1}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pedidos", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.Crear(rec, req)

	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
}
