package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"warung-system/internal/model" // Import model product
)

// ProductRepository mendefinisikan interface untuk operasi database terkait produk.
type ProductRepository interface {
	GetProductByCode(ctx context.Context, code string) (*model.Product, error)
	GetProductByName(ctx context.Context, name string) (*model.Product, error) // Tambahkan ini
	GetAllProducts(ctx context.Context) ([]model.Product, error)
	UpdateFileID(ctx context.Context, productID int64, fileID sql.NullString) error // Tambahkan ini
	// Metode lain bisa ditambahkan di sini (misal: CreateProduct, UpdateProduct, DeleteProduct)
}

// productRepository adalah implementasi konkret dari ProductRepository.
type productRepository struct {
	db *sqlx.DB
}

// NewProductRepository membuat instance baru dari ProductRepository.
func NewProductRepository(db *sqlx.DB) ProductRepository {
	return &productRepository{db: db}
}

// GetProductByCode mengambil satu produk berdasarkan kodenya.
func (r *productRepository) GetProductByCode(ctx context.Context, code string) (*model.Product, error) {
	var product model.Product
	query := `SELECT id, code, name, price_bungkus, price_slop, image_path, category, updated_at, created_at, telegram_file_id FROM products WHERE code = $1`

	err := r.db.GetContext(ctx, &product, query, code)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Produk tidak ditemukan
		}
		return nil, fmt.Errorf("repository: gagal mengambil produk dengan kode %s: %w", code, err)
	}
	return &product, nil
}

// GetAllProducts mengambil semua produk.
func (r *productRepository) GetAllProducts(ctx context.Context) ([]model.Product, error) {
	var products []model.Product
	query := `SELECT id, code, name, price_bungkus, price_slop, image_path, category, updated_at, created_at, telegram_file_id FROM products ORDER BY name ASC`

	err := r.db.SelectContext(ctx, &products, query)
	if err != nil {
		return nil, fmt.Errorf("repository: gagal mengambil semua produk: %w", err)
	}
	return products, nil
}

// GetProductByName mengambil satu produk berdasarkan namanya.
func (r *productRepository) GetProductByName(ctx context.Context, name string) (*model.Product, error) {
	var product model.Product
	// Gunakan ILIKE untuk pencarian nama yang tidak case-sensitive
	query := `SELECT id, code, name, price_bungkus, price_slop, image_path, category, updated_at, created_at, telegram_file_id FROM products WHERE name ILIKE $1`

	err := r.db.GetContext(ctx, &product, query, name)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Produk tidak ditemukan
		}
		return nil, fmt.Errorf("repository: gagal mengambil produk dengan nama %s: %w", name, err)
	}
	return &product, nil
}

// UpdateFileID memperbarui kolom telegram_file_id untuk produk tertentu.
func (r *productRepository) UpdateFileID(ctx context.Context, productID int64, fileID sql.NullString) error {
	query := `UPDATE products SET telegram_file_id = $1, updated_at = NOW() WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, fileID, productID)
	if err != nil {
		return fmt.Errorf("repository: gagal memperbarui telegram_file_id untuk produk %d: %w", productID, err)
	}
	return nil
}
