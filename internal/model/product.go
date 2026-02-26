package model

import (
	"database/sql" // Tambahkan import ini
	"time"
)

// Product merepresentasikan data produk barang dagangan (rokok) dari tabel 'products'.
type Product struct {
	ID           int64     `db:"id"`
	Code         string    `db:"code"`
	Name         string    `db:"name"`
	PriceBungkus int64     `db:"price_bungkus"`
	PriceSlop    int64     `db:"price_slop"`
	ImagePath    string    `db:"image_path"`
	Category     string    `db:"category"`
	UpdatedAt    time.Time `db:"updated_at"`
	CreatedAt    time.Time `db:"created_at"`
	TelegramFileID sql.NullString `db:"telegram_file_id"` // Tambahkan ini
}
