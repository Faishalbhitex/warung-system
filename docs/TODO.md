# TODO LIST - WARUNG BOT

## Fase 1: Setup & Database
- [x] Initialize Go Module (`go mod init warung-system`) & Install dependencies.
- [x] Buat file `internal/config` dan `pkg/database`.
- [x] Eksekusi Schema SQL ke PostgreSQL Termux via `psql` command.
- [x] Tambahkan kolom `telegram_file_id` ke tabel `products`.

## Fase 2: Core Logic
- [x] Buat Struct Model `Product` di `internal/model`.
- [x] Implementasi Repository `GetAllProducts` dan `GetProductByName`.

## Fase 3: Bot Integration
- [x] Buat `main.go` dasar.
- [x] Implementasi Handler `/start` menampilkan Keyboard Menu dengan panduan.
- [x] Implementasi Handler text message (mendeteksi input nama rokok -> kirim info teks & harga, kalkulasi harga slop, emoji rokok, hapus pesan "memproses...").
- [x] Implementasi Handler `/img <nama_rokok>` (kirim foto & harga, kalkulasi harga slop, hapus pesan "memproses...").
- [x] Test Run di Termux (termasuk penanganan timeout).

## Fase 4: Pengembangan Lanjutan
- [x] Update `Config` struct untuk membaca `ADMIN_TELEGRAM_IDS` sebagai `[]int64`.
- [x] **Optimalisasi Gambar Input:**
    - [x] Menerapkan pengiriman gambar yang lebih efisien (menggunakan Telegram `file_id` caching).
    - [x] Mengatasi isu timeout jaringan saat mengirim gambar (dengan caching `file_id` dan context timeout).
- [x] **Update Data & Fitur Baru:**
    - [x] Rebranding "Ale-Ale" menjadi "Ale Bold" di database.
    - [x] Menambahkan command `/list` atau `/daftar` (Basic implementation).

- [ ] **Perbaikan UI/UX (Next Session):**
    - [ ] **Update `/start`:** Perbarui teks panduan agar mencakup info tentang command `/list` dan nama produk baru "Ale Bold".
    - [ ] **Logic `/daftar`:** Ubah menjadi sistem kategori.
        - Input `/daftar` -> Tampilkan menu "Gunakan: /daftar rokok".
        - Input `/daftar rokok` -> Tampilkan list harga rokok.
    - [ ] **Formatting List:** Rapikan tampilan teks `/daftar` (align text agar tidak "mereng-mereng").
    - [ ] **Reply Keyboard Issue:** Investigasi kenapa keyboard tidak muncul di device lain (cek apakah perlu trigger `/start` ulang atau persisten).

- [ ] **Sistem CRUD dengan RBAC (Role-Based Access Control):**
    - [ ] Merancang dan mengimplementasikan model untuk pengguna/admin dan hak akses.
    - [ ] Mengembangkan fitur untuk membuat, memperbarui, dan menghapus produk melalui perintah bot.
    - [ ] Menerapkan otentikasi dan otorisasi (AuthN-AuthZ) berdasarkan user ID Telegram untuk admin.
