# Rencana Migrasi FE: npm + React -> Bun + Svelte

Dokumen ini untuk agent/kontributor berikutnya. Status: **SELESAI (migrasi skeleton FE)** — 2026-12-11.

Hasil verifikasi:
- `bun install` ✅
- `bun run types:check` (`svelte-check`) ✅
- `bun run build` ✅
- `go test ./... -count=1` ✅

Catatan: page masih skeleton; SSR Svelte belum disiapkan (`build:ssr`/`ssr` script lama masih ada).

## Tujuan

- Package manager/runtime dev: **Bun** (menggantikan npm untuk install/run script).
- UI framework: **Svelte** (menggantikan React) dengan Inertia.js.
- Tetap pakai Laravel for Go + Inertia protocol (BE tidak perlu dirombak).

## Status Saat Ini (baseline)

Stack FE aktif:
- React 19 + `@inertiajs/react` + `@vitejs/plugin-react`
- Vite Plus (`vp`) via `package.json` scripts (`npm run dev`, `npm run build`, dst.)
- Entry: `resources/js/app.tsx`
- Root view: `resources/views/app.html` memuat `{{viteReactRefresh}}` dan `{{vite "resources/js/app.tsx" (print "resources/js/pages/" .Component ".tsx")}}`
- Halaman Inertia: `resources/js/pages/**/*.tsx` (termasuk stub skeleton modul)
- TS config: `tsconfig.json` (`jsx: react-jsx`, include `*.ts/tsx`)
- SSR belum aktif (script ada, tapi tidak ada `resources/js/ssr.tsx` / bundle SSR)

File kunci yang akan terdampak:
- `package.json` (scripts + dependencies)
- `bun.lock` (baru, menggantikan `package-lock.json` saat migrasi final)
- `vite.config.ts`
- `tsconfig.json` (+ `svelte.config.*` bila diperlukan)
- `resources/views/app.html`
- `resources/js/app.tsx` -> `resources/js/app.ts`/`app.js` (entry Svelte)
- `resources/js/pages/**/*.tsx` -> `*.svelte`
- `resources/js/welcome/*` (dead code saat ini; hapus atau migrasi sekalian)
- `AGENTS.md`, `README.md`, `zaas-docs/README.md`, `zaas-docs/20_FE_AGENT.md`, `docs/PANDUAN-APLIKASI.md`

## Apakah Bisa?

**Bisa.** Inertia mendukung adapter Svelte; Laravel for Go/Inertia di sisi server hanya mengirim component name + props, jadi BE umumnya tidak berubah.

Namun ini **bukan rename tooling saja**. Ini migrasi framework UI:
- semua komponen/page React harus ditulis ulang ke Svelte;
- adapter Inertia, Vite plugin, TS config, dan entry app harus diganti;
- perilaku form/link/head/progress Inertia perlu disesuaikan ke API Svelte.

## Kenapa Sekarang Waktu yang Tepat

- Jumlah page masih skeleton/minimal, jadi biaya rewrite rendah.
- Belum ada design system/layout/form kompleks.
- Belum ada test frontend.

Kalau ditunda sampai modul W1-W7 sudah banyak, biaya migrasi akan naik tajam.

## Dampak ke Kecepatan (realistis)

Yang kemungkinan membaik:
- `bun install` biasanya lebih cepat dari npm.
- Bundle/runtime UI Svelte umumnya lebih kecil untuk UI sederhana.

Yang tidak otomatis membaik:
- Build tool tetap Vite/Vite Plus; bottleneck build bisa tetap di bundler.
- Kecepatan app sebenarnya lebih dipengaruhi query DB, payload props, desain UI, dan caching.

Jangan klaim "lebih cepat" tanpa benchmark sederhana (build time, bundle size, page load lokal).

## Rencana Migrasi Bertahap

### Fase 0 — Keputusan & persiapan (tanpa memecah BE)
- [ ] Bekukan penambahan page React baru.
- [ ] Verifikasi kompatibilitas versi:
  - `@inertiajs/svelte` yang kompatibel dengan `@inertiajs/vite`/Inertia v3 yang dipakai.
  - plugin Svelte untuk Vite/Vite Plus (`@sveltejs/vite-plugin-svelte` versi yang cocok).
  - Bun + Vite Plus (`vp`) berjalan di environment dev/CI.
- [ ] Putuskan strategi SSR: tetap off dulu (disarankan) atau sekalian siapkan SSR Svelte.

### Fase 1 — Tooling Bun
- [ ] Install Bun di environment dev/CI.
- [ ] Ganti workflow command:
  - `bun install`
  - `bun run dev:vite` / `bun run build` / `bun run types:check` / `bun run check`
- [ ] Pertahankan script name yang sama agar `laravel dev`/docs tetap konsisten, tapi jalankan via Bun.
- [ ] Evaluasi `package-lock.json` vs `bun.lock` (pilih satu sumber lockfile, hapus yang tidak dipakai).
- [ ] Cek `vite-plus`/`vp` di Bun (script saat ini memanggil `vp` langsung).

Catatan: `laravel dev`/`composer` flow saat ini memakai npm scripts; pastikan script tetap bisa dipanggil. Jika butuh, ubah script internal ke `bunx`/`bun run` secara eksplisit.

### Fase 2 — Dependency & config Svelte
- [ ] Hapus dependency React:
  - `react`, `react-dom`, `@types/react`, `@types/react-dom`, `@vitejs/plugin-react`, `@inertiajs/react`
- [ ] Tambah dependency Svelte:
  - `svelte`
  - `@sveltejs/vite-plugin-svelte`
  - `@inertiajs/svelte` (versi kompatibel)
  - `svelte-check` (opsional tapi disarankan untuk typecheck)
- [ ] Update `vite.config.ts`:
  - ganti `react()` dengan `svelte()`
  - input tetap `resources/css/app.css` + entry JS/TS baru (`resources/js/app.ts`)
  - pastikan plugin `inertia()` tetap aktif
- [ ] Update `tsconfig.json` untuk Svelte (atau tambah `tsconfig` Svelte sesuai template resmi).
- [ ] Tambah `svelte.config.js` bila dibutuhkan oleh tooling/editor.

### Fase 3 — Entry app & root view
- [ ] Ubah `resources/js/app.tsx` menjadi `resources/js/app.ts`:

```ts
import '../css/app.css';
import { createInertiaApp } from '@inertiajs/svelte';
import { mount } from 'svelte';

void createInertiaApp({
  resolve: (name) => {
    const pages = import.meta.glob('./pages/**/*.svelte', { eager: true });
    return pages[`./pages/${name}.svelte`];
  },
  setup({ el, App, props }) {
    mount(App, { target: el!, props });
  },
  progress: { color: '#F53003' },
});
```

Catatan: sesuaikan dengan API versi `@inertiajs/svelte` yang dipakai (v2/v3 berbeda detail setup).

- [ ] Update `resources/views/app.html`:
  - hapus `{{viteReactRefresh}}`
  - ganti entry ke `resources/js/app.ts`
  - ganti pola resolve page ke `.svelte`

Contoh target:

```html
{{vite "resources/js/app.ts" (print "resources/js/pages/" .Component ".svelte")}}
```

### Fase 4 — Migrasi pages/components
- [ ] Konversi `resources/js/pages/**/*.tsx` ke `*.svelte`.
- [ ] Konversi helper React-only (`resources/js/welcome/terrain.tsx`) atau hapus jika dead code.
- [ ] Ganti pola React ke Svelte:
  - `export default function` -> `<script>` + markup
  - `useForm` dari `@inertiajs/react` -> `@inertiajs/svelte`
  - `<Link>`/`router`/`usePage` sesuai adapter Svelte
  - props Inertia via `export let ...` / `$props()` (tergantung versi Svelte)

### Fase 5 — Build, test, cleanup
- [ ] `bun run check` / `bun run types:check` (atau `svelte-check`) lulus.
- [ ] `bun run build` lulus dan manifest memuat page `.svelte`.
- [ ] `go test ./... -count=1` tetap lulus.
- [ ] Hapus file React lama (`*.tsx`, `viteReactRefresh`, deps React).
- [ ] Update docs (AGENTS, README, zaas-docs, panduan aplikasi) agar tidak menyebut React.

## Checklist Risiko / Gotcha

- **Vite Plus (`vp`)**: project ini memakai `vite-plus`/`vp`, bukan `vite` murni. Pastikan Bun bisa menjalankan binary `vp` dengan benar di local/CI.
- **Inertia version mismatch**: saat ini `@inertiajs/vite`/`@inertiajs/react` v3. Pastikan adapter Svelte yang dipilih cocok (jangan campur mayoritas API tanpa cek).
- **Manifest/page resolution**: setelah ganti ke `.svelte`, update `resources/views/app.html` dan pastikan build menghasilkan manifest untuk page baru.
- **SSR scripts**: `build:ssr`/`ssr` script masih pola Node/React. Jika SSR belum dipakai, nonaktifkan/dokumenkan jelas; jika dipakai, migrasi `ssr` entry ke Svelte.
- **`welcome/terrain.tsx`**: ada dependency React/VGPU; bukan kandidat konversi langsung trivial. Karena route Welcome sudah tidak dipakai, pertimbangkan hapus saat migrasi.
- **Lint/format tool**: saat ini `vp check/fmt`. Setelah pindah Svelte, pastikan rule mendukung `.svelte` atau tambahkan tool yang sesuai.
- **Lockfile policy**: jangan biarkan `package-lock.json` dan `bun.lock` keduanya aktif tanpa keputusan.

## Rekomendasi Keputusan

Untuk project ini (skeleton masih kecil, BE fokus Laravel for Go + Inertia): **migrasi sekarang feasible dan disarankan bila tim memang ingin Svelte**. 

Urutan aman:
1. buat branch/backup keputusan;
2. migrasi tooling ke Bun dulu;
3. migrasi 1 page pilot (`Auth/Login`) + `Dashboard`;
4. setelah pola stabil, konversi semua skeleton page;
5. bersihkan React deps/docs.

## Definisi Selesai (DoD) Migrasi

- Tidak ada dependency React di `package.json`.
- Semua page Inertia aktif berekstensi `.svelte` dan ter-render.
- `bun run build` lulus.
- `go test ./... -count=1` lulus.
- Dokumen project menyebut stack FE yang benar (Bun + Svelte + Inertia).
