package models

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

type Block struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	IndexBlock   int    `gorm:"not null" json:"index_block"`
	PeminjamanID uint   `gorm:"not null" json:"peminjaman_id"`
	Timestamp    string `gorm:"type:varchar(50);not null" json:"timestamp"`
	DataHash     string `gorm:"type:varchar(64);not null" json:"data_hash"`
	PrevHash     string `gorm:"type:varchar(64);not null" json:"prev_hash"`
	Hash         string `gorm:"type:varchar(64);not null" json:"hash"`
}

// HitungDataHash mengubah data asli peminjaman menjadi hash SHA-256 (64 karakter)
func HitungDataHash(p Peminjaman) string {
	record := fmt.Sprintf("%s|%s|%s|%s", p.NamaPeminjam, p.NIM, p.NamaAlat, p.TanggalPinjam)
	hash := sha256.Sum256([]byte(record))
	return hex.EncodeToString(hash[:])
}

// HitungBlockHash menghitung hash dari satu blok utuh beserta prev_hash-nya
func HitungBlockHash(b Block) string {
	record := fmt.Sprintf("%d|%d|%s|%s|%s", b.IndexBlock, b.PeminjamanID, b.Timestamp, b.DataHash, b.PrevHash)
	hash := sha256.Sum256([]byte(record))
	return hex.EncodeToString(hash[:])
}

// BuatGenesisBlock membuat Blok #0 sebagai awal rantai blockchain
func BuatGenesisBlock() Block {
	genesis := Block{
		IndexBlock:   0,
		PeminjamanID: 0,
		Timestamp:    time.Now().Format(time.RFC3339),
		DataHash:     "GENESIS_BLOCK_LAB",
		PrevHash:     "0",
	}
	genesis.Hash = HitungBlockHash(genesis)
	return genesis
}
