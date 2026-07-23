// ARCHIVO BLOQUEADO — NO MODIFICAR
package services

import (
	"github.com/joancema/examen-jugueteria/internal/models"
	"github.com/joancema/examen-jugueteria/internal/storage"
)

// JugueteService contiene la lógica de negocio de la Entidad A.
// Está completo: úselo como ejemplo de cómo un service valida datos,
// devuelve errores de dominio y delega la persistencia al repository.
type JugueteService struct {
	repo storage.JugueteRepository
}

func NuevoJugueteService(repo storage.JugueteRepository) *JugueteService {
	return &JugueteService{repo: repo}
}

func (s *JugueteService) Crear(h *models.Juguete) error {
	if h.Nombre == "" || h.PrecioUnitario <= 0 {
		return ErrDatosInvalidos
	}
	return s.repo.Crear(h)
}

func (s *JugueteService) ObtenerPorID(id uint) (models.Juguete, error) {
	h, ok := s.repo.ObtenerPorID(id)
	if !ok {
		return models.Juguete{}, ErrNoEncontrado
	}
	return h, nil
}

func (s *JugueteService) Listar() ([]models.Juguete, error) {
	return s.repo.Listar()
}
