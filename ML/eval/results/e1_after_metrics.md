# Hasil preliminary `20261211-133252_e1_after`

Proporsi: k/n = persen [Wilson 95% CI].

## E1 ExplainPrediction (n = 30 output ok non-fallback)

| Metrik | Hasil |
|---|---|
| score_fidelity (string skor prompt muncul di output, koma/titik) | 29/30 = 96.7% [83.3–99.4] |
|   score_fidelity longgar (skor X.0 boleh ditulis X) | 29/30 = 96.7% [83.3–99.4] |
| baseline_disclosure recall (profil baseline) | 15/15 = 100.0% [79.6–100.0] |
| baseline_disclosure false positive (profil personal) | 1/15 = 6.7% [1.2–29.8] |
|   sensitivitas: recall tanpa kata 'awal' | 12/15 = 80.0% [54.8–93.0] |
|   sensitivitas: FP tanpa kata 'awal' | 0/15 = 0.0% [0.0–20.4] |
| format_compliance | 30/30 = 100.0% [88.6–100.0] |
| language_leak (istilah Inggris di output) | 0/30 = 0.0% [0.0–11.3] |
| imputed_study_shown (jam belajar hasil imputasi disebut di output; profil study NULL) | 0/4 = 0.0% [0.0–49.0] |

Pelanggaran format: {'bullet': 0, 'numbered_list': 0, 'table': 0, 'bold_heading_item': 0}

## Operasional

| | explain | chat | semua |
|---|---|---|---|
| n / ok / error / invalid | 30 / 30 / 0 / 0 | 0 / 0 / 0 / 0 | 30 / 30 / 0 / 0 |
| error rate | 0/30 = 0.0% [0.0–11.3] | N/A (n=0) | 0/30 = 0.0% [0.0–11.3] |
| fallback rate (dari ok) | 0/30 = 0.0% [0.0–11.3] | N/A (n=0) | 0/30 = 0.0% [0.0–11.3] |
| finish_reason=length (dari ok) | 0/30 = 0.0% [0.0–11.3] | N/A (n=0) | 0/30 = 0.0% [0.0–11.3] |
| item dengan retry | 0 | 0 | 0 |
| latency p50 / p95 (ms) | 951.5 / 1212.4 | None / None | 951.5 / 1212.4 |
| token total rata-rata | 1496.2 | None | 1496.2 |
| token reasoning rata-rata (n dilaporkan) | 121.7 (30) | None (0) | 121.7 (30) |

## Kata kunci & aturan (keterbatasan metode)

- baseline_disclosure: ['estimasi awal', 'acuan awal', 'baseline', 'awal'] (case-insensitive, batas kata; 'awal' juga cocok di luar konteks baseline, mis. 'di awal hari')
- language_leak: ['baseline estimate', 'personalized estimate'] (case-insensitive)
- format: baris diawali `-`/`*`/`•`, `1.`/`1)`, baris tabel `|...|`, pola `- **Judul**:`
- score_fidelity: angka skor 1 desimal dari prompt, ditulis dengan titik atau koma, sebagai angka utuh
