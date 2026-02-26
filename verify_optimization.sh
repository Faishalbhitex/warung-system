#!/bin/bash
# Script untuk memverifikasi apakah telegram_file_id sudah terisi di database
echo "Memeriksa status telegram_file_id di database..."
psql -U shal -d warung_db -c "SELECT code, name, CASE WHEN telegram_file_id IS NOT NULL AND telegram_file_id != '' THEN '✅ TERISI' ELSE '❌ KOSONG' END AS status_gambar FROM products ORDER BY name ASC;"
