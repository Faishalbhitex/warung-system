package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib" // Import the stdlib wrapper for pgxpool
	"github.com/jmoiron/sqlx"
	_ "github.com/jackc/pgx/v5/stdlib" // Import for side effect to register "pgx" driver
)

// InitPostgresDB menginisialisasi koneksi ke PostgreSQL menggunakan sqlx dengan driver pgx.
// Mengembalikan instance *sqlx.DB yang terkonfigurasi.
func InitPostgresDB(ctx context.Context, dsn string) (*sqlx.DB, error) {
	// Konfigurasi pgxpool
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("database: gagal parse DSN: %w", err)
	}

	// Set beberapa konfigurasi koneksi pool (opsional, bisa disesuaikan)
	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	// Buat pool koneksi pgx
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("database: gagal membuat koneksi pool pgx: %w", err)
	}

	// Ping database untuk memverifikasi koneksi
	err = pool.Ping(ctx)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("database: gagal ping database: %w", err)
	}

	// Bungkus pgxpool.Pool dengan sqlx.NewDb menggunakan stdlib wrapper.
	db := sqlx.NewDb(stdlib.OpenDBFromPool(pool), "pgx")

	// Pastikan koneksi berhasil divalidasi oleh sqlx
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("database: gagal ping database dengan sqlx: %w", err)
	}

	fmt.Println("Koneksi ke PostgreSQL berhasil!")
	return db, nil
}
