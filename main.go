package main

import (
	"blockchain_log_peminjaman_barang/config"
	"blockchain_log_peminjaman_barang/handlers"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	config.ConnectDB()

	app := fiber.New()
	app.Use(cors.New())

	// Sajikan file HTML dari folder public
	app.Static("/", "./public")

	api := app.Group("/api")

	// Route Javier
	api.Post("/pinjam", handlers.CreatePeminjaman)
	api.Get("/blocks", handlers.GetBlocks)

	// Route Naya
	api.Get("/peminjaman", handlers.GetPeminjaman)
	api.Get("/verify", handlers.VerifyBlockchain)

	log.Fatal(app.Listen(":3000"))
}
