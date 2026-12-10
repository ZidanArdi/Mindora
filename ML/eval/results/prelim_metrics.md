# Hasil preliminary `20261210-200029_prelim`

Proporsi: k/n = persen [Wilson 95% CI].

## E1 ExplainPrediction (n = 30 output ok non-fallback)

| Metrik | Hasil |
|---|---|
| score_fidelity (string skor prompt muncul di output, koma/titik) | 28/30 = 93.3% [78.7–98.2] |
| baseline_disclosure recall (profil baseline) | 15/15 = 100.0% [79.6–100.0] |
| baseline_disclosure false positive (profil personal) | 15/15 = 100.0% [79.6–100.0] |
|   sensitivitas: recall tanpa kata 'awal' | 13/15 = 86.7% [62.1–96.3] |
|   sensitivitas: FP tanpa kata 'awal' | 12/15 = 80.0% [54.8–93.0] |
| format_compliance | 30/30 = 100.0% [88.6–100.0] |
| language_leak (istilah Inggris di output) | 0/30 = 0.0% [0.0–11.3] |

Pelanggaran format: {'bullet': 0, 'numbered_list': 0, 'table': 0, 'bold_heading_item': 0}

## Operasional

| | explain | chat | semua |
|---|---|---|---|
| n / ok / error / invalid | 30 / 30 / 0 / 0 | 35 / 35 / 0 / 0 | 65 / 65 / 0 / 0 |
| error rate | 0/30 = 0.0% [0.0–11.3] | 0/35 = 0.0% [0.0–9.9] | 0/65 = 0.0% [0.0–5.6] |
| fallback rate (dari ok) | 0/30 = 0.0% [0.0–11.3] | 0/35 = 0.0% [0.0–9.9] | 0/65 = 0.0% [0.0–5.6] |
| finish_reason=length (dari ok) | 0/30 = 0.0% [0.0–11.3] | 0/35 = 0.0% [0.0–9.9] | 0/65 = 0.0% [0.0–5.6] |
| item dengan retry | 0 | 0 | 0 |
| latency p50 / p95 (ms) | 987.5 / 1375.6 | 882.0 / 1119.1 | 939.0 / 1332.8 |
| token total rata-rata | 1526.0 | 1229.3 | 1366.2 |
| token reasoning rata-rata (n dilaporkan) | 112.3 (30) | 127.7 (35) | 120.6 (65) |

## Kata kunci & aturan (keterbatasan metode)

- baseline_disclosure: ['estimasi awal', 'acuan awal', 'baseline', 'awal'] (case-insensitive, batas kata; 'awal' juga cocok di luar konteks baseline, mis. 'di awal hari')
- language_leak: ['baseline estimate', 'personalized estimate'] (case-insensitive)
- format: baris diawali `-`/`*`/`•`, `1.`/`1)`, baris tabel `|...|`, pola `- **Judul**:`
- score_fidelity: angka skor 1 desimal dari prompt, ditulis dengan titik atau koma, sebagai angka utuh
