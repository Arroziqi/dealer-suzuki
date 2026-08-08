# AGENTS.md — Konteks Proyek (dibaca otomatis tiap sesi)

## Ringkasan
Website penjualan mobil Suzuki — digital sales funnel (traffic → lead → sales follow-up). **Backend Go** (REST API) + **Frontend Astro/TypeScript** + PostgreSQL. Monorepo: `frontend/` + `backend/`.

## WAJIB baca sebelum kerja
1. `HANDOFF.md` (root) — state sesi, resume dari sini.
2. Pipeline skill: `.opencode/skills/sprint-pipeline/` (PIPELINE.md + CHECKLIST.md + STATE.md).

## Hierarki dokumen (source of truth)
```
business/            business_context · business_sot · prd · user_story · non_functional_req(Technical SOT) · engineering_constitution
specs/               api-contract.md · openapi.yaml · db-schema.md · migrations/ · frontend-spec.md · agent-handoff.md
business/tasks/      task breakdown + sprint-plan.md
```
Aturan hierarki: **kontrak API (`specs/`) > dokumen business**. Kalau beda → ikuti kontrak, tulis di decision log HANDOFF.

## Hard rules (ringkas — detail di engineering_constitution.md)
- LOC per source file < 200 (kecuali generated/migration/seed/config).
- Backend: feature-based + layered `internal/<feature>/{domain,application,repository,handler}`. Handler tipis + swagger annotation. Business logic hanya di domain/application.
- Frontend: feature-based `src/<area>/<feature>/`. **Wajib Axios + TanStack Query** (dilarang fetch untuk API state). Logic di hook, komponen hanya render. Zod per form. Atomic design + Storybook.
- API: envelope `{data,meta}` / `{error:{code,message,details}}`. Field persis `openapi.yaml`. Dilarang invent field.
- Validation: backend source of truth. `POST /leads` idempotent.
- Test wajib: backend `go test` (coverage domain/app ≥80%), frontend vitest + storybook, E2E playwright.
- Semua perubahan API wajib update `specs/api-contract.md` + `specs/openapi.yaml`.

## Git model
- `main` stabil · `sprint/N` per sprint · `feat/<STORY-ID>-<name>` per feature.
- Commit per task selesai: `feat(CU-002): ...` (Conventional + task ID).
- Squash merge feature → sprint (pipeline). Merge sprint → main lewat `/sprint-done`.

## Command
- `/plan` — tampilkan rencana generate berikutnya (tanpa menulis kode).
- `/execute` — generate + validate + commit per task.
- `/sprint-done` — tutup sprint (regression + merge + tag).

## Instruksi sesi
- Baca `HANDOFF.md` dulu, lanjut dari In Progress / Next Steps — jangan mulai ulang.
- Setiap selesai task: tick `business/tasks/*.md`, update HANDOFF.
- Jangan commit di luar task aktif. Jangan push (repo lokal).
