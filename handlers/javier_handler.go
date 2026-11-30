package handlers

import "github.com/gofiber/fiber/v2"

// TODO Javier: Terima data form, simpan ke tabel peminjamans, hitung hash, dan tambah blok baru
func CreatePeminjaman(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "OK",
		"pesan":  "Ruang kosong fitur Create Peminjaman (Javier)",
	})
}

// TODO Javier: Ambil seluruh rantai blok dari tabel blocks untuk ditampilkan
func GetBlocks(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "OK",
		"pesan":  "Ruang kosong fitur Get Blocks (Javier)",
	})
}
