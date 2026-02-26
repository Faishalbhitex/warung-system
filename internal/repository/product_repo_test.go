package repository_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/jackc/pgx/v5/stdlib" // PostgreSQL driver for database/sql

	"warung-system/internal/model"
	"warung-system/internal/repository"
)

var testDB *sqlx.DB

func TestMain(m *testing.M) {
	// Setup test database connection
	// Menggunakan DSN dari environment variable untuk koneksi ke database lokal
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		// Contoh DSN untuk development/testing lokal.
		// Pastikan PostgreSQL berjalan dan database 'warung_test_db' ada,
		// serta user 'shal' dengan password 'password' (atau sesuaikan).
		dsn = "postgres://shal:password@localhost:5432/warung_test_db?sslmode=disable"
		log.Println("TEST_DB_DSN not set, using default:", dsn)
	}

	var err error
	testDB, err = sqlx.Connect("pgx", dsn)
	if err != nil {
		log.Fatalf("Gagal terhubung ke test database: %v", err)
	}
	defer testDB.Close()

	// Pastikan database kosong sebelum dan setelah setiap test run
	if err := clearTestDB(); err != nil {
		log.Fatalf("Gagal membersihkan test database: %v", err)
	}

	// Run tests
	code := m.Run()

	// Clean up after tests (optional, can be done before if preferred)
	if err := clearTestDB(); err != nil {
		log.Fatalf("Gagal membersihkan test database setelah run: %v", err)
	}

	os.Exit(code)
}

func clearTestDB() error {
	_, err := testDB.Exec("DELETE FROM products")
	if err != nil {
		return fmt.Errorf("gagal menghapus data dari tabel products: %w", err)
	}
	_, err = testDB.Exec("ALTER SEQUENCE products_id_seq RESTART WITH 1")
	if err != nil {
		return fmt.Errorf("gagal mereset sequence products_id_seq: %w", err)
	}
	return nil
}

func createDummyProduct(t *testing.T, repo repository.ProductRepository) *model.Product {
	product := &model.Product{
		Code:         "dummy_code",
		Name:         "Dummy Product",
		PriceBungkus: 15000,
		PriceSlop:    0,
		ImagePath:    "img/dummy.jpg",
		Category:     "rokok",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Karena repository tidak memiliki metode CreateProduct,
	// kita akan insert langsung ke database untuk kebutuhan test.
	query := `INSERT INTO products (code, name, price_bungkus, price_slop, image_path, category, created_at, updated_at)
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`
	err := testDB.QueryRow(query,
		product.Code, product.Name, product.PriceBungkus, product.PriceSlop,
		product.ImagePath, product.Category, product.CreatedAt, product.UpdatedAt).Scan(&product.ID)
	if err != nil {
		t.Fatalf("Gagal insert dummy product: %v", err)
	}
	return product
}

func TestGetProductByCode(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewProductRepository(testDB)

	// Clear DB for this test specifically
	if err := clearTestDB(); err != nil {
		t.Fatalf("Gagal membersihkan DB: %v", err)
	}

	dummyProduct := createDummyProduct(t, repo)

	// Test case 1: Product ditemukan berdasarkan code
	foundProduct, err := repo.GetProductByCode(ctx, dummyProduct.Code)
	if err != nil {
		t.Errorf("GetProductByCode mengembalikan error: %v", err)
	}
	if foundProduct == nil {
		t.Error("GetProductByCode tidak menemukan produk yang seharusnya ada")
	}
	if foundProduct.ID != dummyProduct.ID || foundProduct.Name != dummyProduct.Name {
		t.Errorf("Produk yang ditemukan tidak sesuai. Expected: %+v, Got: %+v", dummyProduct, foundProduct)
	}

	// Test case 2: Product tidak ditemukan
	notFoundProduct, err := repo.GetProductByCode(ctx, "non_existent_code")
	if err != nil {
		t.Errorf("GetProductByCode mengembalikan error untuk produk tidak ada: %v", err)
	}
	if notFoundProduct != nil {
		t.Error("GetProductByCode menemukan produk yang seharusnya tidak ada")
	}
}

func TestGetProductByName(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewProductRepository(testDB)

	// Clear DB for this test specifically
	if err := clearTestDB(); err != nil {
		t.Fatalf("Gagal membersihkan DB: %v", err)
	}

	dummyProduct := createDummyProduct(t, repo)

	// Test case 1: Product ditemukan berdasarkan name (case-insensitive)
	foundProduct, err := repo.GetProductByName(ctx, dummyProduct.Name)
	if err != nil {
		t.Errorf("GetProductByName mengembalikan error: %v", err)
	}
	if foundProduct == nil {
		t.Error("GetProductByName tidak menemukan produk yang seharusnya ada")
	}
	if foundProduct.ID != dummyProduct.ID || foundProduct.Code != dummyProduct.Code {
		t.Errorf("Produk yang ditemukan tidak sesuai. Expected: %+v, Got: %+v", dummyProduct, foundProduct)
	}

	// Test case 2: Product ditemukan berdasarkan name (dengan case berbeda)
	foundProductCase, err := repo.GetProductByName(ctx, "dUMmy PrOdUct")
	if err != nil {
		t.Errorf("GetProductByName mengembalikan error untuk case-insensitive: %v", err)
	}
	if foundProductCase == nil {
		t.Error("GetProductByName tidak menemukan produk dengan case berbeda")
	}

	// Test case 3: Product tidak ditemukan
	notFoundProduct, err := repo.GetProductByName(ctx, "Non Existent Name")
	if err != nil {
		t.Errorf("GetProductByName mengembalikan error untuk produk tidak ada: %v", err)
	}
	if notFoundProduct != nil {
		t.Error("GetProductByName menemukan produk yang seharusnya tidak ada")
	}
}

func TestGetAllProducts(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewProductRepository(testDB)

	// Clear DB for this test specifically
	if err := clearTestDB(); err != nil {
		t.Fatalf("Gagal membersihkan DB: %v", err)
	}

	// Test case 1: Tidak ada produk
	products, err := repo.GetAllProducts(ctx)
	if err != nil {
		t.Errorf("GetAllProducts mengembalikan error saat DB kosong: %v", err)
	}
	if len(products) != 0 {
		t.Errorf("Expected 0 products, got %d", len(products))
	}

	// Tambahkan beberapa produk
	createDummyProduct(t, repo)
	createDummyProduct(t, repo) // Tambah satu lagi

	// Test case 2: Ada produk
	products, err = repo.GetAllProducts(ctx)
	if err != nil {
		t.Errorf("GetAllProducts mengembalikan error: %v", err)
	}
	if len(products) != 2 {
		t.Errorf("Expected 2 products, got %d", len(products))
	}

	// Pastikan produk diurutkan berdasarkan nama (sesuai query)
	if products[0].Name >= products[1].Name { // Simple check, assuming distinct names for dummy
		t.Errorf("Produk tidak diurutkan berdasarkan nama")
	}
}
