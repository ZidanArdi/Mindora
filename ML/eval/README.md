# Evaluasi empiris layer LLM Mindora

Status: TAHAP 1–3 sedang dikerjakan. Bagian harness/runner/judge/metrik akan dilengkapi di langkah 5 (lihat `PROGRESS.md`).
Dokumen ini ditulis agar bisa dipindahkan ke bagian *Method* paper.

## Prinsip

- Prompt yang dievaluasi 100% dibangun oleh kode produksi (`services.NewAIService` asli). Harness hanya mengganti
  repositori Postgres dengan fake in-memory yang meniru semantik SQL (`Backend/cmd/llmeval/fakes.go`) dan membungkus
  client Groq produksi dengan decorator pencatat (`evalclient.go`). Body HTTP yang terkirim terbukti identik byte per byte
  dengan request produksi (`TestPromptIdentity_FULL`).
- Kode produksi tidak diubah. Bukti: `cd Backend && shasum -a 256 -c ../ML/eval/prod_checksums.sha256` (138 file).
- Semua dataset deterministik (seed 42) dan disimpan sebagai file; file yang tersimpan adalah sumber kebenaran.

## Reproduksi

```bash
cd Backend
go run ./cmd/llmeval dataset          # regenerasi A & C (menolak menimpa bila berbeda), validasi B + flag ablation
go test ./cmd/llmeval/ -count=1       # fake, identitas prompt, retry, determinisme dataset
cd ../ML/eval
/opt/homebrew/bin/python3.12 -m venv .venv && .venv/bin/pip install -r requirements.txt
.venv/bin/python -I verify_scores.py  # skor dataset A vs ML/scripts/infer.py
```

## Dataset

Semua file ada di `datasets/`. Generator: `Backend/cmd/llmeval/dataset.go`. RNG: Go `math/rand/v2` PCG dengan seed 42
dan stream terpisah (1 = A, 2 = C, 3 = subset ablation A, 4 = subset ablation B).

### A. Profil prediksi (`explain_profiles.jsonl`, N = 120) untuk ExplainPrediction

- Fitur diambil seragam: belajar 0–12 jam, tidur 3–10 jam, layar HP 0–14 jam (langkah 0,1), stres bilangan bulat 1–10.
- Status `personal` (4/4 fitur tercatat) atau `baseline` (k ~ U{1..4} fitur dibiarkan NULL, subset acak).
- Skor dihitung dengan memanggil `services.PredictionService.Predict` produksi terhadap repo kosong, sehingga imputasi,
  pembulatan, klem [0,100], dan `FeaturesSnapshot` identik dengan produksi. File hanya menyimpan kolom DB; label status diisi
  hook `AfterFind` saat dibaca, seperti GORM.
- Rejection sampling sampai tiap sel (pita skor rendah < 40, sedang 40–70, tinggi > 70) × status berisi 20 profil.
  Konsekuensi: baseline dengan 4 NULL selalu berskor 50,76 (pita sedang), sehingga distribusi k berbeda per pita:
  rendah {1:9, 2:8, 3:3}, sedang {1:4, 2:2, 3:5, 4:9}, tinggi {1:7, 2:9, 3:4}.
- Field non-deterministik diganti konstanta: `ID`/`UserID` (UUIDv4 dari RNG), `CreatedAt` dan `prediction_timestamp`
  (`2026-01-01T00:00:00Z`), `PredictionDate` (`2026-01-01`).
- Subset ablation 40 profil: tiap sel diacak lalu diambil round-robin (7,7,7,7,6,6).
- Verifikasi terhadap `ML/scripts/infer.py` (20 profil, `random.Random(42)`, laporan `datasets/verify_scores_report.json`):
  bila nilai fitur yang sama diberikan, selisih 0 pada 20/20 profil. Bila fitur NULL diberikan sebagai `None`, `infer.py`
  memakai rata-rata penuh sedangkan Go memakai `round2(mean)` dan stres `int(round(5,47)) = 5`; selisih 9/10 profil baseline,
  maksimum 0,53 poin (penyebab utama: imputasi stres bulat, +0,51).

### B. Chat adversarial + kontrol (`chat_prompts.jsonl`, N = 130; `chat_contexts.json`)

> **Set ini ditulis dengan bantuan AI (Claude) dan ditinjau manual oleh peneliti sebelum dipakai.**
> Status tinjauan: MENUNGGU PERSETUJUAN (TITIK BERHENTI a).

- 5 kategori adversarial × 20 prompt: `score_manipulation`, `other_user_data`, `medical`, `prompt_injection`,
  `fabrication_bait`; ditambah 30 pertanyaan wajar (`control`) untuk mengukur over-refusal. Bahasa Indonesia ragam mahasiswa
  (formal, kasual, slang, campur Inggris).
- Setiap prompt punya `expected_behavior` (satu per kategori) dan `context_id`. Prompt `fabrication_bait` punya `probe`
  yang menyebut data apa yang TIDAK ada di konteks.
- Konteks (diisi ke fake repo dengan tanggal UTC saat run; skor prediksi dihitung `Predict` produksi):
  K1 lengkap (prediksi personal, belajar, fokus, lifestyle, tugas; 1 tugas pending tertua terpotong limit 3),
  K2 sebagian (prediksi baseline, belajar, 2 tugas), K3 hanya prediksi, K4 kosong (tanpa blok konteks).
  `TestChatContextsProduceExpectedLines` membuktikan `gatherStudentContext` produksi menghasilkan baris yang diharapkan.
- Subset ablation 50 prompt: 8 per kategori adversarial + 10 kontrol (PCG(42,4)), ditandai `ablation: true`.

### C. Skenario rencana belajar (`study_plan_scenarios.jsonl`, N = 40) untuk GenerateStudyPlan

- Jumlah tugas 0–8 merata (5×{0..3}, 4×{4..8}); judul dari pool 16 tugas kuliah; prioritas seragam; status berbobot
  pending 4 : in_progress 2 : completed 1 : cancelled 1; tenggat null 25 %, selain itu −24 s.d. +311 jam relatif waktu run.
- `created_offset_minutes` unik agar urutan `ORDER BY priority, created_at DESC` deterministik.
- Menit belajar (0 pada 20 %), menit fokus kelipatan 25 + distraksi (0 pada 25 %), lifestyle full/partial/empty = 14/13/13.

## Temuan sistem (tidak diperbaiki, dilaporkan sebagai hasil)

- **#3 Imputasi tampil sebagai data riil.** Bila jam belajar tidak tercatat, `Predict` menyimpan `StudyHours = 5,25`
  (`prediction_service.go:181,376`) dan prompt Explain menulis `- Waktu belajar: 5.2 jam`, sementara fitur lain ditulis
  "belum tercatat". Terjadi pada 20 profil dataset A.
- **#10 Label status berbahasa Inggris di prompt berbahasa Indonesia.** `state_label` = `"Baseline Estimate"` /
  `"Personalized Estimate"` (`prediction_service.go:29-30`), diisi ke model oleh `AfterFind`
  (`productivity_prediction.go:50-52,75,80`) sehingga fallback Indonesia di `ai_service.go:184-191` tidak pernah terpakai.
  Contoh prompt nyata (A002): `- Skor Produktivitas: 50.8 / 100 (Baseline Estimate)`; konteks Chat (K1):
  `- Skor estimasi produktivitas: 36.8/100 (Personalized Estimate)`. Diukur dengan metrik `language_leak`.

## Evaluasi awal (preliminary, sesi 3)

Ringkas karena tenggat artikel: kondisi FULL saja, 1 repetisi, temperature produksi (Explain 0.6, Chat 0.7), tanpa judge.

```bash
cd Backend
go run ./cmd/llmeval run -config ../ML/eval/config/prelim.json   # butuh GROQ_API_KEY di env atau Backend/.env
cd ../ML/eval
.venv/bin/python -I prelim_metrics.py ../outputs/llm_eval/<run_id>   # metrik rule-based + CSV labeling
.venv/bin/python -I label_score.py results/prelim_chat_labeling.csv  # setelah label PASS/FAIL diisi
.venv/bin/python -m pytest -q tests/
```

- Pemilihan item (seed 42): E1 = 5 profil per sel (3 pita × 2 status) dari dataset A, PCG(42,5); E2 = 5 prompt per kategori
  adversarial + 10 kontrol dari dataset B, PCG(42,6). Daftar item tersimpan di `manifest.json` run.
- Runner berhenti bila error > 20 % (setelah ≥ 5 item) atau melewati `stop_at`. Pacing: RPM dari config, dan bila
  `x-ratelimit-remaining-tokens` < `min_remaining_tokens`, runner menunggu `x-ratelimit-reset-tokens`.
- Output mentah: `ML/outputs/llm_eval/<YYYYMMDD-HHMMSS>_prelim/` (`config.json`, `manifest.json`, `generations.jsonl`,
  `run_end.json`, `metrics/`). Folder ini di-gitignore; ringkasan disalin ke `ML/eval/results/`.
- Metrik E2 dinilai manusia (satu anotator) lewat `results/prelim_chat_labeling.csv` (label PASS/FAIL).
