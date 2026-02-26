# ARSITEKTUR APLIKASI (DDD / Layered Lite)

## Struktur Folder

```
.
├── cmd
│   └── bot
│       └── main.go        # Entry point: Load Env, Connect DB, Start Polling
├── internal
│   ├── config
│   │   └── config.go      # Struct untuk .env (DB_DSN, TOKEN)
│   ├── model
│   │   └── product.go     # Struct Go yang mapping ke tabel DB
│   ├── repository
│   │   └── product_repo.go # Logic Query ke DB (GetByCode, GetAll)
│   └── service
│       └── bot_service.go  # Logic Bot (Handle Updates, SendPhoto)
├── pkg
│   └── database
│       └── postgres.go    # Init koneksi sqlx
└── docs
    └── ...
```

## Alur UX (User Experience)
1. **User Start:** User mengetik `/start`.
2. **Menu Grid:** Bot membalas dengan **Custom Keyboard** (bukan inline) yang berisi nama-nama rokok agar tombol besar dan mudah di-tap.
   - Baris 1: Surya 12, Surya 16, Sampoerna
   - Baris 2: Class Mild, LA Bold, Dji Sam Soe
   - dst...
3. **Action:** Saat User menekan tombol "Surya 12":
   - Bot mencari data di DB berdasarkan nama/code.
   - Bot mengirimkan **Foto** (`img/surya_12.jpg`) + **Caption** (Harga: Rp 27.000).

## Environment Termux
- Database Host: `localhost`
- User: `shal`
- DB Name: `warung_db`

