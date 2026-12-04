package handlers

import (
	"fmt"

	"blockchain_log_peminjaman_barang/config"
	"blockchain_log_peminjaman_barang/models"

	"github.com/gofiber/fiber/v2"
)

func GetPeminjaman(c *fiber.Ctx) error {
	var list []models.Peminjaman
	if err := config.DB.Order("id desc").Find(&list).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status": "ERROR",
			"pesan":  "Gagal mengambil data peminjaman",
		})
	}
	return c.Status(200).JSON(fiber.Map{
		"status":     "SUCCESS",
		"total_data": len(list),
		"data":       list,
	})
}

func VerifyBlockchain(c *fiber.Ctx) error {
	var blocks []models.Block
	if err := config.DB.Order("index_block asc").Find(&blocks).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"status": "ERROR",
			"pesan":  "Gagal mengambil data blockchain",
		})
	}

	masalah := []fiber.Map{}
	tambah := func(b models.Block, jenis, ket string) {
		masalah = append(masalah, fiber.Map{
			"index_block":   b.IndexBlock,
			"peminjaman_id": b.PeminjamanID,
			"jenis_error":   jenis,
			"keterangan":    ket,
		})
	}

	for i, block := range blocks {
		if models.HitungBlockHash(block) != block.Hash {
			tambah(block, "BLOCK_HASH_INVALID",
				fmt.Sprintf("Hash Blok #%d tidak cocok dengan hasil perhitungan ulang", block.IndexBlock))
		}

		if i > 0 && block.PrevHash != blocks[i-1].Hash {
			tambah(block, "BROKEN_CHAIN",
				fmt.Sprintf("prev_hash Blok #%d tidak sama dengan hash Blok #%d", block.IndexBlock, blocks[i-1].IndexBlock))
		}

		if block.PeminjamanID > 0 {
			var p models.Peminjaman
			res := config.DB.Where("id = ?", block.PeminjamanID).Limit(1).Find(&p)
			if res.Error != nil || res.RowsAffected == 0 {
				tambah(block, "DATA_DELETED",
					fmt.Sprintf("Data peminjaman ID %d tidak ditemukan di MySQL (Blok #%d)", block.PeminjamanID, block.IndexBlock))
			} else if models.HitungDataHash(p) != block.DataHash {
				tambah(block, "DATA_MISMATCH",
					fmt.Sprintf("Hash data peminjaman ID %d di MySQL tidak cocok dengan data_hash pada Blok #%d", block.PeminjamanID, block.IndexBlock))
			}
		}
	}

	if len(masalah) == 0 {
		return c.Status(200).JSON(fiber.Map{
			"status":       "VALID",
			"pesan":        "Semua data peminjaman asli dan rantai blockchain utuh",
			"total_blocks": len(blocks),
			"masalah":      masalah,
		})
	}
	return c.Status(200).JSON(fiber.Map{
		"status":       "MANIPULATED",
		"pesan":        "PERINGATAN! Terdeteksi manipulasi data atau kerusakan rantai blockchain",
		"total_blocks": len(blocks),
		"masalah":      masalah,
	})
}
