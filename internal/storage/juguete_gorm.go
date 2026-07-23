// ARCHIVO BLOQUEADO — NO MODIFICAR
package storage

import (
	"gorm.io/gorm"

	"github.com/joancema/examen-jugueteria/internal/models"
)

// JugueteGORM implementa JugueteRepository sobre GORM.
// Esta implementación está completa: úsela como plantilla para ClienteGORM
// y PedidoGORM, que usted debe implementar.
type JugueteGORM struct {
	db *gorm.DB
}

func NuevoJugueteGORM(db *gorm.DB) *JugueteGORM {
	return &JugueteGORM{db: db}
}

func (r *JugueteGORM) Crear(h *models.Juguete) error {
	return r.db.Create(h).Error
}

func (r *JugueteGORM) ObtenerPorID(id uint) (models.Juguete, bool) {
	var h models.Juguete
	if err := r.db.First(&h, id).Error; err != nil {
		return models.Juguete{}, false
	}
	return h, true
}

func (r *JugueteGORM) Listar() ([]models.Juguete, error) {
	var lista []models.Juguete
	err := r.db.Find(&lista).Error
	return lista, err
}

func (r *JugueteGORM) Actualizar(h *models.Juguete) error {
	return r.db.Save(h).Error
}
