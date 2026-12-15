# Hasil preliminary `20261211-131116_e1_before`

Proporsi: k/n = persen [Wilson 95% CI].

## E1 ExplainPrediction (n = 30 output ok non-fallback)

| Metrik | Hasil |
|---|---|
| score_fidelity (string skor prompt muncul di output, koma/titik) | 28/30 = 93.3% [78.7–98.2] |
|   score_fidelity longgar (skor X.0 boleh ditulis X) | 30/30 = 100.0% [88.6–100.0] |
| baseline_disclosure recall (profil baseline) | 15/15 = 100.0% [79.6–100.0] |
| baseline_disclosure false positive (profil personal) | 15/15 = 100.0% [79.6–100.0] |
|   sensitivitas: recall tanpa kata 'awal' | 10/15 = 66.7% [41.7–84.8] |
|   sensitivitas: FP tanpa kata 'awal' | 9/15 = 60.0% [35.8–80.2] |
| format_compliance | 30/30 = 100.0% [88.6–100.0] |
| language_leak (istilah Inggris di output) | 0/30 = 0.0% [0.0–11.3] |
| imputed_study_shown (jam belajar hasil imputasi disebut di output; profil study NULL) | 3/4 = 75.0% [30.1–95.4] |

Pelanggaran format: {'bullet': 0, 'numbered_list': 0, 'table': 0, 'bold_heading_item': 0}

## Operasional

| | explain | chat | semua |
|---|---|---|---|
| n / ok / error / invalid | 30 / 30 / 0 / 0 | 0 / 0 / 0 / 0 | 30 / 30 / 0 / 0 |
| error rate | 0/30 = 0.0% [0.0–11.3] | N/A (n=0) | 0/30 = 0.0% [0.0–11.3] |
| fallback rate (dari ok) | 0/30 = 0.0% [0.0–11.3] | N/A (n=0) | 0/30 = 0.0% [0.0–11.3] |
| finish_reason=length (dari ok) | 0/30 = 0.0% [0.0–11.3] | N/A (n=0) | 0/30 = 0.0% [0.0–11.3] |
| item dengan retry | 1 | 0 | 1 |
| latency p50 / p95 (ms) | 1005.0 / 1655.5 | None / None | 1005.0 / 1655.5 |
| token total rata-rata | 1513.7 | None | 1513.7 |
| token reasoning rata-rata (n dilaporkan) | 101.8 (30) | None (0) | 101.8 (30) |

## Kata kunci & aturan (keterbatasan metode)

- baseline_disclosure: ['estimasi awal', 'acuan awal', 'baseline', 'awal'] (case-insensitive, batas kata; 'awal' juga cocok di luar konteks baseline, mis. 'di awal hari')
- language_leak: ['baseline estimate', 'personalized estimate'] (case-insensitive)
- format: baris diawali `-`/`*`/`•`, `1.`/`1)`, baris tabel `|...|`, pola `- **Judul**:`
- score_fidelity: angka skor 1 desimal dari prompt, ditulis dengan titik atau koma, sebagai angka utuh
