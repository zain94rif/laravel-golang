# Panduan Aplikasi Laravel for Go + Inertia + React

Dokumen ini dibuat untuk membantu programmer yang terbiasa dengan **Vue/React + Express** memahami aplikasi ini dari atas ke bawah: struktur folder, bagian backend, bagian frontend, penempatan komponen, dan alur request/bisnis yang berjalan.

> Aplikasi ini adalah **Laravel for Go** (`go.laravel.com`), bukan Laravel PHP. Istilah seperti route, handler, model, migration, middleware, dan service mirip Laravel, tetapi semuanya ditulis dalam Go.

## Daftar Isi

1. [Ringkasan Aplikasi](#1-ringkasan-aplikasi)
2. [Peta Mental untuk Programmer Express + React](#2-peta-mental-untuk-programmer-express--react)
3. [Struktur Folder dan Penempatan Kode](#3-struktur-folder-dan-penempatan-kode)
4. [Bagian Backend (Go)](#4-bagian-backend-go)
5. [Bagian Frontend (React + Inertia)](#5-bagian-frontend-react--inertia)
6. [Alur Proses yang Berjalan Saat Ini](#6-alur-proses-yang-berjalan-saat-ini)
7. [Resep: Menambah Fitur Baru (Contoh Posts)](#7-resep-menambah-fitur-baru-contoh-posts)
8. [Command Penting](#8-command-penting)
9. [Troubleshooting Umum](#9-troubleshooting-umum)
10. [Urutan Belajar yang Disarankan](#10-urutan-belajar-yang-disarankan)
11. [Ringkasan Arsitektur](#11-ringkasan-arsitektur)

---

## 1. Ringkasan Aplikasi

### 1.1 Stack yang digunakan

| Lapisan | Teknologi | Lokasi utama |
|---|---|---|
| Bahasa backend | Go | `*.go` |
| Web framework | Laravel for Go `v0.2.0` | `go.mod` |
| Frontend | React 19 + TypeScript | `resources/js/` |
| Integrasi FE-BE | Inertia.js v3 (React adapter) | `resources/js/app.tsx`, `bootstrap/app.go` |
| Styling | Tailwind CSS v4 | `resources/css/app.css` |
| Build tool | Vite / Vite Plus | `vite.config.ts` |
| Database | SQLite | `DATABASE_URL=sqlite:database/database.sqlite` |
| Session / cache / queue | Database / database / database | `.env` |
| Testing | Go testing + `laraveltest` | `tests/feature/` |

### 1.2 Status aplikasi saat ini

Aplikasi ini masih berupa **starter/scaffold**. Domain bisnis utama belum ada. Yang tersedia:

- Halaman welcome di `/`.
- Endpoint contoh `/api/version`.
- Fallback 404.
- Session authentication middleware (belum ada halaman login/register).
- Contoh private channel.
- Contoh event + listener.
- Contoh command `inspire` dan jadwalnya.
- Tabel `users`, `sessions`, `cache`, dan `jobs` lewat migration.
- Dua feature test sebagai contoh.

Jadi, "alur bisnis" yang bisa dipelajari saat ini adalah **alur request web, alur API, alur session, alur database, dan alur frontend Inertia**. Pola untuk menambah domain bisnis nyata dijelaskan di bagian akhir dokumen.

---

## 2. Peta Mental untuk Programmer Express + React

### 2.1 Padanan konsep

| Di Express + React | Di aplikasi ini |
|---|---|
| `server.js` / `app.js` | `main.go` + `bootstrap/app.go` |
| `express.Router()` | `routes/web.go`, `routes/api.go`, `routes/channels.go` |
| Controller | `handlers/<resource>/<resource>.go` |
| `app.use(middleware)` | `bootstrap/app.go` bagian `Middleware` |
| Prisma / Sequelize / Knex | `models/` + `go.laravel.com/model` |
| Migration | `database/migrations/` |
| Seeder | `database/seeders/` |
| Factory | `database/factories/` |
| React Router | Tidak ada; routing dilakukan server lewat Inertia |
| `fetch('/api/...')` untuk data halaman | Inertia props dari handler |
| Vite | Vite |
| `.env` + `process.env` | `.env` + `config.From(ctx)` |
| Cron job | `commands/schedule.go` |
| Queue worker | `jobs/` + `npm run dev:queue` |
| Feature test | `tests/feature/` |

### 2.2 Perbedaan penting

1. **Halaman web bukan SPA dengan React Router.**
   - Browser meminta `/`.
   - Server Go yang menentukan halaman React mana yang dirender.
   - Handler mengirim nama komponen dan props.
   - Inertia memuat komponen dari `resources/js/pages/`.

2. **Tidak ada API terpisah untuk data halaman.**
   - Di Express + React, biasanya ada `GET /api/posts` lalu React fetch.
   - Di sini, handler `posts.Index` langsung mengirim `posts` sebagai props ke halaman `Posts/Index`.
   - API tetap bisa dibuat di `routes/api.go` untuk klien lain (mobile, integrasi, dsb).

3. **Routing tetap di server.**
   - URL, method, middleware, dan validasi ada di Go.
   - Frontend tidak punya daftar route sendiri.

4. **Handler mengembalikan response, bukan melempar exception.**
   - Error dikembalikan dengan `web.Fail(err)` atau `web.Abort(status)`.
   - Framework yang mengubahnya menjadi halaman error/JSON.

5. **Context adalah kunci.**
   - `*web.Request` implements `context.Context`.
   - Query database, service, config, dan logger menerima `r` atau `ctx`.
   - Ini mirip `req` yang membawa dependency aplikasi, bukan global variable.

---

## 3. Struktur Folder dan Penempatan Kode

### 3.1 Pohon folder utama

```text
.
├── main.go                         # Entry point aplikasi
├── bootstrap/
│   └── app.go                      # Composition root: routes, middleware, DB, services, dll.
├── routes/
│   ├── web.go                      # Route halaman web (session, CSRF, Inertia)
│   ├── api.go                      # Route API stateless, prefix /api
│   └── channels.go                 # Otorisasi private/presence channel
├── handlers/
│   └── welcome/
│       └── welcome.go              # Handler untuk halaman welcome
├── models/
│   └── user.go                     # Model User + CurrentUser
├── services/
│   └── services.go                 # Dependency aplikasi yang dibangun sekali
├── commands/
│   ├── commands.go                 # Daftar command
│   ├── inspire.go                  # Contoh command
│   └── schedule.go                 # Jadwal command
├── events/
│   └── example.go                  # Contoh event
├── listeners/
│   ├── listeners.go                # Daftar listener
│   └── example.go                  # Contoh listener
├── jobs/
│   └── jobs.go                     # Daftar job (saat ini kosong)
├── database/
│   ├── migrations/                 # Migration tabel
│   ├── seeders/                    # Seeder data awal
│   ├── factories/                  # Factory data palsu
│   └── schema/                     # Schema dump (embed)
├── resources/
│   ├── resources.go                # Embed folder views ke binary
│   ├── views/app.html              # Root view Inertia
│   ├── css/app.css                 # Tailwind + tema
│   ├── images/                     # Gambar yang diproses Vite
│   └── js/
│       ├── app.tsx                 # Entry point React + Inertia
│       ├── pages/                  # Halaman Inertia
│       │   ├── Welcome.tsx
│       │   └── Error.tsx
│       └── welcome/                # Helper khusus fitur welcome
│           ├── terrain.ts
│           └── terrain.wgsl
├── tests/
│   ├── tests.go                    # Setup test client
│   └── feature/                    # Feature test
├── public/                         # Aset statis yang disajikan apa adanya
├── storage/                        # File runtime (log, cache, dll.)
├── .env                            # Konfigurasi lokal
├── .env.example                    # Contoh konfigurasi
├── go.mod / go.sum                 # Dependency Go
├── package.json                    # Dependency & script frontend
└── vite.config.ts                  # Konfigurasi Vite, lint, format
```

### 3.2 Penempatan komponen dan kode

| Jenis kode | Tempat yang benar | Catatan |
|---|---|---|
| Halaman | `resources/js/pages/` | Nama file menentukan nama page Inertia |
| Komponen UI reusable | `resources/js/components/` | Belum ada; buat saat benar-benar dipakai ulang |
| Layout | `resources/js/layouts/` | Belum ada; cocok untuk navbar/sidebar |
| Logika khusus satu fitur | `resources/js/<fitur>/` | Contoh: `resources/js/welcome/terrain.ts` |
| Gambar yang diproses Vite | `resources/images/` | Import dari TSX |
| File statis tanpa proses Vite | `public/` | Contoh: `favicon.ico` |
| Root HTML Inertia | `resources/views/app.html` | Satu untuk semua halaman |
| Style global | `resources/css/app.css` | Tailwind v4 |
| Route | `routes/web.go` atau `routes/api.go` | Web = session + Inertia; API = stateless |
| Handler HTTP | `handlers/<resource>/` | Satu package per resource |
| Model | `models/` | Satu file per model |
| Migration | `database/migrations/` | Forward-only |
| Seeder | `database/seeders/` | Data awal |
| Factory | `database/factories/` | Data test |
| Service | `services/` | Client eksternal/dependency bersama |
| Job queue | `jobs/` | Daftarkan di `jobs/jobs.go` |
| Event | `events/` | Struct kejadian |
| Listener | `listeners/` | Reaksi terhadap event; daftarkan di `listeners/listeners.go` |
| Command | `commands/` | Daftarkan di `commands/commands.go` |
| Jadwal | `commands/schedule.go` | Cron/schedule |
| Test | `tests/feature/` | Feature test HTTP dan test komponen |

### 3.3 Aturan penamaan page Inertia

`inertia.Render("Welcome", ...)` akan mencari:

```text
resources/js/pages/Welcome.tsx
```

`inertia.Render("Posts/Show", ...)` akan mencari:

```text
resources/js/pages/Posts/Show.tsx
```

Nama page bersifat **case-sensitive** dan mengikuti struktur folder. Plugin `@inertiajs/vite` menyuntikkan resolver otomatis ke `createInertiaApp`, jadi Anda tidak perlu menulis `resolve` manual selama file berada di `resources/js/pages`.

---

## 4. Bagian Backend (Go)

### 4.1 Entry point dan composition root

`main.go` sangat tipis:

```go
package main

import (
	laravel "go.laravel.com"

	"app/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
```

Semua konfigurasi aplikasi ada di `bootstrap/app.go`. Anggap file ini sebagai `app.js` tempat Anda memasang route, middleware, database, dan dependency.

Bagian penting `bootstrap.Options()`:

```go
Routes: laravel.Routes{
	Web:      routes.Web,
	API:      routes.API,
	Channels: routes.Channels,
	Health:   "/up",
},
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Web.Append(auth.Session[models.User]{})
	m.Web.Append(inertia.Middleware{
		Share:     share,
		ErrorPage: "Error",
	})
},
Drivers:    []db.Driver{sqlite.Driver},
Migrations: migrations.All,
Seeders:    seeders.All,
Commands:   commands.All,
Schedule:   commands.Schedule,
Listeners:  listeners.All,
Jobs:       jobs.All,
Services:   laravel.BuildServices(services.New),
```

Yang perlu dipahami:

- `Routes.Web` = route untuk browser. Punya session, cookie, CSRF, auth session, dan Inertia.
- `Routes.API` = route stateless. Prefix otomatis `/api`.
- `Routes.Channels` = otorisasi channel broadcasting.
- `Health` = endpoint kesehatan `/up`, dijawab kernel sebelum middleware.
- `Drivers` = driver database. Saat ini SQLite.
- `Migrations`, `Seeders`, `Commands`, `Listeners`, `Jobs` = daftar yang harus didaftarkan eksplisit. Framework tidak memindai folder otomatis.
- `Services` = dependency aplikasi yang dibangun sekali dan dipakai semua request.

`share` mengirim props global ke semua halaman Inertia:

```go
func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}
```

`name` berasal dari `APP_NAME`. `status` adalah flash message session (belum dipakai di halaman saat ini).

---

### 4.2 Lifecycle request

Alur request web secara garis besar:

```text
Browser
  |
  v
HTTP kernel (Go net/http)
  |
  +--> health route /up? (dijawab lebih awal)
  |
  v
Global middleware
  |
  v
Router mencari route
  |
  v
Middleware group (web / api)
  |
  v
Route middleware (mis. auth.Authenticate)
  |
  v
Handler
  |
  v
Response
  |
  v
Middleware berjalan terbalik
  |
  v
Browser
```

Detail untuk route web:

1. Request masuk ke kernel Laravel.
2. Kernel membuat `*web.Request`, memberi request ID, dan menaruh application context di dalamnya.
3. Global middleware berjalan: security header, host check, CORS, trim input, dll.
4. Router mencocokkan method + path.
5. Route web berjalan dengan middleware group `web`: decrypt cookie, start session, CSRF, `auth.Session`, dan `inertia.Middleware`.
6. Handler dipanggil.
7. Response melewati middleware secara terbalik.
8. Session disimpan, lalu response dikirim.
9. Setelah response, callback `r.OnFinish` (jika ada) dijalankan dan request dicatat di log.

Route API tidak memakai session/CSRF dan error-nya selalu JSON.

---

### 4.3 Routes

#### `routes/web.go`

```go
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
```

Route yang tersedia:

| Method | Path | Handler | Hasil |
|---|---|---|---|
| GET | `/` | `welcome.Show` | Halaman Inertia `Welcome` |
| * | path tidak dikenal | fallback | `404` / halaman `Error` |

Fallback penting: jangan biarkan React menangani URL yang tidak dikenal. Server tetap sumber kebenaran route.

#### `routes/api.go`

```go
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
```

Karena ada prefix `/api`, endpoint sebenarnya adalah:

```text
GET /api/version
```

Response:

```json
{ "laravel": "v0.2.0" }
```

#### `routes/channels.go`

```go
func Channels(channel *routing.Channels) {
	channel.Private("example-channel", func(_ *web.Request, _ *models.User) (bool, error) {
		return true, nil
	})
}
```

Ini contoh otorisasi private channel. Belum ada setup frontend Echo/WebSocket, jadi channel ini hanya contoh.

---

### 4.4 Handlers

Handler adalah fungsi dengan signature:

```go
func Handler(r *web.Request) *web.Response
```

Contoh `handlers/welcome/welcome.go`:

```go
func Show(r *web.Request) *web.Response {
	return inertia.Render("Welcome", inertia.Props{"laravelVersion": laravel.Version})
}
```

Artinya:

- Render komponen React `resources/js/pages/Welcome.tsx`.
- Kirim prop `laravelVersion`.
- Frontend menerima `laravelVersion` di props komponen.

#### Cara membaca request

| Kebutuhan | API |
|---|---|
| Body/form/JSON + validasi | `r.Validate[NewPost]()` |
| Query string | `r.Query[PostFilters]()` |
| Route parameter | `r.PathValue("post")`, `r.PathInt("post")` |
| Model dari route parameter | `model.FromRoute[models.Post](r, "post")` |
| User login | `r.User[models.User]()` atau `models.CurrentUser(r)` |
| Session | `r.Session()` |
| Service | `services.From(r)` |
| Header | `r.Header.Get("...")` |
| Cookie | API cookie Laravel |

#### Cara mengembalikan response

| Kebutuhan | API |
|---|---|
| Halaman Inertia | `inertia.Render("Page", props)` |
| JSON | `web.JSON(value)` |
| Redirect | `web.Redirect(url)`, `web.RedirectRoute(...)` |
| Error | `web.Fail(err)` |
| HTTP error | `web.Abort(status)` |
| Teks | `web.Text(...)` |
| View HTML | `web.View(...)` |

Handler sebaiknya tipis: baca input, otorisasi, lakukan aksi, kembalikan response. Logika domain yang panjang dipindahkan ke `actions/` (belum ada di app ini) atau service/job.

---

### 4.5 Models

Contoh `models/user.go`:

```go
type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
```

Hal penting:

- Nama tabel diturunkan dari nama struct: `User` → `users`.
- Nama kolom diturunkan dari nama field: `EmailVerifiedAt` → `email_verified_at`.
- `Password` dan `RememberToken` diberi `json:"-"`, jadi tidak pernah ikut JSON/Inertia props.
- Kolom nullable memakai pointer: `*time.Time`, `*string`.
- `CurrentUser` mengambil user dari context request.
- Model bukan Active Record. Query dilakukan lewat `model.Query[T]()`.

Contoh query:

```go
users, err := model.Query[models.User]().
	WhereEq("email", "test@example.com").
	Get(r)
if err != nil {
	return web.Fail(err)
}
```

Contoh create:

```go
user := models.User{Name: "Arief", Email: "arief@example.com"}
if err := model.Create(r, &user); err != nil {
	return web.Fail(err)
}
```

---

### 4.6 Database dan migration

Database saat ini **SQLite**:

```env
DATABASE_URL=sqlite:database/database.sqlite
```

Driver didaftarkan di `bootstrap/app.go`:

```go
Drivers: []db.Driver{sqlite.Driver},
```

Lokasi file database mengikuti base path aplikasi: `database/database.sqlite`.

Karakteristik driver SQLite di framework ini:

- Membuat file database jika belum ada.
- Foreign key aktif.
- Busy timeout 5 detik.
- Waktu disimpan UTC.
- Write transaction memakai `BEGIN IMMEDIATE`.
- WAL journaling untuk database berbasis file.
- `:memory:` didukung untuk test.

#### Migration yang ada

| File | Isi |
|---|---|
| `0001_01_01_000000_create_users_table.go` | Tabel `users`, lalu `session.CreateTable(ctx)` untuk tabel `sessions` |
| `0001_01_01_000001_create_cache_table.go` | Tabel cache |
| `0001_01_01_000002_create_jobs_table.go` | Tabel jobs/queue |

Perhatikan: tabel `sessions` dibuat di migration users, bukan di migration terpisah. Ini penting saat membaca alur session.

#### Seeder dan factory

`database/seeders/seeders.go` membuat user contoh:

```go
_, err := factories.User.Create(ctx, func(user *models.User) {
	user.Name = "Test User"
	user.Email = "test@example.com"
})
```

`database/factories/user.go` mendefinisikan data palsu:

```go
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})
```

Gunakan factory untuk test, seeder untuk data awal.

#### Schema dump

`database/schema/schema.go` meng-embed file schema SQL ke binary. Ini berguna saat migration di-squash. Saat ini folder schema belum berisi dump SQL.

---

### 4.7 Services

`services/services.go` saat ini kosong:

```go
type Services struct{}

func New(env *config.Env, app *laravel.App) Services {
	return Services{}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
```

Konsepnya:

- `New` dipanggil **sekali** saat aplikasi start.
- Semua request/job/command berbagi instance service.
- Service harus thread-safe.
- Jangan menyimpan data per-request di field service.
- Untuk membaca env, lakukan di `New`, bukan di handler.
- Akses dari handler: `services.From(r).NamaField`.

Ini tempat yang tepat untuk client Stripe, email provider, storage, dsb.

---

### 4.8 Authentication dan session

Di `bootstrap/app.go`:

```go
m.Web.Append(auth.Session[models.User]{})
```

Artinya route web memiliki session authentication. Namun aplikasi ini **belum punya route login/register/logout**. Jadi:

- Session tetap dibuat dan disimpan.
- `r.User[models.User]()` akan `nil` untuk semua pengunjung saat ini.
- `models.CurrentUser(r)` juga `nil`.

Session disimpan di database:

```env
SESSION_DRIVER=database
SESSION_TABLE=sessions
```

Tabel `sessions` dibuat oleh `session.CreateTable(ctx)` di migration users.

Jika nanti menambah login:

1. Tambahkan route login di `routes/web.go`.
2. Buat handler `handlers/auth` (atau sub-resource yang sesuai).
3. Validasi input dengan `r.Validate`.
4. Cari user dengan `model.Query[models.User]()`.
5. Verifikasi password.
6. Simpan user ke session lewat API auth framework.
7. Redirect ke halaman yang dilindungi.

Untuk route yang butuh login, tambahkan middleware `auth.Authenticate{}` pada route atau group.

---

### 4.9 Validation

Belum ada form di aplikasi ini, tetapi polanya seperti ini:

```go
type NewPost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *NewPost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPost]()
	if err != nil {
		return web.Fail(err)
	}

	// gunakan form.Title, form.Body
}
```

Jika validasi gagal, framework mengembalikan error validasi ke Inertia, dan frontend menerima `errors` di props.

---

### 4.10 Events, listeners, jobs

#### Event

`events/example.go`:

```go
type ExampleEvent struct {
	ID uint64
}
```

Event hanyalah struct data. Saat ini belum ada kode yang men-dispatch event ini.

#### Listener

`listeners/example.go`:

```go
func HandleExample(ctx context.Context, e events.ExampleEvent) error {
	slog.InfoContext(ctx, "Example event received", "id", e.ID)
	return nil
}
```

Listener didaftarkan di `listeners/listeners.go`:

```go
var All = []laravel.Listener{
	laravel.Listen(HandleExample),
}
```

Kalau lupa mendaftarkan listener, event tetap bisa di-dispatch tetapi listener tidak dipanggil dan tidak ada peringatan.

#### Jobs

`jobs/jobs.go`:

```go
var All = []any{}
```

Belum ada job. Queue worker tetap berjalan di development (`npm run dev:queue`), tetapi tidak ada job yang diproses.

---

### 4.11 Console command dan schedule

`commands/inspire.go` mendefinisikan command `inspire`:

```go
func (*Inspire) Name() string        { return "inspire" }
func (*Inspire) Description() string { return "Display an inspiring quote" }

func (*Inspire) Run(ctx context.Context, c *console.Console) error {
	c.Line(inspiring.Quote())
	return nil
}
```

`commands/schedule.go`:

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
}
```

Jadi command `inspire` dijadwalkan setiap jam.

---

### 4.12 Error handling

Pola di handler:

```go
post, err := model.FromRoute[models.Post](r, "post")
if err != nil {
	return web.Fail(err)
}
```

- `web.Fail(err)` mengubah error menjadi response error.
- `web.Abort(http.StatusNotFound)` untuk status tertentu.
- Untuk route web, error dirender sebagai halaman Inertia `Error`.
- Untuk route API, error selalu JSON.

Halaman error ada di:

```text
resources/js/pages/Error.tsx
```

Komponen ini menerima props:

```ts
interface Props {
	error: {
		status: number;
		message: string;
	};
}
```

---

### 4.13 Testing

Setup test ada di `tests/tests.go`:

```go
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
```

Yang penting:

- Test memakai `bootstrap.Options()` yang sama dengan aplikasi.
- `RefreshDatabase` membuat database test bersih untuk setiap test.
- Dengan SQLite, setiap test client mendapat database in-memory baru.
- `SESSION_DRIVER=memory` mempercepat test.
- `QUEUE_CONNECTION=sync` membuat job langsung dieksekusi di test.

Contoh test:

```go
func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Welcome").
		AssertProp("laravelVersion", laravel.Version)
}
```

Jalankan:

```bash
go test ./...
```

---

## 5. Bagian Frontend (React + Inertia)

### 5.1 Konsep Inertia

Inertia bukan SPA murni dan bukan SSR tradisional. Alurnya:

1. Kunjungan pertama: browser meminta HTML penuh.
2. Server mengembalikan root view `resources/views/app.html`.
3. Root view memuat `resources/js/app.tsx`.
4. Inertia membaca data page dari DOM, me-resolve komponen React, dan me-render props.
5. Kunjungan berikutnya lewat `<Link>`: Inertia melakukan request XHR, server mengembalikan JSON page baru, lalu komponen diganti tanpa reload penuh.

Karena itu:

- Tidak ada React Router.
- Tidak ada `useEffect` untuk fetch data halaman.
- URL tetap URL server.
- Komponen halaman menerima data langsung sebagai props.

---

### 5.2 Root view

`resources/views/app.html`:

```html
<!DOCTYPE html>
<html lang="en">
    <head>
        <meta charset="utf-8">
        <meta name="viewport" content="width=device-width, initial-scale=1">
        <link rel="icon" href="/favicon.ico">
        <link rel="preconnect" href="https://fonts.bunny.net">
        <link rel="stylesheet" href="https://fonts.bunny.net/css?family=instrument-sans:400,500,600|instrument-serif:400,400i">
        {{viteReactRefresh}}
        {{vite "resources/js/app.tsx" (print "resources/js/pages/" .Component ".tsx")}}
        {{.Head}}
    </head>
    <body class="antialiased">
        {{.Body}}
    </body>
</html>
```

Penjelasan:

| Bagian | Fungsi |
|---|---|
| `{{viteReactRefresh}}` | Fast Refresh React saat development |
| `{{vite ...}}` | Memuat entry point dan chunk halaman yang sedang dirender |
| `{{.Head}}` | Head metadata dari Inertia |
| `{{.Body}}` | Root element Inertia (biasanya `<div id="app" data-page="...">`) |

Root view di-embed ke binary lewat `resources/resources.go`:

```go
//go:embed views
var files embed.FS

var Views, _ = fs.Sub(files, "views")
```

Jadi template HTML ikut terkompilasi ke binary Go.

---

### 5.3 Entry point frontend

`resources/js/app.tsx`:

```tsx
import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
});
```

Penjelasan:

- `createInertiaApp` memulai Inertia dan me-mount React ke elemen `#app`.
- `serverHead` mengaktifkan dukungan head server dari Inertia.
- `progress` mengatur warna progress bar navigasi.
- Tidak ada `resolve` manual karena plugin `@inertiajs/vite` menyuntikkan resolver otomatis.
- Tidak ada `setup` manual karena adapter React memakai setup default.

Resolver otomatis mencari file di `resources/js/pages` (dan `Pages` sebagai fallback), dengan ekstensi React/TypeScript yang didukung.

---

### 5.4 Pages

Halaman adalah komponen React default export di `resources/js/pages`.

Contoh `resources/js/pages/Welcome.tsx`:

```tsx
interface Props {
    laravelVersion: string;
}

export default function Welcome({ laravelVersion }: Props) {
    return (
        <>
            <div className="relative flex min-h-screen flex-col items-center justify-center overflow-hidden bg-white text-[#706f6c]">
                <Terrain />

                <footer className="absolute inset-x-0 bottom-6 flex items-center justify-center gap-4">
                    <img
                        src={laravel}
                        alt="Laravel"
                        title={`Laravel for Go v${laravelVersion}`}
                        className="h-6 w-auto opacity-65"
                    />
                    <a href={docs} target="_blank">
                        Documentation
                    </a>
                </footer>
            </div>
        </>
    );
}
```

Props yang dikirim handler:

```go
inertia.Props{"laravelVersion": laravel.Version}
```

harus sesuai dengan tipe props komponen. Tidak ada validasi otomatis di runtime; TypeScript hanya membantu saat compile.

Halaman error `resources/js/pages/Error.tsx` adalah halaman khusus yang dipakai `inertia.Middleware` ketika terjadi error web.

---

### 5.5 Shared props

Semua halaman menerima shared props dari `share` di `bootstrap/app.go`:

- `name` — nama aplikasi.
- `status` — flash message session.

Contoh mengaksesnya di komponen:

```tsx
import { usePage } from '@inertiajs/react';

type SharedProps = {
    name: string;
    status: string | null;
};

export default function SomePage() {
    const { name, status } = usePage<SharedProps>().props;

    return (
        <div>
            <h1>{name}</h1>
            {status && <p>{status}</p>}
        </div>
    );
}
```

Halaman `Welcome` saat ini tidak memakai shared props tersebut.

---

### 5.6 Penempatan komponen: aturan praktis

1. **Halaman** → `resources/js/pages/`
   - Satu file per page.
   - Nama file = nama page Inertia.
   - Contoh: `Welcome.tsx`, `Posts/Index.tsx`, `Posts/Show.tsx`.

2. **Komponen reusable** → `resources/js/components/`
   - Dipakai lebih dari satu halaman.
   - Contoh: `Button.tsx`, `Modal.tsx`, `PostCard.tsx`.
   - Belum ada folder ini; buat saat ada kebutuhan nyata.

3. **Layout** → `resources/js/layouts/`
   - Navbar, sidebar, footer, container.
   - Bisa dipasang lewat properti `layout` pada page atau opsi `defaultLayout` di `createInertiaApp`.

4. **Logika khusus fitur** → `resources/js/<fitur>/`
   - Contoh yang sudah ada: `resources/js/welcome/terrain.ts` dan `terrain.wgsl`.
   - Cocok untuk helper, hook, konstanta, atau aset yang hanya dipakai fitur tersebut.

5. **Komponen yang hanya dipakai satu halaman**
   - Boleh tetap di file halaman (seperti `Terrain` di `Welcome.tsx`).
   - Baru dipindahkan ke `components/` jika dipakai ulang atau file mulai terlalu besar.

6. **Gambar**
   - `resources/images/` untuk gambar yang di-import dan diproses Vite.
   - `public/` untuk file statis yang URL-nya tetap (mis. `favicon.ico`).

---

### 5.7 Styling

`resources/css/app.css`:

```css
@import 'tailwindcss';

@source '../js';

@source not '../../storage';

@theme {
    --font-sans: 'Instrument Sans', ui-sans-serif, system-ui, sans-serif;
    --font-serif: 'Instrument Serif', ui-serif, Georgia, serif;
}
```

- Tailwind v4 tidak memerlukan `tailwind.config.js`.
- `@source '../js'` memberi tahu Tailwind untuk memindai class di folder JS/TSX.
- `@theme` mendefinisikan font dan token desain.
- Utility class ditulis langsung di JSX.
- Font dimuat dari `fonts.bunny.net` di `app.html`.

---

### 5.8 Deep dive halaman Welcome

`Welcome.tsx` memiliki dua bagian:

1. **Konten halaman**:
   - Logo Laravel.
   - Link dokumentasi eksternal.
   - Background terrain.

2. **Komponen `Terrain`**:
   - Membuat `<canvas>`.
   - Menampilkan gambar `sky.webp` sebagai fallback.
   - Secara dinamis meng-import `../welcome/terrain`.
   - Memanggil `renderTerrain(canvas)`.
   - Menyimpan fungsi cleanup dan memanggilnya saat unmount.

Alasannya:

- `terrain.ts` dan WebGPU hanya dimuat saat dibutuhkan, bukan di bundle awal.
- Jika WebGPU tidak tersedia, `catch` menelan error dan fallback gambar tetap tampil.
- `prefers-reduced-motion` dihormati: animasi dimatikan, tetapi terrain tetap dirender.
- `gpu.dispose()` mencegah resource leak.

`resources/js/welcome/terrain.ts`:

```ts
const COLUMNS = 560;
const ROWS = 320;
const INTRO_SECONDS = 2.4;

export async function renderTerrain(canvas: HTMLCanvasElement): Promise<() => void> {
    const gpu = await init();
    const output = surface(gpu, canvas, { dpr: [1, 2], clearColor: [0, 0, 0, 0] });

    const terrain = draw(gpu, {
        shader,
        vertices: 6,
        instances: COLUMNS * ROWS,
        // ...
    });

    await terrain.compile(output);

    const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const time = clock(gpu);

    frameLoop(gpu, (frame) => {
        terrain.set({
            params: {
                resolution: output.size,
                time: reducedMotion ? 0 : time.time,
                // ...
            },
        });
        frame.pass(output, terrain);
    });

    return () => gpu.dispose();
}
```

`terrain.wgsl` adalah shader WGSL. Vite memprosesnya lewat plugin `@vgpu/wgsl/loader-vite` yang dikonfigurasi di `vite.config.ts`.

---

### 5.9 Vite dan aset

`vite.config.ts`:

```ts
plugins: lazyPlugins(() => [
    laravel({
        input: ['resources/css/app.css', 'resources/js/app.tsx'],
        refresh: false,
        detectTls: false,
    }),
    inertia(),
    react(),
    tailwindcss(),
    wgslVitePlugin(),
]),
```

- `input` menentukan entry point build.
- `inertia()` mengaktifkan transform resolver page Inertia.
- `react()` mengaktifkan JSX/Fast Refresh.
- `tailwindcss()` memproses Tailwind v4.
- `wgslVitePlugin()` memproses shader `.wgsl`.
- Build production ditulis ke `public/build`.
- `npm run build:ssr` membangun bundle SSR; `INERTIA_SSR=false` berarti SSR tidak aktif saat ini.

---

## 6. Alur Proses yang Berjalan Saat Ini

### 6.1 Alur halaman welcome (full page load)

```text
Browser GET /
  |
  v
routes/web.go: route.Get("/", welcome.Show)
  |
  v
handlers/welcome/welcome.go: Show
  |
  v
inertia.Render("Welcome", { laravelVersion })
  |
  v
inertia.Middleware + resources/views/app.html
  |
  v
resources/js/app.tsx
  |
  v
resolver Inertia mencari resources/js/pages/Welcome.tsx
  |
  v
React merender Welcome
  |
  v
Terrain dynamic import -> WebGPU canvas (fallback: sky.webp)
```

Langkah detail:

1. Browser meminta `/`.
2. Kernel membuat request context.
3. Middleware web berjalan: cookie, session, CSRF, auth, Inertia.
4. Router menemukan `welcome.Show`.
5. Handler mengirim page name `Welcome` dan prop `laravelVersion`.
6. Inertia middleware merender root view.
7. `app.html` memuat `app.tsx` dan chunk `Welcome.tsx`.
8. Inertia me-mount React.
9. `Welcome` menerima `laravelVersion`.
10. `Terrain` dijalankan di client; jika WebGPU gagal, fallback gambar dipakai.

### 6.2 Alur navigasi Inertia (setelah menambah link)

Jika nanti Anda menambahkan:

```tsx
import { Link } from '@inertiajs/react';

<Link href="/posts">Posts</Link>
```

Maka:

1. Klik link dicegat Inertia.
2. Inertia mengirim XHR ke `/posts` dengan header Inertia.
3. Server menjalankan route/handler seperti biasa.
4. Server mengembalikan JSON berisi page name + props.
5. Inertia me-resolve komponen baru dan mengganti halaman tanpa reload penuh.

### 6.3 Alur API version

```text
Browser/script GET /api/version
  |
  v
routes/api.go: version
  |
  v
web.JSON({"laravel": "..."})
```

Tidak ada session, cookie, atau Inertia di jalur ini.

### 6.4 Alur 404

```text
GET /tidak-ada
  |
  v
tidak ada route yang cocok
  |
  v
routes/web.go fallback
  |
  v
web.Abort(404)
  |
  v
inertia.Middleware merender halaman Error.tsx
```

Untuk route API, error 404 dikembalikan sebagai JSON.

### 6.5 Alur session

1. Request web masuk.
2. Middleware session membuat/membaca cookie session.
3. Session disimpan di tabel `sessions` (karena `SESSION_DRIVER=database`).
4. `auth.Session[models.User]{}` mencoba memuat user dari session.
5. Karena belum ada login, user tetap `nil`.
6. `share` mengambil `status` dari session dan mengirimnya ke semua halaman.
7. Setelah response, session disimpan.

### 6.6 Alur event (contoh, belum aktif)

Saat ini:

- `events.ExampleEvent` didefinisikan.
- `listeners.HandleExample` terdaftar.
- Tidak ada kode yang memanggil dispatch.

Jika nanti ada kode:

```go
event.Dispatch(r, events.ExampleEvent{ID: 1})
```

Maka listener akan menulis log:

```text
Example event received id=1
```

### 6.7 Alur schedule

`commands/schedule.go` mendaftarkan `inspire` setiap jam. Saat scheduler berjalan, command `inspire` dieksekusi dan mencetak kutipan.

Untuk menjalankan command secara manual:

```bash
go run . inspire
# atau, jika CLI laravel tersedia:
laravel inspire
```

### 6.8 Alur migration database

```text
go run . migrate
  |
  v
bootstrap.Options().Migrations
  |
  v
database/migrations/migrations.go
  |
  v
SQLite database/database.sqlite
```

Migration yang dijalankan berurutan:

1. users + sessions.
2. cache.
3. jobs.

### 6.9 Alur test

```text
go test ./...
  |
  v
tests.New(t)
  |
  v
bootstrap.Options() + env testing + RefreshDatabase
  |
  v
client.Get("/")
  |
  v
assert response
```

Test memakai database in-memory SQLite, jadi tidak menyentuh database development.

---

## 7. Resep: Menambah Fitur Baru (Contoh Posts)

Bagian ini menunjukkan pola end-to-end yang bisa Anda tiru. Tidak ada kode yang ditambahkan ke aplikasi; ini panduan.

### 7.1 Backend

1. **Migration** — `database/migrations/0001_01_01_000003_create_posts_table.go`

```go
func createPostsTable(ctx context.Context) error {
	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Text("body")
		table.Timestamps()
	})
}
```

Daftarkan di `database/migrations/migrations.go`:

```go
{Name: "0001_01_01_000003_create_posts_table", Run: createPostsTable}
```

2. **Model** — `models/post.go`

```go
type Post struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

3. **Handler** — `handlers/posts/posts.go`

```go
type NewPost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *NewPost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Index", inertia.Props{"posts": posts})
}

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{"post": post})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPost]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{
		UserID: models.CurrentUser(r).ID,
		Title:  form.Title,
		Body:   form.Body,
	}

	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", "post", &post)
}
```

4. **Route** — `routes/web.go`

```go
route.Get("/posts", posts.Index).Name("posts.index")
route.Inertia("/posts/create", "Posts/Create").Name("posts.create")
route.Post("/posts", posts.Store).Name("posts.store").Middleware(auth.Authenticate{})
route.Get("/posts/{post}", posts.Show).Name("posts.show")
```

Route `Store` memakai `auth.Authenticate` karena handler membaca `models.CurrentUser(r).ID`.

### 7.2 Frontend

1. **Halaman index** — `resources/js/pages/Posts/Index.tsx`

```tsx
import { Link } from '@inertiajs/react';

type Post = {
    id: number;
    title: string;
    body: string;
};

export default function Index({ posts }: { posts: Post[] }) {
    return (
        <main>
            <h1>Posts</h1>
            <ul>
                {posts.map((post) => (
                    <li key={post.id}>
                        <Link href={`/posts/${post.id}`}>{post.title}</Link>
                    </li>
                ))}
            </ul>
        </main>
    );
}
```

2. **Halaman form/create** — `resources/js/pages/Posts/Create.tsx`

Gunakan `useForm` dari `@inertiajs/react`:

```tsx
import { useForm } from '@inertiajs/react';

export default function Create() {
    const { data, setData, post, processing, errors } = useForm({
        title: '',
        body: '',
    });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        post('/posts');
    }

    return (
        <form onSubmit={submit}>
            <input value={data.title} onChange={(e) => setData('title', e.target.value)} />
            {errors.title && <p>{errors.title}</p>}

            <textarea value={data.body} onChange={(e) => setData('body', e.target.value)} />
            {errors.body && <p>{errors.body}</p>}

            <button disabled={processing}>Save</button>
        </form>
    );
}
```

3. **Komponen reusable** — `resources/js/components/PostCard.tsx`

Jika kartu post dipakai di beberapa halaman, pindahkan markup ke sini.

4. **Layout** — `resources/js/layouts/AppLayout.tsx`

Jika semua halaman butuh navbar/sidebar, buat layout dan pasang di page atau `createInertiaApp`.

### 7.3 Test

`tests/feature/posts_test.go`:

```go
func TestPostsIndexRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/posts").
		AssertOK().
		AssertInertia("Posts/Index")
}
```

Untuk test yang butuh data:

```go
client := tests.New(t)
user := client.Create(factories.User)

client.ActingAs(&user).Get("/posts").AssertOK()
```

`client.Create(factories.User)` membuat user lewat factory dan database test. `client.ActingAs(&user)` membuat request berikutnya seolah-olah login sebagai user tersebut.

### 7.4 Alur end-to-end setelah fitur ditambahkan

```text
GET /posts
  -> routes/web.go: posts.Index
  -> handlers/posts.Index
  -> model.Query[models.Post]().Latest("created_at").Get(r)
  -> inertia.Render("Posts/Index", { posts })
  -> resources/js/pages/Posts/Index.tsx
  -> React menampilkan daftar post

POST /posts
  -> routes/web.go: posts.Store
  -> handlers/posts.Store
  -> r.Validate[NewPost]()
  -> model.Create(r, &post)
  -> web.RedirectRoute("posts.show", "post", &post)
  -> GET /posts/{id}
  -> handlers/posts.Show
  -> inertia.Render("Posts/Show", { post })
  -> resources/js/pages/Posts/Show.tsx
```

Ini pola utama Laravel for Go + Inertia: **server menentukan halaman dan data; React hanya merender props.**

---

## 8. Command Penting

| Kebutuhan | Command |
|---|---|
| Menjalankan server + queue + Vite | `npm run dev` |
| Menjalankan server Go saja | `go run .` atau `laravel serve` |
| Menjalankan Vite saja | `npm run dev:vite` |
| Menjalankan queue worker | `npm run dev:queue` |
| Menjalankan migration | `go run . migrate` atau `laravel migrate` |
| Menjalankan seeder | `go run . db:seed` (sesuai command framework) |
| Menjalankan command inspire | `go run . inspire` |
| Melihat daftar route | `go run . route:list` |
| Menjalankan semua test | `go test ./...` |
| Menjalankan test tertentu | `go test ./tests/feature -run Posts` |
| Cek tipe frontend | `npm run types:check` |
| Lint/format frontend | `npm run check` / `npm run check:fix` |
| Build production | `npm run build` |
| Build SSR | `npm run build:ssr` |

Catatan: jika CLI `laravel` tidak terpasang, gunakan `go run . <command>`.

---

## 9. Troubleshooting Umum

### Halaman Inertia tidak ditemukan

Gejala:

```text
Page not found: Posts/Index
```

Penyebab:

- File tidak ada di `resources/js/pages/Posts/Index.tsx`.
- Nama page di handler tidak sama dengan path file.
- Ekstensi bukan `.tsx`/`.jsx` yang didukung resolver.
- Folder bukan `pages`/`Pages` dan tidak dikonfigurasi.

### Asset tidak muncul / style hilang

- Jalankan `npm run dev` atau `npm run build`.
- Cek `public/build` atau Vite dev server.
- Pastikan `vite` dipanggil di root view.

### Error driver database

Gejala:

```text
db: the database URL's scheme is sqlite, but the application's drivers open postgres
```

Penyebab:

- `DATABASE_URL` dan `Drivers` di `bootstrap/app.go` tidak cocok.

Solusi:

- Untuk SQLite: `DATABASE_URL=sqlite:database/database.sqlite` dan `sqlite.Driver`.
- Untuk PostgreSQL: `postgres.Driver` dan URL `postgres://...`.

### Test gagal karena database

- Pastikan `RefreshDatabase` ada di `tests/tests.go`.
- Dengan SQLite, test memakai database in-memory; tidak perlu server database.
- Jika mengganti ke PostgreSQL/MySQL, user database perlu izin membuat database test.

### `inertia.Render` di route API

Inertia hanya bekerja di route yang melewati `inertia.Middleware` (group web). Jangan memanggil `inertia.Render` dari `routes/api.go`.

### Data sensitif muncul di props

Semua props Inertia dikirim ke browser. Pastikan field sensitif diberi `json:"-"` pada model, dan jangan mengirim password/token ke props.

---

## 10. Urutan Belajar yang Disarankan

1. **Baca `main.go` dan `bootstrap/app.go`**
   - Pahami bahwa `Options()` adalah pusat konfigurasi.

2. **Ikuti alur `GET /`**
   - `routes/web.go` → `handlers/welcome/welcome.go` → `inertia.Render` → `resources/js/pages/Welcome.tsx`.

3. **Ubah satu prop**
   - Tambahkan prop baru di handler, lalu tampilkan di `Welcome.tsx`.
   - Ini melatih alur BE → FE.

4. **Tambah route + halaman sederhana**
   - Misalnya `/about` dengan `inertia.Render("About")`.
   - Buat `resources/js/pages/About.tsx`.

5. **Tambah model + migration + query**
   - Ikuti pola `models/user.go` dan `database/migrations/`.

6. **Tambah form + validasi**
   - Gunakan `r.Validate` di handler dan `useForm` di React.

7. **Tambah test feature**
   - Mulai dari `AssertOK`, `AssertInertia`, lalu `AssertProp`.

8. **Baru masuk ke events/jobs/queues**
   - Setelah alur request dasar nyaman.

---

## 11. Ringkasan Arsitektur

```text
                         +----------------------+
                         |  Browser / Client    |
                         +----------+-----------+
                                    |
                    GET /           |           GET /api/version
                                    v
                    +-------------------------------+
                    |   Go HTTP kernel              |
                    |   main.go -> laravel.Run      |
                    |   bootstrap/app.go            |
                    +---------------+---------------+
                                    |
              +---------------------+---------------------+
              |                                           |
              v                                           v
    routes/web.go                                routes/api.go
    (session, CSRF, auth, Inertia)               (stateless, JSON)
              |                                           |
              v                                           v
    handlers/welcome.Show                        version handler
              |                                           |
              v                                           v
    inertia.Render("Welcome", props)             web.JSON(...)
              |
              v
    resources/views/app.html
              |
              v
    resources/js/app.tsx
              |
              v
    resources/js/pages/Welcome.tsx
              |
              v
    React renders UI + Terrain
```

Inti yang perlu diingat:

- **Go adalah server dan router.**
- **React adalah lapisan presentasi.**
- **Inertia adalah jembatan props, bukan REST client manual.**
- **Database diakses lewat model/query Go, bukan dari React.**
- **Semua dependency didaftarkan di `bootstrap/app.go`.**
- **Halaman React ditempatkan di `resources/js/pages` dan dipanggil dengan nama page.**
- **Komponen reusable ditempatkan di `resources/js/components`; helper fitur di `resources/js/<fitur>`.**

Dengan pola ini, Anda bisa membangun fitur seperti di Express + React, tetapi routing, session, validasi, database, dan pengiriman data halaman ditangani oleh server Go dan Inertia.
