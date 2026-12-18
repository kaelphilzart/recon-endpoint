# recon-endpoint

Native Go CLI tool untuk mengekstrak, membersihkan, dan mengklasifikasikan kandidat route serta endpoint API dari HTML awal dan file JavaScript yang dimuat target web.

## Fitur

- **HTML & JS Endpoint Extraction:** Mengambil link langsung dari HTML serta memindai string literal dan template literal (backtick) pada file JavaScript.
- **Noise Filtering & Normalization:** Deduplikasi dengan `map[string]struct{}`, filter host/subdomain, normalisasi query/slash, serta penyaringan aset statis, path build (`/_next`, `/assets`, `/build/assets/`), dan potongan karakter HTML.
- **Klasifikasi Visual `[API]` & `[PATH]`:** Memisahkan kandidat endpoint yang cocok dengan pola keyword API dari route/path umum.
- **Concurrent Fetching:** Worker pool (`-w`), custom header (`-H`), timeout context, dan mode verbose (`-v`).
- **Export Output:** Mendukung penyimpanan hasil ke format `.txt` dan `.json` lewat flag `-o`.

## Instalasi

### Via `go install` (Disarankan)

```bash
go install [github.com/kaelphilzart/recon-endpoint@latest](https://github.com/kaelphilzart/recon-endpoint@latest)
```

Pastikan `$(go env GOPATH)/bin` sudah masuk ke `PATH`.

### Build dari Source

```bash
git clone [https://github.com/kaelphilzart/recon-endpoint.git](https://github.com/kaelphilzart/recon-endpoint.git)
cd recon-endpoint
go build .
```

## Penggunaan

```bash
./recon-endpoint -u [https://example.com/](https://example.com/) -v
```

### Flags

| Flag | Deskripsi | Default |
| :--- | :--- | :--- |
| `-u` | Target URL (wajib) | - |
| `-w` | Jumlah worker konkurensi | - |
| `-H` | Custom header HTTP (misal `Authorization: Bearer ...`) | - |
| `-o` | Path file output (`.txt` atau `.json`) | - |
| `-v` | Tampilkan log detail proses scraping & cleaning | `false` |

### Contoh

```bash
# Scan dengan verbose output
./recon-endpoint -u [https://hris.arrayaholding.com/](https://hris.arrayaholding.com/) -v

# Simpan hasil ke JSON dengan custom header
./recon-endpoint -u [https://example.com/](https://example.com/) -w 10 -H "User-Agent: custom-audit" -o result.json
```

## Batasan

- Ini adalah **static scraper**, sehingga hanya membaca string literal yang ada di HTML awal dan bundle JS yang ter-fetch saat scan.
- Endpoint yang berada di subdomain backend terpisah, di-inject lewat environment/runtime config, dirakit dinamis, atau berada di chunk *lazy-loaded* tidak selalu muncul.
- Label `[API]` dan `[PATH]` bersifat heuristik berbasis keyword—tetap verifikasi respons aktual sebelum dipakai untuk audit atau pengujian.

## Disclaimer

Gunakan tool ini hanya pada target atau aplikasi yang memiliki izin/otorisasi pengujian.