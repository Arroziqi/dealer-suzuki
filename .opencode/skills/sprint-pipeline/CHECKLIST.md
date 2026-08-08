# CHECKLIST — Per Stage

## Stage 1 RESUME
- [ ] HANDOFF.md dibaca
- [ ] Sprint + task aktif jelas
- [ ] Task sebelumnya VALIDATE hijau

## Stage 2 SELECT
- [ ] Task berikutnya sesuai urutan sprint-plan
- [ ] Dependency terpenuhi
- [ ] HANDOFF diupdate (in-progress)

## Stage 3 CONTEXT LOAD
- [ ] User story + acceptance criteria
- [ ] PRD ref
- [ ] api-contract.md + openapi.yaml
- [ ] db-schema.md + migrations
- [ ] frontend-spec.md (jika frontend)
- [ ] engineering_constitution.md

## Stage 4 GENERATE
- [ ] Struktur feature-based + layered
- [ ] Handler tipis + swagger annotation
- [ ] Logic di hook / use case (bukan UI/handler)
- [ ] Field sesuai openapi.yaml
- [ ] Migration verbatim dari specs
- [ ] LOC < 200

## Stage 5 VALIDATE
- [ ] `node scripts/check-consistency.mjs` hijau
- [ ] `go build` + `go vet` + `go test` hijau (coverage ≥80% domain/app)
- [ ] `pnpm build` + lint + test + storybook hijau
- [ ] Acceptance criteria story terpenuhi
- [ ] Tidak ada bug critical/high

## Stage 6 COMMIT
- [ ] Commit per task (conventional, ada task ID)
- [ ] Branch benar (sprint/N, feat/...)
- [ ] Task checkbox di-tick
- [ ] HANDOFF diupdate + decision log
- [ ] Feature selesai → squash merge ke sprint/N

## Acceptance criteria (umum, dari user_story §8)
- [ ] Happy path + validation + error + empty + loading state
- [ ] Responsive (mobile/tablet/desktop)
- [ ] Auth/authorization sesuai role
- [ ] Unit/integration/E2E sesuai criticality
