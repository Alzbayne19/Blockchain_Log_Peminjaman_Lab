package config

import (
	"blockchain_log_peminjaman_barang/models"
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "root:@tcp(127.0.0.1:3306)/blockchain_peminjaman_lab?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal koneksi ke MySQL Laragon: ", err)
	}

	// Otomatis membuat tabel peminjamans dan blocks di database blockchain_peminjaman_lab
	err = db.AutoMigrate(&models.Peminjaman{}, &models.Block{})
	if err != nil {
		log.Fatal("Gagal membuat tabel: ", err)
	}

	// Jika tabel blocks masih kosong, otomatis buat Genesis Block (Blok #0)
	var count int64
	db.Model(&models.Block{}).Count(&count)
	if count == 0 {
		genesis := models.BuatGenesisBlock()
		db.Create(&genesis)
		fmt.Println("Genesis Block (Blok #0) berhasil dibuat!")
	}

	DB = db
	fmt.Println("Koneksi MySQL berhasil!")
}
