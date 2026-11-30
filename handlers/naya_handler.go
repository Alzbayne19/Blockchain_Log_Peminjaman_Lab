package handlers

import "github.com/gofiber/fiber/v2"

// TODO Naya: Ambil seluruh data riwayat peminjaman dari tabel peminjamans
func GetPeminjaman(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "OK",
		"pesan":  "Ruang kosong fitur Get Peminjaman (Naya)",
	})
}

// TODO Naya: Hitung ulang hash data di MySQL dan cocokkan dengan rantai blocks
func VerifyBlockchain(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "OK",
		"pesan":  "Ruang kosong fitur Verify Blockchain (Naya)",
	})
}
