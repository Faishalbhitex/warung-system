package service

import (
	"context" // Tambahkan import ini
	"errors"  // Tambahkan import ini
	"fmt"
	"path/filepath" // Untuk menggabungkan path gambar
	"strings" // Tambahkan import ini
	"time"    // Tambahkan import ini
	"database/sql" // Added for sql.NullString
	"log" // Added for standard logging

	"gopkg.in/telebot.v3"
	"warung-system/internal/config" // Import config (for ImageBaseDir)
	"warung-system/internal/repository" // Import product repository
)

// BotService mendefinisikan interface untuk logika bisnis bot Telegram.
type BotService interface {
	HandleStart(c telebot.Context) error
	HandleProductMessage(c telebot.Context) error
	HandleImageCommand(c telebot.Context) error
	HandleListProducts(c telebot.Context) error // Tambahkan ini
}

// botService adalah implementasi konkret dari BotService.
type botService struct {
	bot        *telebot.Bot
	repo       repository.ProductRepository
	cfg        *config.Config // Untuk mendapatkan base directory gambar
}

// NewBotService membuat instance baru dari BotService.
func NewBotService(b *telebot.Bot, r repository.ProductRepository, cfg *config.Config) BotService {
	return &botService{bot: b, repo: r, cfg: cfg}
}

// HandleStart menangani perintah /start dari user.
// Ini akan mengirim ReplyKeyboard berisi daftar nama produk.
func (s *botService) HandleStart(c telebot.Context) error {
	ctx := context.Background() // Gunakan context.Background() untuk service layer
	products, err := s.repo.GetAllProducts(ctx)
	if err != nil {
		return fmt.Errorf("service: gagal mengambil semua produk untuk perintah /start: %w", err)
	}

	// Buat ReplyKeyboard
	var keyboardButtons [][]telebot.ReplyButton
	for i := 0; i < len(products); i += 2 { // Contoh: 2 produk per baris
		var row []telebot.ReplyButton
		row = append(row, telebot.ReplyButton{Text: products[i].Name})
		if i+1 < len(products) {
			row = append(row, telebot.ReplyButton{Text: products[i+1].Name})
		}
		keyboardButtons = append(keyboardButtons, row)
	}

	keyboard := &telebot.ReplyMarkup{
		ReplyKeyboard:       keyboardButtons,
		ResizeKeyboard:      true,
		OneTimeKeyboard:     false, // Keyboard akan tetap ada
		RemoveKeyboard:      false,
		Selective:           false,
	}

	guide := `Halo! Selamat datang di Warung System Bot 🚬
Saya menyediakan informasi harga rokok terupdate.

**Cara Penggunaan:**
1.  **Daftar Harga:** Ketik /daftar rokok untuk melihat katalog lengkap.
2.  **Cek Harga:** Langsung ketik nama rokok (contoh: *Surya 12*) atau pilih tombol di bawah.
3.  **Lihat Gambar:** Gunakan perintah */img <nama_rokok>* (contoh: */img Ale Bold*).

Silakan pilih produk atau gunakan menu di bawah:`
	return c.Send(guide, keyboard, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
}

// HandleProductMessage menangani pesan teks dari user yang berisi nama produk.
// Ini akan membalas dengan info produk (teks saja).
func (s *botService) HandleProductMessage(c telebot.Context) error {
	productName := c.Text()
	
	// Memberi tahu user bahwa permintaan sedang diproses
	processingMsg, err := s.bot.Send(c.Chat(), "Memproses permintaan Anda, mohon tunggu sebentar...")
	if err != nil {
		return fmt.Errorf("service: gagal mengirim pesan 'mohon tunggu': %w", err)
	}
	// Pastikan pesan "memproses" dihapus setelah bot merespon
	defer func() {
		_ = s.bot.Delete(processingMsg)
	}()

	// Gunakan context dengan timeout untuk operasi pengambilan data
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second) // Timeout 25 detik
	defer cancel() // Pastikan context dibatalkan

	product, err := s.repo.GetProductByName(ctx, productName)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			errMsg := "Maaf, waktu pemrosesan habis karena masalah jaringan. Silakan coba lagi nanti."
			_, _ = s.bot.Send(c.Chat(), errMsg) // Fix: use s.bot.Send and ignore message
			return fmt.Errorf("service: timeout saat mengambil produk %s: %w", productName, err)
		}
		return fmt.Errorf("service: gagal mengambil produk dengan nama %s: %w", productName, err)
	}
	if product == nil {
		_, _ = s.bot.Send(c.Chat(), fmt.Sprintf("Maaf, produk '%s' tidak ditemukan.", productName)) // Fix: use s.bot.Send and ignore message
		return nil
	}

	// Hitung harga satu slop
	priceSlop := product.PriceBungkus*10 - 2000
	
	// Format respons teks dengan emoji dan harga slop
	formattedPriceBungkus := formatRupiah(product.PriceBungkus)
	formattedPriceSlop := formatRupiah(priceSlop)
	
	response := fmt.Sprintf("🚬 *%s*\nHarga Eceran: %s\nHarga Slop: %s",
		product.Name, formattedPriceBungkus, formattedPriceSlop)
	
	// Mengirim respons teks
	_, err = s.bot.Send(c.Chat(), response, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "Client.Timeout exceeded") {
			errMsg := "Maaf, pengiriman pesan gagal karena waktu habis atau masalah jaringan. Silakan coba lagi."
			_, _ = s.bot.Send(c.Chat(), errMsg) // Fix: use s.bot.Send and ignore message
			return fmt.Errorf("service: timeout saat mengirim pesan teks produk %s: %w", productName, err)
		}
		return fmt.Errorf("service: gagal mengirim pesan teks produk %s: %w", productName, err)
	}

	return nil
}

// HandleImageCommand menangani perintah /img dari user.
// Ini akan membalas dengan foto produk dan harga.
func (s *botService) HandleImageCommand(c telebot.Context) error {
	// Parse product name dari argumen command
	productName := c.Message().Payload // Mengambil payload dari command, misal /img Surya 12 -> "Surya 12"

	// Memberi tahu user bahwa permintaan sedang diproses
	processingMsg, err := s.bot.Send(c.Chat(), "Memproses permintaan gambar Anda, mohon tunggu sebentar...")
	if err != nil {
		return fmt.Errorf("service: gagal mengirim pesan 'mohon tunggu' untuk gambar: %w", err)
	}
	defer func() {
		_ = s.bot.Delete(processingMsg)
	}()

	// Gunakan context dengan timeout untuk operasi pengambilan data
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second) // Timeout 25 detik
	defer cancel() // Pastikan context dibatalkan

	product, err := s.repo.GetProductByName(ctx, productName)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			errMsg := "Maaf, waktu pemrosesan habis saat mengambil data gambar. Silakan coba lagi nanti."
			_, _ = s.bot.Send(c.Chat(), errMsg) // Fix: use s.bot.Send and ignore message
			return fmt.Errorf("service: timeout saat mengambil produk untuk gambar %s: %w", productName, err)
		}
		return fmt.Errorf("service: gagal mengambil produk untuk gambar dengan nama %s: %w", productName, err)
	}
	if product == nil {
		_, _ = s.bot.Send(c.Chat(), fmt.Sprintf("Maaf, produk '%s' tidak ditemukan untuk gambar.", productName)) // Fix: use s.bot.Send and ignore message
		return nil
	}

	// Hitung harga satu slop
	priceSlop := product.PriceBungkus*10 - 2000
	
	// Format caption dengan emoji dan harga slop
	formattedPriceBungkus := formatRupiah(product.PriceBungkus)
	formattedPriceSlop := formatRupiah(priceSlop)
	
	caption := fmt.Sprintf("🚬 *%s*\nHarga Eceran: %s\nHarga Slop: %s",
		product.Name, formattedPriceBungkus, formattedPriceSlop)

	var sentMsg *telebot.Message
	if product.TelegramFileID.Valid {
		// Jika TelegramFileID sudah ada, kirim foto menggunakan FileID
		photo := &telebot.Photo{File: telebot.File{FileID: product.TelegramFileID.String}}
		photo.Caption = caption
		sentMsg, err = s.bot.Send(c.Chat(), photo, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "Client.Timeout exceeded") {
				errMsg := "Maaf, pengiriman foto (via FileID) gagal karena waktu habis atau masalah jaringan. Silakan coba lagi."
				_, _ = s.bot.Send(c.Chat(), errMsg) // Fix: use s.bot.Send and ignore message
				return fmt.Errorf("service: timeout saat mengirim foto (via FileID) produk %s: %w", product.Name, err)
			}
			return fmt.Errorf("service: gagal mengirim foto (via FileID) atau caption produk %s: %w", product.Name, err)
		}
	} else {
		// Jika TelegramFileID kosong, upload foto dari disk
		photo := &telebot.Photo{File: telebot.FromDisk(filepath.Join(s.cfg.ImageBaseDir, product.ImagePath))}
		photo.Caption = caption
		sentMsg, err = s.bot.Send(c.Chat(), photo, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "Client.Timeout exceeded") {
				errMsg := "Maaf, pengiriman foto (upload) gagal karena waktu habis atau masalah jaringan. Silakan coba lagi."
				_, _ = s.bot.Send(c.Chat(), errMsg) // Fix: use s.bot.Send and ignore message
				return fmt.Errorf("service: timeout saat mengirim foto (upload) produk %s: %w", product.Name, err)
			}
			return fmt.Errorf("service: gagal mengirim foto (upload) atau caption produk %s: %w", product.Name, err)
		}

		// Tangkap file_id dari response dan simpan ke DB
		if sentMsg != nil && sentMsg.Photo != nil && sentMsg.Photo.FileID != "" {
			telegramFileID := sql.NullString{String: sentMsg.Photo.FileID, Valid: true}
			if err = s.repo.UpdateFileID(ctx, product.ID, telegramFileID); err != nil {
				// Log error, tapi jangan sampai memblokir respons user
				// Ini adalah operasi background untuk optimisasi
				log.Printf("ERROR: Gagal menyimpan TelegramFileID untuk produk %s: %v", product.Name, err) // Fix: Use log.Printf
			}
		}
	}

	return nil
}

// HandleListProducts menampilkan daftar harga rokok yang dikelompokkan berdasarkan harga.
func (s *botService) HandleListProducts(c telebot.Context) error {
	category := strings.ToLower(strings.TrimSpace(c.Message().Payload))

	if category == "" {
		guide := "📋 *Menu Daftar Harga*\n\nSilakan pilih kategori yang tersedia:\n"
		guide += "👉 /daftar rokok\n\n"
		guide += "_Ketik command di atas untuk melihat list harga._"
		return c.Send(guide, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
	}

	if category != "rokok" {
		return c.Send("❌ Kategori '"+category+"' belum tersedia.\nSaat ini hanya tersedia: /daftar rokok", &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
	}

	ctx := context.Background()
	products, err := s.repo.GetAllProducts(ctx)
	if err != nil {
		return fmt.Errorf("service: gagal mengambil produk untuk list: %w", err)
	}

	var ekonomis, menengah, premium []string

	for _, p := range products {
		priceSlop := p.PriceBungkus*10 - 2000
		// Menggunakan monospaced font untuk angka agar lebih rapi (align)
		entry := fmt.Sprintf("▪️ *%s*\n   `Ecer: %s`\n   `Slop: %s`\n   🖼️ /img %s",
			p.Name, formatRupiah(p.PriceBungkus), formatRupiah(priceSlop), p.Name)

		if p.PriceBungkus < 20000 {
			ekonomis = append(ekonomis, entry)
		} else if p.PriceBungkus <= 30000 {
			menengah = append(menengah, entry)
		} else {
			premium = append(premium, entry)
		}
	}

	var msg strings.Builder
	msg.WriteString("📋 *DAFTAR HARGA ROKOK*\n\n")

	if len(ekonomis) > 0 {
		msg.WriteString("🟢 *EKONOMIS (< 20rb)*\n")
		msg.WriteString(strings.Join(ekonomis, "\n\n"))
		msg.WriteString("\n\n")
	}

	if len(menengah) > 0 {
		msg.WriteString("🟡 *MENENGAH (20rb - 30rb)*\n")
		msg.WriteString(strings.Join(menengah, "\n\n"))
		msg.WriteString("\n\n")
	}

	if len(premium) > 0 {
		msg.WriteString("🔴 *PREMIUM (> 30rb)*\n")
		msg.WriteString(strings.Join(premium, "\n\n"))
	}

	msg.WriteString("\n💡 _Klik command /img di atas untuk melihat foto rokok._")

	return c.Send(msg.String(), &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
}

// formatRupiah adalah helper untuk memformat angka menjadi string Rupiah.
func formatRupiah(amount int64) string {
	amountStr := fmt.Sprintf("%d", amount)
	
	length := len(amountStr)
	if length <= 3 {
		return "Rp " + amountStr
	}

	numDots := (length - 1) / 3
	resultLength := length + numDots
	result := make([]byte, resultLength)

	resultIdx := resultLength - 1
	amountIdx := length - 1
	dotCounter := 0

	for amountIdx >= 0 {
		result[resultIdx] = amountStr[amountIdx]
		amountIdx--
		resultIdx--
		dotCounter++

		if dotCounter == 3 && amountIdx >= 0 {
			result[resultIdx] = '.'
			resultIdx--
			dotCounter = 0
		}
	}

	return "Rp " + string(result)
}
