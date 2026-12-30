# API

Alamat dasar: `http://localhost:8888`. Semua isi permintaan dan respons berbentuk JSON.

Selain `/api/auth/*` (kecuali `register`), setiap permintaan butuh header:

```
Authorization: Bearer <access_token>
```

## Bentuk respons

```json
{ "status": true, "message": "success get weights", "data": {} }
```

Kalau gagal, `status` bernilai `false` dan `error` berisi penyebabnya.

| Status | Arti |
|---|---|
| 400 | Isi permintaan tidak valid |
| 401 | Token tidak ada, salah, atau kedaluwarsa. Juga untuk login yang salah |
| 403 | Khusus admin |
| 404 | Data tidak ditemukan |
| 409 | Email sudah dipakai akun lain |
| 500 | Kesalahan server |
| 503 | Data perencanaan belum diisi |

## Autentikasi

| Method | Path | Isi | Hasil |
|---|---|---|---|
| POST | `/api/auth/login` | `identifier` (email atau NIP), `password` | `access_token`, `refresh_token`, `role` |
| POST | `/api/auth/refresh` | `refresh_token` | Access token baru. Refresh token tetap sama |
| POST | `/api/auth/logout` | `refresh_token` | Refresh token dihapus |
| POST | `/api/auth/register` | `name`, `email`, `password` (min. 8), `nip?`, `telp_number?` | Akun baru. Khusus admin |
| POST | `/api/auth/send-verification-email` | `email` | Butuh SMTP |
| POST | `/api/auth/verify-email` | `token` | |
| POST | `/api/auth/send-password-reset` | `email` | Butuh SMTP |
| POST | `/api/auth/reset-password` | `token`, `new_password` (min. 8) | |

Frontend belum punya halaman untuk empat endpoint email. Layar masuk mengarahkan pengguna ke admin UP3.

## Pengguna

| Method | Path | Isi |
|---|---|---|
| GET | `/api/user/me` | Profil sendiri |
| PUT | `/api/user/me` | `name?` (2–100), `email?`, `telp_number?` (8–20) |
| DELETE | `/api/user/me` | Hapus akun sendiri |
| GET | `/api/user` | Daftar pengguna, khusus admin |

## Perencanaan SPKLU

### `GET /api/spklu/dataset`

Semua data yang dipakai layar SPARK dalam satu respons: `snapshot`, `monthly_metrics`, `provinces`, `priority_areas`, `regions`, `pois`, `roads`, `substations`, `feeders`, `candidates`, `stations`. Arti tiap tabel ada di [data.md](./data.md).

Kalau database belum diisi, respons berstatus 503 dengan pesan `planning data has not been seeded`.

### Bobot penilaian

Satu set bobot per pengguna.

| Method | Path | Keterangan |
|---|---|---|
| GET | `/api/spklu/weights` | `data` kosong berarti memakai bobot standar |
| PUT | `/api/spklu/weights` | Simpan bobot |
| DELETE | `/api/spklu/weights` | Kembali ke bobot standar |

```json
{
  "market": { "demand": 40, "gap": 30, "access": 20, "queue": 10 },
  "invest": { "economics": 40, "grid": 30, "land": 20, "partner": 10 }
}
```

### Skenario simulasi

| Method | Path | Keterangan |
|---|---|---|
| GET | `/api/spklu/scenarios` | Skenario milik pengguna |
| POST | `/api/spklu/scenarios` | Simpan skenario |
| DELETE | `/api/spklu/scenarios/:id` | Hapus milik sendiri. Milik orang lain dijawab 404 |

| Field | Batas |
|---|---|
| `region_id` | ID UP3 yang ada di `regions` |
| `name` | wajib, maks. 100 huruf |
| `station_type` | `center`, `standar`, atau `ac` |
| `lat`, `lng` | koordinat |
| `dc`, `ac` | jumlah mesin, 0–8 dan 0–6 |
| `margin_rp` | 500–2000 per kWh |
| `invest_billion` | 0,5–6. Kosong berarti dihitung otomatis |
| `score` | 0–100 |
| `payback_years` | kosong berarti tidak pernah balik modal |
| `place` | wajib, maks. 200 huruf |
