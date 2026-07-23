package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/joancema/examen-jugueteria/internal/models"
	"github.com/joancema/examen-jugueteria/internal/services"
)

// TAREA (CP3): Implemente PedidoHandler.
//
// Reglas:
//   - NO cambie el nombre del tipo, del constructor ni las firmas de los métodos.
//   - Mapeo de errores de dominio a status codes (los tests lo verifican):
//       ErrDatosInvalidos     -> 422 Unprocessable Entity
//       ErrReferenciaInvalida -> 422 Unprocessable Entity
//       ErrStockInsuficiente  -> 409 Conflict
//       ErrEstadoInvalido     -> 409 Conflict
//       ErrNoEncontrado       -> 404 Not Found
//       cualquier otro error  -> 500 Internal Server Error
type PedidoHandler struct {
	servicio *services.PedidoService
}

func NuevoPedidoHandler(s *services.PedidoService) *PedidoHandler {
	return &PedidoHandler{servicio: s}
}

func mapearErrorPedido(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrDatosInvalidos),
		errors.Is(err, services.ErrReferenciaInvalida):
		RespondError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, services.ErrStockInsuficiente),
		errors.Is(err, services.ErrEstadoInvalido):
		RespondError(w, http.StatusConflict, err.Error())
	case errors.Is(err, services.ErrNoEncontrado):
		RespondError(w, http.StatusNotFound, err.Error())
	default:
		RespondError(w, http.StatusInternalServerError, err.Error())
	}
}

func (h *PedidoHandler) Crear(w http.ResponseWriter, r *http.Request) {
	var pedido models.Pedido
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		RespondError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	if err := h.servicio.Crear(&pedido); err != nil {
		mapearErrorPedido(w, err)
		return
	}
	RespondJSON(w, http.StatusCreated, pedido)
}

func (h *PedidoHandler) Listar(w http.ResponseWriter, r *http.Request) {
	lista, err := h.servicio.Listar()
	if err != nil {
		RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	RespondJSON(w, http.StatusOK, lista)
}

func (h *PedidoHandler) ObtenerPorID(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		RespondError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	pedido, err := h.servicio.ObtenerPorID(uint(id))
	if err != nil {
		mapearErrorPedido(w, err)
		return
	}
	RespondJSON(w, http.StatusOK, pedido)
}

func (h *PedidoHandler) Cancelar(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		RespondError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	if err := h.servicio.Cancelar(uint(id)); err != nil {
		mapearErrorPedido(w, err)
		return
	}

	pedido, err := h.servicio.ObtenerPorID(uint(id))
	if err != nil {
		mapearErrorPedido(w, err)
		return
	}
	RespondJSON(w, http.StatusOK, pedido)
}
