package models

type Peminjaman struct {
	ID            uint   `json:"id" gorm:"primaryKey;autoIncrement"`
	NamaPeminjam  string `json:"nama_peminjam" gorm:"type:varchar(100);not null"`
	NIM           string `json:"nim" gorm:"type:varchar(20);not null"`
	NamaAlat      string `json:"nama_alat" gorm:"type:varchar(100);not null"`
	TanggalPinjam string `json:"tanggal_pinjam" gorm:"type:varchar(20);not null"`
}
