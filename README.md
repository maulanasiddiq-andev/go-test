# Sistem Authentication (Go, PostgreSQL, Angular)

Aplikasi authentication internal dengan peran user dan admin.

## Fitur
- Registrasi, login (email atau username), logout, dan profil
- Maksimal 2 sesi aktif per akun
- Admin: daftar pengguna, daftar peran, force logout semua sesi pengguna
- Tambahan: akhiri satu sesi tertentu, ubah profil, token disimpan sebagai hash

## Menjalankan
```
cp .env.example .env
docker compose up -d --build
```
Frontend: http://localhost:3000, backend: http://localhost:8080

Admin pertama (dibuat oleh migrasi): `alice@example.com` atau `alice`, kata sandi `Admin12345`.

## Endpoint
| Method | Path | Akses |
|---|---|---|
| POST | /auth/register | Publik |
| POST | /auth/login | Publik |
| POST | /auth/logout | Token |
| GET | /me | Login |
| GET, PUT | /profile | Login |
| GET | /users | Admin |
| GET | /users/:id/profile | Admin |
| DELETE | /users/:id/sessions | Admin |
| GET | /roles | Admin |
| GET | /sessions | Admin |
| DELETE | /sessions/:id | Admin |

## Keputusan Teknis
- Sesi disimpan di database (bukan JWT) agar bisa dicabut seketika.
- Baris pengguna dikunci saat login agar batas sesi aman dari login bersamaan.
- Nginx meneruskan `/api/` ke backend, sehingga tidak perlu CORS.

## Penggunaan AI
- **Gemini:** memulai project Angular dan Gin, serta membuat operasi CRUD dasar.
- **Claude:** saya tidak menyerahkan pembangunan project kepada Claude. Saya memberikan project saya dan menjelaskan rencana saya, lalu Claude membuat kode dan menunjukkan di mana kode tersebut ditempatkan. Saya memasangnya sendiri agar memahami setiap perubahan dan cara kerja kodenya. Bantuan Claude mencakup peninjauan terhadap asesmen, kode backend dan frontend, konfigurasi Docker, serta README.

## Catatan Implementasi
1. **Kata sandi** di-hash dengan bcrypt (`register` di `backend/routes/auth.go`; admin memakai `crypt` dari pgcrypto di migrasi 000005). Bcrypt memakai salt per pengguna dan sengaja lambat, sehingga brute force lebih mahal.
2. **Sesi** adalah satu baris di tabel `sessions`: token acak 32 byte (disimpan sebagai SHA-256), pemilik, perangkat, dan masa berlaku 24 jam. Batas 2 sesi ditegakkan di fungsi `login` pada `backend/routes/auth.go`, dalam satu transaksi yang menghapus sesi terlama.
3. **Jika token dicuri**, pencuri dapat bertindak sebagai pengguna sampai token kedaluwarsa, logout, atau tergeser oleh dua login baru. Admin dapat melakukan force logout (`forceLogout` di `backend/routes/users.go`) atau mengakhiri satu sesi di halaman Sessions. Jika kata sandi juga bocor, pencuri bisa login lagi.
4. **Kekurangan:** token disimpan di `localStorage` sehingga rentan bila ada XSS, dan belum ada rate limiting pada login sehingga brute force tidak dibatasi.
5. **Logout semua perangkat:** tambahkan route `DELETE /auth/sessions` dengan `AuthMiddleware` di `backend/routes/auth.go` yang menghapus sesi berdasarkan `user_id`, lalu tambahkan method di `auth-service.ts` dan tombol di halaman profil.