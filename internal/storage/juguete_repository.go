// ARCHIVO BLOQUEADO — NO MODIFICAR
package storage

import "github.com/joancema/examen-jugueteria/internal/models"

// JugueteRepository define el contrato de persistencia de la Entidad A.
type JugueteRepository interface {
	Crear(h *models.Juguete) error
	ObtenerPorID(id uint) (models.Juguete, bool)
	Listar() ([]models.Juguete, error)
	Actualizar(h *models.Juguete) error
}
