# DATABASE SCHEMA (PostgreSQL)

## 1. Tabel: `products`
Menyimpan data barang dagangan (rokok).

| Kolom | Tipe Data | Keterangan |
| :--- | :--- | :--- |
| `id` | SERIAL (PK) | Auto increment |
| `code` | VARCHAR(50) | Unique slug (contoh: `surya_12`) |
| `name` | VARCHAR(100) | Nama tampilan (contoh: "Surya 12 Gudang Garam") |
| `price_bungkus` | BIGINT | Harga jual eceran |
| `price_slop` | BIGINT | Harga jual satu slop (Opsional/0 jika tidak ada) |
| `image_path` | TEXT | Lokasi file gambar di Termux (`img/filename.jpg`) |
| `category` | VARCHAR(50) | Default: 'rokok' |
| `updated_at` | TIMESTAMPTZ | Kapan harga terakhir diubah |
| `created_at` | TIMESTAMPTZ | Kapan data dibuat |

## 2. SQL Initialization (Seed Data)
Gunakan data ini untuk mengisi database awal. Sesuaikan path gambar dengan file yang ada.

```sql
CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    price_bungkus BIGINT NOT NULL,
    price_slop BIGINT DEFAULT 0,
    image_path TEXT,
    category VARCHAR(50) DEFAULT 'rokok',
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- SEED DATA (Harga per Feb 2026)
INSERT INTO products (code, name, price_bungkus, image_path) VALUES
-- 20k Kebawah
('ale', 'Ale-Ale / Rokok Ale', 17000, 'img/ale_bold.jpg'),
('dte', 'DTE Filter', 18000, 'img/dte_filter.jpg'),
('ga_bold', 'GA Bold', 18000, 'img/ga_bold.jpg'),
('marlin', 'Marlin Bold', 18000, 'img/marlin_bold.jpg'),
('ga_click', 'GA Click', 18000, 'img/ga_click.jpg'),
('gg_merah', 'Gudang Garam Merah', 20000, 'img/gudang_garam_merah.jpg'),

-- 21k - 30k
('surya_12', 'Surya 12', 27000, 'img/surya_12.jpg'),
('dji_sam_soe', 'Dji Sam Soe (234)', 27000, 'img/dji_sam_soe.jpg'),
('country', 'Country', 28000, 'img/country.jpg'),
('pensil_cokelat', 'Pensil Cokelat', 30000, 'img/pensil_cokelat.jpg'),
('pensil_putih', 'Pensil Putih', 30000, 'img/pensil_putih.jpg'),
('class_mild', 'Class Mild', 30000, 'img/class_mild.jpg'),

-- 31k - 40k
('sampoerna_mild', 'Sampoerna Mild', 35000, 'img/sampoerna_mild.jpg'),
('la_ice', 'LA Ice', 35000, 'img/la_ice.jpg'),
('surya_16', 'Surya 16', 37000, 'img/surya_16.jpg'),
('la_bold', 'LA Bold', 39000, 'img/la_bold.jpg'),
('malboro_black', 'Marlboro Black', 40000, 'img/malboro_black.jpg')
ON CONFLICT (code) DO NOTHING;

-- ALTER TABLE UNTUK FASE 4 (OPTIMALISASI GAMBAR)
ALTER TABLE products ADD COLUMN telegram_file_id TEXT;

