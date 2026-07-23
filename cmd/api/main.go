// ARCHIVO BLOQUEADO — NO MODIFICAR
package main

import (
	"log"
	"net/http"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/joancema/examen-jugueteria/internal/handlers"
	"github.com/joancema/examen-jugueteria/internal/models"
	"github.com/joancema/examen-jugueteria/internal/services"
	"github.com/joancema/examen-jugueteria/internal/storage"
)

func main() {
	db, err := gorm.Open(sqlite.Open("jugueteria.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("no se pudo abrir la base de datos: %v", err)
	}

	if err := db.AutoMigrate(
		&models.Juguete{},
		&models.Cliente{},
		&models.Pedido{},
	); err != nil {
		log.Fatalf("error en la migración: %v", err)
	}

	sembrarJuguetes(db)

	// Repositories (GORM)
	jugueteRepo := storage.NuevoJugueteGORM(db)
	clienteRepo := storage.NuevoClienteGORM(db)
	pedidoRepo := storage.NuevoPedidoGORM(db)

	// Services
	jugueteSvc := services.NuevoJugueteService(jugueteRepo)
	clienteSvc := services.NuevoClienteService(clienteRepo)
	pedidoSvc := services.NuevoPedidoService(pedidoRepo, jugueteRepo, clienteRepo)

	// Handlers + Router
	router := handlers.NuevoRouter(
		handlers.NuevoJugueteHandler(jugueteSvc),
		handlers.NuevoClienteHandler(clienteSvc),
		handlers.NuevoPedidoHandler(pedidoSvc),
	)

	log.Println("API de la juguetería escuchando en http://localhost:8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}

// sembrarJuguetes carga el catálogo inicial solo si la tabla está vacía.
// Los clientes y pedidos se crean vía API.
func sembrarJuguetes(db *gorm.DB) {
	var total int64
	db.Model(&models.Juguete{}).Count(&total)
	if total > 0 {
		return
	}
	iniciales := []models.Juguete{
		{Nombre: "Carro a control remoto", PrecioUnitario: 8.50, Stock: 10, Activo: true},
		{Nombre: "Rompecabezas 1000 piezas", PrecioUnitario: 6.00, Stock: 4, Activo: true},
		{Nombre: "Muñeca clásica", PrecioUnitario: 5.00, Stock: 2, Activo: true},
		{Nombre: "Tren antiguo", PrecioUnitario: 15.00, Stock: 3, Activo: false},
	}
	for i := range iniciales {
		db.Create(&iniciales[i])
	}
}
