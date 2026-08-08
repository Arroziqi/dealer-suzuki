---
description: Tutup sprint aktif: full regression, merge sprint branch ke main, tag versi, update HANDOFF.
---

# Sprint Pipeline — SPRINT DONE

Tutup sprint aktif. **Wajib: semua task sprint sudah committed & validated.**

## 1. Pra-kondisi
- Baca `HANDOFF.md` — konfirmasi sprint aktif & semua task sprint sudah `[x]`.
- Cek: tidak ada task `[ ]` tersisa di scope sprint.
- Git: !`git branch --show-current && git status --short && git log --oneline -5`

## 2. Full regression (WAJIB)
1. `node scripts/check-consistency.mjs`
2. `go build ./...` · `go vet ./...` · `go test ./...` (coverage domain/application ≥80%)
3. `pnpm build` · `pnpm lint` · `pnpm test` · `pnpm storybook:build`
4. E2E critical journey sesuai sprint (`business/user_story.md` §13).

Gagal → perbaiki dulu (via `/execute` untuk task terkait). Jangan merge sebelum hijau.

## 3. Merge & tag
- Git checkout `main`.
- Merge `sprint/N` ke `main` (merge commit atau squash sesuai kebijakan).
- Tag versi: `git tag v0.N.0` (N = nomor sprint).
- Kembali ke `sprint/N+1` jika lanjut.

## 4. Update state
- `HANDOFF.md`: tandai sprint selesai (commit + tag), buka sprint berikutnya.
- `business/tasks/sprint-plan.md`: tandai sprint done.

## 5. Laporan
```
## SPRINT N selesai
- Merge: <hash> → main · Tag: v0.N.0
- Regression: go ✓ · pnpm ✓ · consistency ✓
- Next sprint: Sprint N+1 (jalankan /plan)
```
