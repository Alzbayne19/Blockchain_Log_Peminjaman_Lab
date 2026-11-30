package models

type Peminjaman struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	NamaPeminjam  string `gorm:"type:varchar(100);not null" json:"nama_peminjam"`
	NIM           string `gorm:"type:varchar(20);not null" json:"nim"`
	NamaAlat      string `gorm:"type:varchar(100);not null" json:"nama_alat"`
	TanggalPinjam string `gorm:"type:varchar(20);not null" json:"tanggal_pinjam"`
}
