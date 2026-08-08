# HANDOFF — Suzuki Sales Platform

> Update di akhir setiap sesi. Baca di awal setiap sesi. Format baku: `.opencode/skills/sprint-pipeline/STATE.md`.

## Status Saat Ini
- Sprint aktif: **Fase 1 — Skeleton + Foundation** (sebelum Sprint 1)
- Story aktif: —
- Task aktif: Fase 1 build (backend scaffold, platform, feature foundations, frontend scaffold)
- Blocked oleh: —

## Done
- [x] Fase 0 — pipeline infra (skill, commands, AGENTS.md, HANDOFF, checker) — commit awal
- [x] Semua dokumen bisnis + teknis: business/ · specs/ · tasks/ (sebelum pipeline)

## In Progress
- [ ] Fase 1 — backend skeleton + platform + feature foundations
- [ ] Fase 1 — frontend skeleton + shared layer
- [ ] Fase 1 — verifikasi + commit per task

## Decision Log (append-only)
- 2026-08-08 — Stack: Go (backend) + Astro/TS (frontend) + PostgreSQL. Sumber: Technical SOT.
- 2026-08-08 — HTTP client: Axios; server state: TanStack Query. Sumber: Technical SOT §8.
- 2026-08-08 — Analytics: Plausible. Sumber: Technical SOT §8/§61.
- 2026-08-08 — Formula simulasi: placeholder flat rate. Sumber: Technical SOT §35.
- 2026-08-08 — Email lead form: optional. Sumber: PRD §18.
- 2026-08-08 — Deployment: VPS + Docker. Sumber: Technical SOT §47.
- 2026-08-08 — API docs: Swaggo (code-first). Sumber: Engineering Constitution §3.
- 2026-08-08 — Logging: log/slog. Sumber: Engineering Constitution §3.
- 2026-08-08 — Global store: Zustand (hanya >3 halaman/>3 level). Sumber: Constitution §4.
- 2026-08-08 — Promo: kolom status {DRAFT,PUBLISHED,UNPUBLISHED}; state SCHEDULED/ACTIVE/EXPIRED dihitung domain. Sumber: db-schema.md.
- 2026-08-08 — Pipeline: 6 stage RESUME→SELECT→CONTEXT→GENERATE→VALIDATE→COMMIT; auto-commit per task; branch sprint/N + feat/ID; merge sprint→main via /sprint-done. Lokal dulu, tanpa push.

## Open Questions
- (kosong)

## Next Steps
1. Fase 1: backend skeleton (`go.mod`, `cmd/api`, `internal/platform`).
2. Fase 1: feature foundations (auth, car/variant/stock, promo/voucher, lead, simulation).
3. Fase 1: migrations verbatim + sqlc + seed + Docker + Makefile.
4. Fase 1: frontend scaffold + shared layer + types.
5. Verifikasi (go build/test, pnpm build/test, consistency) → commit per task.
6. Sprint 1: `/plan` → `/execute` untuk customer stories.
