---
name: sprint-pipeline
description: Jalankan pipeline development Suzuki Sales Platform. Gunakan saat diminta /plan, /execute, resume sprint, lanjut generate code, atau mulai sprint baru. Pipeline membaca HANDOFF.md untuk resume state, memilih task berikutnya dari tasks/, generate kode sesuai specs, validasi vs dokumen & tes, lalu commit per task.
---

# Sprint Pipeline

Pipeline untuk seluruh lifecycle proyek. Satu pipeline, dipakai semua sprint — tidak pernah dibangun ulang.

**Baca dulu (wajib):**
1. `HANDOFF.md` (root) — state sesi, resume dari sini.
2. `AGENTS.md` (root) — konteks proyek + hierarki dokumen.
3. `PIPELINE.md` (folder ini) — detail 6 stage.
4. `CHECKLIST.md` (folder ini) — checklist per stage.
5. `STATE.md` (folder ini) — aturan persist state.

**6 Stage:** RESUME → SELECT → CONTEXT → GENERATE → VALIDATE → COMMIT

Setiap stage punya exit criteria (lihat PIPELINE.md). Validasi wajib hijau sebelum commit. State wajib diupdate sebelum sesi berakhir.
