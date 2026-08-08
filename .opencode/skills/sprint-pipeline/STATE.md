# STATE — Aturan Persist Sesi

State hidup di `HANDOFF.md` (root) + checkbox di `business/tasks/*.md`.

---

## 1. HANDOFF.md — Format Baku

Bagian yang wajib ada:

```markdown
# HANDOFF — Suzuki Sales Platform

> Update di akhir setiap sesi. Baca di awal setiap sesi.

## Status Saat Ini
- Sprint aktif: Sprint N
- Story aktif: <ID> — <title>
- Task aktif: <ID>-T<n> (in-progress)
- Blocked oleh: —

## Done (sprint ini)
- [x] CU-002-T1 ... (commit <hash>)

## In Progress
- [ ] <ID>-T<n> ... (alasan/langkah terakhir)

## Decision Log (append-only)
- <tanggal> — keputusan: <nilai>. Sumber: <dokumen/§>. Alasan: ...
- <tanggal> — ...

## Open Questions
- <pertanyaan yang menunggu user/bisnis>

## Next Steps
1. ...
```

## 2. Aturan Update

- **Akhir sesi WAJIB**: tick task selesai, update Done/In Progress/Decision Log/Next Steps.
- **Awal sesi WAJIB**: baca HANDOFF, resume dari In Progress / Next Steps.
- Decision log **append-only** — tidak pernah hapus/edit entri lama.
- Kalau kode menyimpang dari dokumen karena keputusan baru → tulis di decision log + update dokumen terkait.
- Blocker yang menunggu user → taruh di Open Questions, bukan diam.

## 3. Task Ticking

- Format checkbox di `business/tasks/*.md`: `- [ ] <ID>-T<n>.<m> sub-task`.
- Selesai → `- [x]` + (opsional) commit hash di catatan.
- Task diblokir → tulis `(blocked: <alasan>)` setelah sub-task.
- Jangan tick task yang belum VALIDATE hijau.

## 4. Git State

- Branch aktif direkam di HANDOFF.
- Commit per task; message Conventional dengan task ID: `feat(CU-002): ...`, `fix(SA-006): ...`, `chore(SHD-T6): ...`, `test(CU-013): ...`.
- Squash merge feature → sprint dilakukan pipeline; merge sprint → main lewat `/sprint-done`.
