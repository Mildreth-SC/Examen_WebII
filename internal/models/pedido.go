package models

import "gorm.io/gorm"

// TAREA (CP1): Complete los campos de Pedido según lo que muestran las pantallas.
//
// Pistas de trabajo:
//   - Un Pedido referencia a un Juguete y a un Cliente (claves foráneas).
//   - Recuerde el campo de estado (use las constantes de estados.go) y el total.
//   - Los tests de acceptance/ compilan contra los nombres EXACTOS de los campos.

// TAREA (CP1): Complete los campos de Pedido según lo que muestran las pantallas.
type Pedido struct {
	gorm.Model

	ClienteID uint    `gorm:"not null" json:"cliente_id"`
	Cliente   Cliente `gorm:"foreignKey:ClienteID"`

	JugueteID uint    `gorm:"not null" json:"juguete_id"`
	Juguete   Juguete `gorm:"foreignKey:JugueteID"`

	Cantidad uint    `gorm:"not null" json:"cantidad"`
	Estado   string  `gorm:"size:20;not null" json:"estado"`
	Total    float64 `gorm:"not null" json:"total"`
}
