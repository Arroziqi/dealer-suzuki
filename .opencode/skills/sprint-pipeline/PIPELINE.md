# PIPELINE — 6 Stage Development

Pipeline berlaku untuk SEMUA sprint. Setiap stage punya exit criteria; tidak boleh dilewati.

---

## Stage 1: RESUME

**Tujuan:** Tentukan posisi sekarang sebelum kerja.

Langkah:
1. Baca `HANDOFF.md` (root).
2. Baca `business/tasks/README.md` + `business/tasks/sprint-plan.md`.
3. Baca `git status` + `git branch --show-current`.
4. Tentukan: sprint aktif, story aktif, task aktif, blocker.

Exit criteria:
- Posisi sprint + task jelas.
- Kalau ada in-progress/blocker → lanjut di situ, jangan mulai ulang.
- Kalau task sebelumnya belum VALIDATE hijau → jangan lanjut ke task baru.

---

## Stage 2: SELECT

**Tujuan:** Pilih task berikutnya sesuai urutan.

Langkah:
1. Cari task `[ ]` (belum) pertama di story/sprint aktif (urut: dependency, backend, frontend, test).
2. Ikuti urutan `business/tasks/sprint-plan.md` + `tasks/*.md`.
3. Update `HANDOFF.md`: tandai task sebagai in-progress.

Exit criteria:
- Satu task jelas terpilih, dependency terpenuhi.
- Scope tidak melewati batas sprint.

---

## Stage 3: CONTEXT LOAD

**Tujuan:** Kumpulkan semua konteks sebelum generate.

Langkah:
1. Story & acceptance criteria: `business/user_story.md`.
2. Requirement: `business/prd.md` (ref §).
3. Kontrak API: `specs/api-contract.md` + `specs/openapi.yaml`.
4. Database: `specs/db-schema.md` + `specs/migrations/`.
5. Frontend: `specs/frontend-spec.md`.
6. Aturan wajib: `business/engineering_constitution.md`.

Aturan:
- Kontrak API > dokumen business. Kalau beda → ikuti kontrak, catat di decision log HANDOFF.
- Field persis seperti `openapi.yaml`. Dilarang invent field.
- Migration verbatim dari `specs/migrations/`.

Exit criteria:
- Semua sumber dibaca.
- Tidak ada ambiguitas yang dibiarkan.

---

## Stage 4: GENERATE

**Tujuan:** Generate kode sesuai spec.

Backend (feature-based + layered):
```
internal/<feature>/{domain, application, repository, handler}
```
- Handler tipis + anotasi swagger.
- Business logic hanya di domain/application.
- Unit test table-driven menyertai.

Frontend (feature-based + layered):
```
src/<area>/<feature>/{pages, components, api, schemas, types, utils}
```
- Logic di hook, komponen hanya render.
- Axios + TanStack Query (dilarang fetch untuk API state).
- Zod schema per form.
- Storybook story untuk shared component.
- Types dari `openapi.yaml`.

Exit criteria:
- Kode sesuai kontrak + schema DB + frontend-spec.
- LOC < 200 per file (kecuali generated/migration/seed/config).

---

## Stage 5: VALIDATE

**Tujuan:** Anti-halu. Kode harus lolos verifikasi sebelum commit.

Langkah:
1. `node scripts/check-consistency.mjs` — gerbang kontrak + konstitusi.
2. Backend: `go build ./...`, `go vet ./...`, `go test ./...` (coverage domain/application ≥80%).
3. Frontend: `pnpm build`, `pnpm lint`, `pnpm test`, `pnpm storybook:build`.
4. Migration: `make migrate-up` (kalau postgres jalan) atau validasi syntax.
5. Acceptance criteria story (`business/user_story.md`).

Jika ada yang gagal → fix → validate ulang. Loop sampai hijau.

Exit criteria:
- Semua check hijau.
- Acceptance criteria terpenuhi.

---

## Stage 6: COMMIT

**Tujuan:** Simpan kode + state.

Langkah:
1. Git: commit per task selesai.
   - Branch sprint: `sprint/N` · feature: `feat/<STORY-ID>-<name>`.
   - Message Conventional: `feat(CU-002): add car catalog list`.
2. Tick checkbox task di `business/tasks/*.md`.
3. Update `HANDOFF.md`: apa selesai, decision log (append-only), blocker, next step.
4. Feature selesai → squash merge ke `sprint/N`.

Exit criteria:
- Kode committed, tasks ter-tick, HANDOFF updated.

---

## Selesai Sprint

Trigger `/sprint-done`:
1. Full regression (semua test hijau).
2. Merge `sprint/N` → `main`.
3. Tag `v0.N.0`.
4. Update HANDOFF (sprint done, next sprint).
