# Data perencanaan

Data ada di `database/seeders/json/`, satu berkas per tabel. `--seed` menambah baris baru dan memperbarui baris dengan kunci yang sama. Baris yang dihapus dari berkas tidak ikut terhapus dari database.

## Mana yang riil, mana yang perkiraan

| Tabel | Isi | Sifat |
|---|---|---|
| `stations` | Lokasi SPKLU, jumlah mesin, daya | Daftar SPKLU riil. `source`: `pln-jatim` (daftar PLN) atau `osm` (OpenStreetMap). `approx: true` berarti titiknya belum presisi |
| `stations` (`util_pct`, `queue_pct`, `kwh_per_month`, `sessions_per_day`) | Pemakaian per lokasi | **Perkiraan** model, bukan transaksi |
| `monthly_metrics` | Unit, energi, harga, keterpakaian se-Jawa per bulan | **Angka agregat kasar**. Jumlah mobil listrik adalah perkiraan |
| `provinces`, `priority_areas` | Skor dan rekomendasi wilayah | **Penilaian awal** |
| `regions` | UP3, batas area, kelurahan, sebaran permintaan | Batas dan nama tempat riil, sebaran mobil listrik **perkiraan** |
| `roads`, `pois` | Jalan utama dan tempat ramai | OpenStreetMap |
| `substations`, `feeders` | Gardu induk, rute, kapasitas, dan beban penyulang | **Perkiraan**. Belum ada data ukur PLN |
| `candidates` | Kandidat lokasi dan nilai indikator 1–5 | **Penilaian awal**, perlu survei lapangan |
| `data_snapshots` | Tanggal data dan target keterpakaian | Diisi manual |

Jangan memakai beban penyulang untuk keputusan penyambungan sebelum diganti dengan data PLN.

## Memperbarui data bulanan

1. Tambahkan satu baris bulan baru di `monthly_metrics.json`. Untuk tahun sebelumnya, kolom yang tidak diketahui boleh `null`.
2. Perbarui berkas lain yang berubah, misalnya `feeders.json` atau `stations.json`.
3. Ubah `as_of` di `data_snapshots.json`.
4. Jalankan `go run cmd/main.go --seed`.

Pilihan periode, grafik, notifikasi, dan tanggal di aplikasi mengikuti data ini. Kode tidak perlu diubah.

Data transaksi harian tidak boleh dimasukkan ke repo. Yang boleh masuk hanya daftar SPKLU dan angka agregat.

## Menambah UP3

Tambahkan barisnya di `regions.json`, lalu isi `roads`, `pois`, `substations`, `feeders`, dan `candidates` dengan `region_id` yang sama. Setiap UP3 butuh minimal satu gardu induk, satu penyulang, dan satu kandidat.
