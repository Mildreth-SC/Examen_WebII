// ARCHIVO BLOQUEADO — NO MODIFICAR
package storage

import (
	"sync"

	"github.com/joancema/examen-jugueteria/internal/models"
)

// JugueteMemoria implementa JugueteRepository en memoria.
// Se usa en los tests de reglas de negocio como fake del repositorio real.
type JugueteMemoria struct {
	mu     sync.Mutex
	datos  map[uint]models.Juguete
	nextID uint
}

func NuevoJugueteMemoria() *JugueteMemoria {
	return &JugueteMemoria{datos: make(map[uint]models.Juguete), nextID: 1}
}

func (r *JugueteMemoria) Crear(h *models.Juguete) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	h.ID = r.nextID
	r.nextID++
	r.datos[h.ID] = *h
	return nil
}

func (r *JugueteMemoria) ObtenerPorID(id uint) (models.Juguete, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	h, ok := r.datos[id]
	return h, ok
}

func (r *JugueteMemoria) Listar() ([]models.Juguete, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := make([]models.Juguete, 0, len(r.datos))
	for _, h := range r.datos {
		lista = append(lista, h)
	}
	return lista, nil
}

func (r *JugueteMemoria) Actualizar(h *models.Juguete) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.datos[h.ID]; !ok {
		return ErrRegistroNoExiste
	}
	r.datos[h.ID] = *h
	return nil
}
