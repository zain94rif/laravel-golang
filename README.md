<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>


## ZaaS (Laravel for Go)

Aplikasi ERP ZaaS berbasis **Laravel for Go** + **Inertia.js** + **Svelte** + **TypeScript** + **Tailwind CSS** + **SQLite**.

> Status: scaffold + skeleton modul BE (lihat `zaas-docs/`). UI masih skeleton.

### Prasyarat
- Go (sesuai `go.mod`)
- Bun

### Menjalankan aplikasi
```bash
cp .env.example .env
touch database/database.sqlite
go run . migrate
bun install
bun run dev
```

### Perintah penting
```bash
go test ./... -count=1
go vet ./...
bun run types:check
bun run build
```

### Dokumen
- `zaas-docs/README.md` (PRD/playbook)
- `docs/PANDUAN-APLIKASI.md` (panduan app)
- `docs/FE-MIGRATION-BUN-SVELTE.md` (catatan migrasi FE)
