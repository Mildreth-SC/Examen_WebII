package storage

import (
	"gorm.io/gorm"

	"github.com/joancema/examen-jugueteria/internal/models"
)

// TAREA (CP2): Implemente PedidoGORM contra la interfaz PedidoRepository.
//
// Reglas:
//   - NO cambie el nombre del tipo, del constructor ni las firmas de los métodos.
//   - Guíese por JugueteGORM: es el mismo patrón con una entidad distinta.
//   - Recuerde: aquí NO va lógica de negocio. Solo persistencia.
type PedidoGORM struct {
	db *gorm.DB
}

func NuevoPedidoGORM(db *gorm.DB) *PedidoGORM {
	return &PedidoGORM{db: db}
}

func (r *PedidoGORM) Crear(a *models.Pedido) error {
	return r.db.Create(a).Error
}

func (r *PedidoGORM) ObtenerPorID(id uint) (models.Pedido, bool) {
	var a models.Pedido
	if err := r.db.First(&a, id).Error; err != nil {
		return models.Pedido{}, false
	}
	return a, true
}

func (r *PedidoGORM) Listar() ([]models.Pedido, error) {
	var lista []models.Pedido
	err := r.db.Find(&lista).Error
	return lista, err
}

func (r *PedidoGORM) Actualizar(a *models.Pedido) error {
	return r.db.Save(a).Error
}
