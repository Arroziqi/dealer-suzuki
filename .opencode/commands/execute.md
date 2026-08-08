---
description: Eksekusi rencana yang sudah disetujui: generate kode, validasi vs dokumen & tes, commit per task, update state. Argumen opsional: ID task/story (mis. CU-002) atau "all" untuk seluruh sprint scope.
---

# Sprint Pipeline — EXECUTE

Eksekusi task sesuai plan yang sudah disetujui. **Hanya jalankan setelah user konfirmasi.**

Argumen: `$ARGUMENTS` (opsional) = ID task/story target, atau `all`.

## 1. Prasyarat
- Baca `HANDOFF.md` + `.opencode/skills/sprint-pipeline/PIPELINE.md` + `CHECKLIST.md`.
- Kalau argumen kosong → resume dari in-progress HANDOFF.
- Kalau argumen `all` → eksekusi seluruh task `[ ]` di sprint aktif secara berurutan.

## 2. Git branch (Stage RESUME/SELECT)
- Pastikan branch `sprint/N` ada (buat dari `main` bila belum).
- Untuk story baru: buat branch `feat/<ID>-<name>` dari `sprint/N`.
- Git: !`git branch --show-current && git status --short`

## 3. Generate (Stage GENERATE)
Ikuti `PIPELINE.md` Stage 4:
- Backend: `internal/<feature>/{domain,application,repository,handler}` + unit test + swagger annotation.
- Frontend: `src/<area>/<feature>/` + hooks/components/pages + zod + storybook + vitest.
- Migration: verbatim dari `specs/migrations/`. Field persis `openapi.yaml`.

## 4. Validate (Stage VALIDATE) — WAJIB
1. `node scripts/check-consistency.mjs`
2. Backend: `go build ./...` · `go vet ./...` · `go test ./...`
3. Frontend (jika ada perubahan): `pnpm build` · `pnpm lint` · `pnpm test` · `pnpm storybook:build`
4. Acceptance criteria story (`business/user_story.md`).
Gagal → fix → ulangi sampai hijau. JANGAN commit sebelum hijau.

## 5. Commit (Stage COMMIT)
- `git add` file relevan → commit per task:
  - Message Conventional dengan task ID: `feat(<ID>): ...` / `test(<ID>): ...`.
  - Jangan commit file luar scope task.
- Feature selesai → squash merge `feat/<ID>-...` → `sprint/N`.

## 6. Update state
- Tick checkbox di `business/tasks/*.md`.
- Update `HANDOFF.md`: Done (dengan commit hash), In Progress, Decision Log, Next Steps.

## 7. Laporan akhir
```
## EXECUTE selesai
- Task: <ID> — commit <hash>
- Validasi: go ✓ · pnpm ✓ · consistency ✓ · acceptance ✓
- Branch: <nama>
- Next: <task berikutnya>
```
