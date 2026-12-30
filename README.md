# SPARK Engine Backend

API untuk SPARK Engine, aplikasi perencanaan lokasi SPKLU PLN di Pulau Jawa. Dibangun dengan Go 1.26, Gin, GORM, dan PostgreSQL.

- Daftar endpoint: [docs/api.md](./docs/api.md)
- Tabel, sumber angka, dan cara memperbarui data: [docs/data.md](./docs/data.md)

## Menjalankan di komputer sendiri

Butuh Go 1.26 dan PostgreSQL 16.

1. Buat database kosong, misalnya `spark`.
2. Salin `.env.example` menjadi `.env`, lalu isi `DB_*`, `JWT_SECRET`, `ADMIN_EMAIL`, dan `ADMIN_PASSWORD`.
3. Buat tabel dan isi datanya:

   ```bash
   go run cmd/main.go --migrate:run --seed
   ```

4. Jalankan server:

   ```bash
   go run cmd/main.go
   ```

API siap di `http://localhost:8888`. Masuk memakai `ADMIN_EMAIL` dan `ADMIN_PASSWORD` tadi.

Kalau port 8888 sudah dipakai program lain, ganti `GOLANG_PORT` dan samakan `BACKEND_URL` di frontend.

## Menjalankan dengan Docker

Isi `.env` seperti di atas (`DB_PASS` wajib terisi), lalu:

```bash
docker compose up -d --build
make migrate-seed-docker
```

`docker/Dockerfile` memakai `air` (muat ulang otomatis), jadi untuk pengembangan. Untuk produksi, jalankan hasil `go build -o main cmd/main.go`. Program membaca `database/seeders/json/` saat `--seed`, jadi jalankan seed dari folder repo ini.

## Variabel lingkungan

| Variabel | Wajib | Isi |
|---|---|---|
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASS`, `DB_NAME` | ya | Koneksi PostgreSQL |
| `JWT_SECRET` | ya | Kunci tanda tangan token, minimal 32 karakter |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | saat seed | Akun admin pertama |
| `GOLANG_PORT` | tidak | Port server, bawaan 8888 |
| `IS_LOGGER` | tidak | `true` untuk mencatat query |
| `CORS_ORIGIN` | tidak | Hanya kalau browser memanggil API langsung. Frontend SPARK memanggil dari server |
| `SMTP_*` | tidak | Email verifikasi dan atur ulang kata sandi |

## Struktur

```
cmd/main.go            titik masuk: perintah migrasi/seed atau server
config/                koneksi database, logger, email
database/
  entities/            model GORM, sekaligus bentuk JSON respons
  migrations/          migrasi berurutan
  seeders/json/        data perencanaan
  seeders/seeds/       pengisi tabel
middlewares/           autentikasi, khusus admin, CORS
modules/
  auth/                masuk, token, kata sandi
  user/                profil dan daftar pengguna
  spklu/               data perencanaan, bobot, skenario
providers/             pendaftaran dependensi
```

Setiap modul memakai urutan yang sama: `routes.go` → `controller` → `service` → `repository`. Bentuk permintaan dan pesan ada di `dto`.

## Perintah

| Perintah | Fungsi |
|---|---|
| `make run` | Jalankan server |
| `make test` | Semua tes (tidak butuh database) |
| `make migrate` / `make migrate-rollback` | Terapkan / batalkan migrasi terakhir |
| `make migrate-status` | Lihat status migrasi |
| `make migrate-create name=create_x_table` | Buat berkas migrasi |
| `make seed` | Isi atau perbarui data |
| `make module name=x` | Buat kerangka modul baru |

Tanpa `make` (misalnya di Windows), jalankan perintah `go` yang tertulis di `Makefile`.

## Keamanan

- Pendaftaran umum tidak ada. Akun dibuat oleh admin lewat `POST /api/auth/register`.
- Access token berlaku 15 menit dan refresh token 7 hari. Keluar menghapus refresh token.
- Bobot dan skenario selalu disaring berdasarkan pengguna di token.
- `.env` tidak boleh di-commit.

## Lisensi

Diturunkan dari [go-gin-clean-starter](https://github.com/Caknoooo/go-gin-clean-starter) (MIT). Lihat [LICENSE](./LICENSE).
