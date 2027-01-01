# Mindora — Smart Academic Productivity Management

![Go](https://img.shields.io/badge/Go-1.26.1-00ADD8?logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-v2.52.16-00ACD7)
![React](https://img.shields.io/badge/React-19.3.1-61DAFB?logo=react&logoColor=black)
![TypeScript](https://img.shields.io/badge/TypeScript-7.0.2-3178C6?logo=typescript&logoColor=white)
![Vite](https://img.shields.io/badge/Vite-8.3.5-646CFF?logo=vite&logoColor=white)
![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-3.4.17-06B6D4?logo=tailwindcss&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-18-4169E1?logo=postgresql&logoColor=white)
![Audit Baseline](https://img.shields.io/badge/Audit_Baseline-v1.0--audit-2EA44F)

**Mindora** adalah platform manajemen produktivitas akademik berbasis web yang dirancang untuk membantu mahasiswa merencanakan, mencatat, dan mengevaluasi aktivitas belajar secara terstruktur. Aplikasi ini mengintegrasikan pengelolaan tugas, pelacakan sesi belajar dan fokus Pomodoro, pencatatan gaya hidup harian, analitik produktivitas, sistem rekomendasi berbasis aturan, kalender akademik, serta estimasi skor produktivitas berbasis *machine learning* (Ridge Regression) yang dievaluasi secara *native* di backend Go.

---

## Daftar Isi

- [Anggota Kelompok](#anggota-kelompok)
- [Fitur Utama](#fitur-utama)
- [Technology Stack](#technology-stack)
- [Arsitektur Sistem](#arsitektur-sistem)
- [Struktur Direktori](#struktur-direktori)
- [Persyaratan Instalasi](#persyaratan-instalasi)
- [Instalasi dan Konfigurasi](#instalasi-dan-konfigurasi)
- [Database](#database)
- [Environment Variables](#environment-variables)
- [Akun Dummy Pengujian](#akun-dummy-pengujian)
- [Implementasi Keamanan](#implementasi-keamanan)
- [Role dan Hak Akses](#role-dan-hak-akses)
- [Machine Learning](#machine-learning)
- [Versi Audit Keamanan](#versi-audit-keamanan)

---

## Anggota Kelompok

- **Mata Kuliah**: Keamanan Sistem Informasi
- **Kelas**: 3C
- **Institusi**: Universitas Logistik dan Bisnis Internasional

| No | Nama | NPM | GitHub | Tanggung Jawab |
|---|---|---|---|---|
| 1 | Zidan Ardiansyah | 714240036 | [ZidanArdi](https://github.com/ZidanArdi) | Pengujian aplikasi, API, audit keamanan, dan Burp Suite |
| 2 | M. Baihaqi Siregar | 714240024 | [MuhammadBaihaqi0](https://github.com/MuhammadBaihaqi0) | Frontend dan antarmuka aplikasi |

---

## Fitur Utama

Seluruh fitur berikut sesuai dengan implementasi pada baseline `v1.0-audit`:

- **Authentication**: Registrasi dan login email/password, opsi Google OAuth 2.0 (PKCE), dan proteksi bot Cloudflare Turnstile.
- **Role-Based Access Control (RBAC)**: Pemisahan peran `user` dan `admin` berbasis tabel `roles`, `permissions`, dan `role_permissions`.
- **Dashboard**: Ringkasan produktivitas harian pribadi bagi pengguna dan ringkasan monitoring sistem bagi administrator.
- **Task Management**: Pembuatan, pembaruan, perubahan status, penyaringan, dan penghapusan tugas akademik.
- **Study Session**: Pencatatan sesi belajar dengan aksi mulai, jeda, lanjut, selesai, batal, serta statistik harian.
- **Pomodoro Timer (Focus Tracking)**: Pelacakan sesi fokus dengan pencatatan interupsi, penyelesaian, dan riwayat sesi.
- **Lifestyle Tracking**: Pencatatan dan riwayat indikator gaya hidup harian yang berkaitan dengan produktivitas.
- **Productivity Analytics**: Ringkasan analitik harian, mingguan, bulanan, dan rentang tanggal tertentu.
- **Productivity Prediction**: Estimasi skor produktivitas berbasis model *Ridge Regression* yang dievaluasi secara *native* di backend Go.
- **Recommendations**: Sistem rekomendasi produktivitas berbasis aturan dengan batas rekomendasi aktif dan penjadwalan ke kalender.
- **Calendar**: Pengelolaan agenda dan penjadwalan aktivitas akademik pribadi.
- **Admin Monitoring**: Endpoint dan tampilan pemantauan sistem serta daftar pengguna sesuai *permission* administrator.

---

## Technology Stack

| Lapisan | Teknologi & Versi Terverifikasi |
|---|---|
| **Frontend** | React `^19.3.1`, React DOM `^19.3.1`, TypeScript `~7.0.2`, Vite `^8.3.5`, Tailwind CSS `^3.4.17`, React Router DOM `^7.18.5`, `@radix-ui/react-alert-dialog ^1.2.1`, `react-markdown ^10.1.0`, `sonner ^2.0.8`, `clsx ^2.1.1`, `tailwind-merge ^3.7.1`, native `fetch` API client |
| **Backend** | Go `1.26.1`, Fiber `v2.52.16`, GORM `v1.31.2`, `gorm.io/driver/postgres v1.6.3`, `github.com/go-playground/validator/v10 v10.30.6`, `github.com/joho/godotenv v1.5.1`, `github.com/google/uuid v1.6.0` |
| **Database** | PostgreSQL (driver `pgx/v5 v5.10.0`) |
| **Authentication & Security** | `github.com/golang-jwt/jwt/v5 v5.3.1`, `golang.org/x/crypto v0.59.0` (bcrypt), `golang.org/x/oauth2 v0.38.0` (Google OAuth PKCE), Cloudflare Turnstile verifier |
| **Machine Learning** | Ridge Regression (L2-Regularized OLS) — pelatihan dengan Python, inferensi produksi dievaluasi secara *native* di Go |
| **Layanan Opsional** | Google OAuth 2.0, Cloudflare Turnstile, Groq Cloud LLM (dapat dinonaktifkan pada pengembangan lokal) |

---

## Arsitektur Sistem

```mermaid
flowchart LR
    User["Pengguna / Admin (Browser)"] --> FE["Frontend (React + Vite + TypeScript)"]
    FE -->|"REST API + Bearer JWT + HttpOnly Cookie"| BE["Backend API (Go + Fiber v2)"]
    BE -->|"GORM / Parameterized SQL"| DB[("PostgreSQL")]
    BE -->|"Native Go Inference"| ML["Ridge Regression Scorer"]
    BE -.->|"Opsional"| CF["Cloudflare Turnstile"]
    BE -.->|"Opsional"| GO["Google OAuth 2.0"]
    BE -.->|"Opsional"| GQ["Groq Cloud LLM"]
    Py["Python Training Pipeline (ML/)"] -.->|"Artefak & Bobot Model"| ML
```

---

## Struktur Direktori

Struktur utama pada baseline `v1.0-audit`:

```text
Mindora App/
├── Backend/
│   ├── cmd/
│   │   ├── admin/           # CLI provisioning akun admin resmi
│   │   ├── cleanup/         # Utilitas pembersihan akun uji terkonfirmasi
│   │   └── migrate/         # CLI migration (up, down, status, seed)
│   ├── internal/
│   │   ├── config/          # Pemuatan & validasi konfigurasi environment
│   │   ├── database/        # Koneksi PostgreSQL, migrator, seeder RBAC, bootstrap admin
│   │   ├── handlers/        # HTTP handlers (auth, user, admin, tasks, study, focus, dll.)
│   │   ├── middleware/      # CORS, JWT auth, RBAC, ownership, rate limiter
│   │   ├── models/          # Model GORM
│   │   ├── repositories/    # Akses data PostgreSQL
│   │   ├── routes/          # Definisi rute API /api dan /api/v1
│   │   └── services/        # Logika bisnis & scoring ML native
│   ├── migrations/          # 17 pasang migrasi SQL (000001 s.d. 000017)
│   ├── ml/                  # Referensi skrip/artefak model backend
│   ├── pkg/                 # crypto (AES-GCM), groq, hash (bcrypt), jwt, oauth, response, turnstile, validator
│   ├── .env.example         # Template environment backend
│   ├── go.mod
│   ├── go.sum
│   └── main.go              # Entrypoint server API
├── Frontend/
│   ├── public/              # Aset statis
│   ├── src/
│   │   ├── app/             # Konfigurasi routing & aplikasi
│   │   ├── components/      # Komponen UI reusable
│   │   ├── config/          # Konfigurasi frontend
│   │   ├── context/         # State autentikasi & konteks global
│   │   ├── features/        # Modul fitur (auth, dashboard, tasks, study, focus, analytics, recommendations, dll.)
│   │   ├── hooks/           # Custom React hooks
│   │   ├── layouts/         # Layout halaman
│   │   ├── services/        # Klien API fetch & refresh coordination
│   │   ├── types/           # Definisi tipe TypeScript
│   │   └── utils/           # Fungsi bantu
│   ├── .env.example         # Template environment frontend
│   ├── package.json
│   └── vite.config.ts
├── ML/
│   ├── datasets/            # Dataset pelatihan
│   ├── models/              # Artefak model (model.joblib, model_metadata.json)
│   ├── notebooks/           # Eksperimen notebook
│   ├── outputs/             # Hasil evaluasi
│   ├── scripts/             # Skrip pelatihan & inferensi CLI
│   ├── requirements.txt
│   └── README.md
├── .gitignore
└── README.md
```

---

## Persyaratan Instalasi

- **Git**
- **Go** `1.26.1` atau kompatibel
- **Node.js** `20+` dan **npm** (pada Windows PowerShell dengan *ExecutionPolicy* ketat, gunakan `npm.cmd`)
- **PostgreSQL** `15+` (default proyek menggunakan port `5433`)
- **Python** `3.10+` (opsional, hanya diperlukan untuk pelatihan ulang atau inferensi CLI pada folder `ML/`)

---

## Instalasi dan Konfigurasi

### 1. Clone Repository

```bash
git clone https://github.com/ZidanArdi/Mindora.git
cd Mindora
```

### 2. Instalasi Dependensi Backend

```bash
cd Backend
go mod download
```

### 3. Instalasi Dependensi Frontend

```bash
cd ../Frontend
npm ci
```

### 4. Konfigurasi Environment

Salin template `.env.example` pada masing-masing direktori dan isi nilainya secara lokal (jangan pernah melakukan commit file `.env`):

```bash
# Backend
cp Backend/.env.example Backend/.env

# Frontend
cp Frontend/.env.example Frontend/.env
```

### 5. Pembuatan Database PostgreSQL Lokal

Buat database PostgreSQL dan akun non-superuser khusus aplikasi (contoh nama database: `mindora`). Sesuaikan kredensial pada `Backend/.env`.

```sql
CREATE ROLE mindora_user LOGIN PASSWORD '<PASSWORD_KUAT_LOKAL>';
CREATE DATABASE mindora OWNER mindora_user;
```

### 6. Migration Database

Jalankan dari direktori `Backend/`:

```bash
go run ./cmd/migrate -action up
go run ./cmd/migrate -action status
```

### 7. Seeder RBAC

```bash
go run ./cmd/migrate -action seed
```

### 8. Provisioning Admin

Akun administrator dibuat melalui utilitas resmi (bukan registrasi publik):

```bash
go run ./cmd/admin -email "<EMAIL_ADMIN>" -name "<NAMA_ADMIN>" -password "<PASSWORD_KUAT_ADMIN>"
```

### 9. Menjalankan Backend

```bash
go run ./main.go
```

Backend berjalan pada `http://localhost:8080` (sesuai `APP_PORT`).

### 10. Menjalankan Frontend

```bash
cd ../Frontend
npm run dev
```

Frontend berjalan pada `http://localhost:5173`.

### 11. Memeriksa Health Endpoint

```bash
curl http://localhost:8080/api/v1/health
```

Respons normal:

```json
{"success":true,"message":"Mindora API is running"}
```

---

## Database

- **DBMS**: PostgreSQL dengan ORM **GORM** (`PrepareStmt: true`, pool koneksi terkonfigurasi melalui environment variable).
- **Migrasi Baseline (`v1.0-audit`)**: Terdapat **17 versi migration** (`000001` sampai `000017`):
  - `000001`–`000009`: `roles`, `permissions`, `role_permissions`, `users`, `auth_sessions`, `auth_identities`, serta kolom idempotency refresh token.
  - `000010`–`000017`: `tasks`, `study_sessions`, `focus_sessions`, `lifestyle_records`, `productivity_predictions`, `recommendations`, `calendar_events`, dan relasi prediksi–rekomendasi.
- **Relasi Inti**:
  - `roles` 1—N `users`; `roles` N—M `permissions` melalui `role_permissions`.
  - `users` 1—N `auth_sessions`, `auth_identities`, `tasks`, `study_sessions`, `focus_sessions`, `lifestyle_records`, `productivity_predictions`, `recommendations`, dan `calendar_events`.
- **Seeder RBAC**: Menyiapkan 2 peran (`user`, `admin`), 13 *permissions*, dan 15 pemetaan `role_permissions` secara idempoten.

---

## Environment Variables

Nilai sensitif di bawah ini berupa placeholder. **Jangan** menyimpan kredensial nyata di repository.

| Variable | Lokasi | Fungsi | Contoh Nilai Aman |
|---|---|---|---|
| `APP_PORT` | Backend | Port server HTTP API | `8080` |
| `APP_ENV` | Backend | Mode aplikasi (`development` / `production`) | `development` |
| `FRONTEND_URL` | Backend | Origin frontend yang diizinkan oleh CORS | `http://localhost:5173` |
| `BCRYPT_COST` | Backend | Cost factor hashing bcrypt | `12` |
| `DB_HOST` | Backend | Host PostgreSQL | `localhost` |
| `DB_PORT` | Backend | Port PostgreSQL | `5433` |
| `DB_USER` | Backend | Username database aplikasi | `mindora_user` |
| `DB_PASSWORD` | Backend | Password database aplikasi | `<PASSWORD_DB_LOKAL>` |
| `DB_NAME` | Backend | Nama database | `mindora` |
| `DB_SSLMODE` | Backend | Mode TLS koneksi PostgreSQL | `disable` |
| `DATABASE_URL` | Backend | DSN lengkap (memiliki prioritas lebih tinggi daripada `DB_NAME`) | *(kosongkan jika memakai `DB_*`)* |
| `JWT_SECRET` | Backend | Kunci penandatanganan HS256 JWT (min. 32 karakter) | `<JWT_SECRET_ACAK_MIN_32_CHAR>` |
| `JWT_ACCESS_EXPIRY` | Backend | Masa berlaku access token | `15m` |
| `JWT_REFRESH_EXPIRY` | Backend | Masa berlaku refresh token | `168h` |
| `COOKIE_SECURE` | Backend | Atribut `Secure` pada cookie refresh | `false` (dev) / `true` (prod) |
| `COOKIE_SAMESITE` | Backend | Atribut `SameSite` pada cookie refresh | `Lax` |
| `GOOGLE_OAUTH_ENABLED` | Backend | Mengaktifkan login Google OAuth 2.0 | `false` |
| `GOOGLE_CLIENT_ID` | Backend | Client ID Google OAuth | `<GOOGLE_CLIENT_ID>` |
| `GOOGLE_CLIENT_SECRET` | Backend | Client Secret Google OAuth | `<GOOGLE_CLIENT_SECRET>` |
| `GOOGLE_REDIRECT_URL` | Backend | Callback URL OAuth | `http://localhost:8080/api/v1/auth/google/callback` |
| `TURNSTILE_ENABLED` | Backend | Mengaktifkan verifikasi Cloudflare Turnstile | `false` (dev) / `true` (prod) |
| `TURNSTILE_SECRET_KEY` | Backend | Secret key Turnstile | `<TURNSTILE_SECRET_KEY>` |
| `TURNSTILE_ALLOW_TEST_TOKENS` | Backend | Mengizinkan token uji (dilarang pada `production`) | `false` |
| `GROQ_API_KEY` | Backend | API key Groq Cloud LLM | `<GROQ_API_KEY>` |
| `GROQ_MODEL` | Backend | Nama model LLM | `openai/gpt-oss-20b` |
| `VITE_API_URL` | Frontend | Base URL REST API backend | `http://localhost:8080/api/v1` |
| `VITE_TURNSTILE_SITE_KEY` | Frontend | Site key widget Turnstile | `<TURNSTILE_SITE_KEY>` |
| `VITE_ENABLE_GOOGLE_OAUTH` | Frontend | Menampilkan tombol login Google OAuth | `false` |

---

## Akun Dummy Pengujian

Daftar akun dummy yang digunakan pada **lingkungan audit lokal** (tidak otomatis tersedia setelah melakukan `clone`):

| Role | Email | Keterangan |
|---|---|---|
| User A | `audit.user.a@example.test` | Akun pengujian pengguna pertama |
| User B | `audit.user.b@example.test` | Akun pengujian pengguna kedua |
| Admin | `audit.admin@example.test` | Akun pengujian administrator |

Cara pembuatan akun pada lingkungan lokal:
- **User A & User B**: Didaftarkan melalui endpoint resmi `POST /api/v1/auth/register` atau halaman `/register`.
- **Admin**: Dibuat melalui CLI resmi `go run ./cmd/admin`.
- Password ditentukan secara lokal oleh penguji dan **tidak** dipublikasikan di repository.

---

## Implementasi Keamanan

Mekanisme keamanan yang tersedia pada kode baseline (tidak diklaim sebagai sistem yang sepenuhnya kebal terhadap seluruh ancaman):

- **Password Hashing**: `bcrypt` satu arah melalui `pkg/hash/hash.go` (default cost `12`), dengan tag `json:"-"` pada field `PasswordHash`.
- **JWT Authentication**: Access token HS256 berumur pendek (`15m`) dengan validasi `iss`, `aud`, `exp`, dan `nbf` melalui `pkg/jwt/jwt.go`. Access token disimpan *in-memory* pada frontend.
- **Refresh Token & HttpOnly Cookie**: Refresh token acak 32 byte disimpan dalam bentuk hash SHA-256 (`auth_sessions.token_hash`), dikirim melalui cookie `HttpOnly` dengan `SameSite=Lax` dan `Path=/api/v1/auth`, disertai koordinasi *single-flight refresh* di frontend.
- **RBAC & Ownership**: Middleware `JWTAuthMiddleware`, `RequireRole`, `RequirePermission` (query ke `role_permissions`), dan `RequireOwnership` (mencegah akses lintas pengguna berdasarkan UUID).
- **Rate Limiting**: `AuthRateLimiter` membatasi `10 req/menit` pada login/registrasi dan `30 req/menit` pada refresh/logout/OAuth.
- **Input Validation**: `go-playground/validator/v10` dengan aturan kustom kekuatan kata sandi (`password_strength`: min. 8 karakter, huruf besar, huruf kecil, angka/simbol).
- **ORM Parameterized Query**: Akses database menggunakan GORM.
- **CORS**: Membatasi origin yang diizinkan sesuai `FRONTEND_URL` dengan `AllowCredentials: true` tanpa wildcard.
- **Cloudflare Turnstile**: Verifier sisi server dengan validasi hostname/action opsional.

**Perbedaan `development` vs `production` (`config.go`)**:
- Pada `production`, `Config.Validate()` mewajibkan `TURNSTILE_ENABLED=true` dengan `TURNSTILE_SECRET_KEY`, memaksa `TURNSTILE_ALLOW_TEST_TOKENS=false`, melarang `JWT_SECRET` default, mewajibkan kredensial database, mengaktifkan default `COOKIE_SECURE=true`, serta menurunkan level log GORM menjadi `logger.Warn`.

---

## Role dan Hak Akses

| Area / Fitur | Guest | User | Admin |
|---|---|---|---|
| Halaman publik (Landing, Login, Register) | Ya | Ya | Ya |
| Health check (`/api/v1/health`) | Ya | Ya | Ya |
| Profil pribadi (`/api/v1/user/profile`) | Tidak | Ya | Ya |
| Tugas, Study Session, Focus, Lifestyle | Tidak | Ya (milik sendiri) | Tidak |
| Analitik, Prediksi, Rekomendasi, Kalender, AI pribadi | Tidak | Ya (milik sendiri) | Tidak |
| Monitoring sistem & daftar pengguna (`/api/v1/admin/*`) | Tidak | Tidak (`403`) | Ya (sesuai permission) |

> Sesuai kebijakan privasi internal Mindora, peran `admin` tidak memiliki akses bebas ke data produktivitas pribadi pengguna.

---

## Machine Learning

- **Model**: Ridge Regression (L2-Regularized OLS) yang dilatih menggunakan Python (`ML/scripts/train.py`) dan artefak tersimpan di `ML/models/` (`model.joblib`, `model_metadata.json`).
- **Fitur Utama**: `study_hours`, `sleep_hours`, `phone_hours` / waktu layar, dan `stress_level` (dengan mekanisme imputasi baseline bila data gaya hidup belum lengkap).
- **Inference**: Evaluasi skor dilakukan secara *native* di backend Go (`Backend/internal/services/`) tanpa memerlukan runtime Python pada lingkungan produksi.
- **Inferensi CLI (opsional untuk pengembangan/evaluasi)**:

```bash
cd ML
python scripts/infer.py --study 4.0 --sleep 7.0 --phone 2.5 --stress 4.0
```

Dokumentasi detail bobot matematis tersedia pada [ML/README.md](ML/README.md).

---

## Versi Audit Keamanan

- **Versi / Tag**: `v1.0-audit`
- **Commit Acuan**: `b447545aef9bc0c20175a5fdf6326c59493c9a67`
- **Tanggal Audit**: 1–2 Januari 2027
- **Link Versi Audit**: [https://github.com/ZidanArdi/Mindora/tree/v1.0-audit](https://github.com/ZidanArdi/Mindora/tree/v1.0-audit)

Tag `v1.0-audit` merupakan baseline kode sumber yang digunakan dalam pelaksanaan **Internal Security Audit LKM 06** mata kuliah Keamanan Sistem Informasi. Rincian temuan pengujian, bukti audit, dan *risk register* disimpan secara terpisah di luar repository publik.
