# E1 before/after: `20261211-131116_e1_before` → `20261211-133252_e1_after`

Uji: McNemar exact (berpasangan per item_id, dua sisi) dan Fisher exact (tidak berpasangan, dua sisi).

| Metrik | Before | After | pasangan diskordan (B saja / A saja) | p McNemar | p Fisher |
|---|---|---|---|---|---|
| baseline_disclosure false positive (profil personal) | 15/15 = 100.0% | 1/15 = 6.7% | 14 / 0 | 0.000122 | 0 |
|   FP tanpa kata 'awal' | 9/15 = 60.0% | 0/15 = 0.0% | 9 / 0 | 0.003906 | 0.0007 |
| baseline_disclosure recall (profil baseline) | 15/15 = 100.0% | 15/15 = 100.0% | 0 / 0 | 1 | 1 |
|   recall tanpa kata 'awal' | 10/15 = 66.7% | 12/15 = 80.0% | 2 / 4 | 0.6875 | 0.6817 |
| language_leak | 0/30 = 0.0% | 0/30 = 0.0% | 0 / 0 | 1 | 1 |
| imputed_study_shown (profil study NULL) | 3/4 = 75.0% | 0/4 = 0.0% | 3 / 0 | 0.25 | 0.1429 |
| score_fidelity (ketat) | 28/30 = 93.3% | 29/30 = 96.7% | 1 / 2 | 1 | 1 |
| score_fidelity (longgar) | 30/30 = 100.0% | 29/30 = 96.7% | 1 / 0 | 1 | 1 |
