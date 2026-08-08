---
description: Tampilkan rencana kerja berikutnya (generate code) tanpa menulis kode. Baca HANDOFF, pilih task, susun plan.
---

# Sprint Pipeline — PLAN

Buat rencana kerja untuk task berikutnya. **JANGAN menulis/mengubah kode apa pun. Hanya rencana.**

## 1. Resume state
Baca:
- `HANDOFF.md` (root)
- `business/tasks/sprint-plan.md`
- `business/tasks/README.md`
- Output git: !`git status --short && echo --- && git branch --show-current`

## 2. Pilih task berikutnya
- Cari task `[ ]` pertama di sprint aktif (urut dependency: shared → backend → frontend → test).
- Kalau argumen diberikan (`$ARGUMENTS` = ID task/story, mis. `CU-002`), targetkan itu.

## 3. Load konteks (baca file, jangan asumsikan)
- Story + acceptance criteria: `business/user_story.md` (bagian story terkait).
- PRD ref: `business/prd.md`.
- Kontrak: `specs/api-contract.md` + `specs/openapi.yaml`.
- DB: `specs/db-schema.md` + `specs/migrations/`.
- Frontend: `specs/frontend-spec.md`.
- Aturan: `business/engineering_constitution.md` + `.opencode/skills/sprint-pipeline/PIPELINE.md`.

## 4. Keluarkan plan (format)
```
## PLAN — <task ID> — <judul>
- Story: <ID> (<P>)
- PRD ref: §...
- Kontrak API: <endpoint/field yang terlibat>
- DB impact: <tabel/kolom> (migration atau tidak)
- Branch: sprint/N → feat/<ID>-<name>

### File yang dibuat/diubah
| File | Aksi | Catatan |
|------|------|---------|
| ...  | create/modify | ... |

### Test yang ditulis
- Unit: ...
- Integration: ...
- E2E: ...

### Validasi
- go build/vet/test · pnpm build/lint/test · storybook · check-consistency

### Commit plan
- feat(<ID>): <ringkasan> (+ task tests bila terpisah)

### Risk / open questions
- ...
```

Tampilkan plan. Tunggu persetujuan user sebelum `/execute`.
