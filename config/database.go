package config

import (
	"blockchain_log_peminjaman_barang/models"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func ConnectDB() {
	_ = godotenv.Load()

	host := getEnv("DB_HOST", "127.0.0.1")
	port := getEnv("DB_PORT", "3306")
	user := getEnv("DB_USER", "root")
	pass := getEnv("DB_PASS", "")
	name := getEnv("DB_NAME", "blockchain_peminjaman_lab")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, pass, host, port, name)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal koneksi ke MySQL Laragon: ", err)
	}

	err = db.AutoMigrate(&models.Peminjaman{}, &models.Block{})
	if err != nil {
		log.Fatal("Gagal membuat tabel: ", err)
	}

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
