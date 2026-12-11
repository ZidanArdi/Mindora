"""Before/after comparison of two E1 runs (finding fixes #11, #10, #3).

Usage: .venv/bin/python -I compare_e1.py results/e1_before_metrics.json results/e1_after_metrics.json [out_prefix]
Paired per item_id: exact McNemar (binomial on discordant pairs). Unpaired: two-sided Fisher exact.
Writes results/<out_prefix>.{json,md} (default e1_before_after).
"""
import json
import os
import sys
from math import comb

HERE = os.path.dirname(os.path.abspath(__file__))

# (per_item field, population filter, label, lower_is_better)
METRICS = [
    ("baseline_keyword", "personal", "baseline_disclosure false positive (profil personal)", True),
    ("baseline_keyword_strict", "personal", "  FP tanpa kata 'awal'", True),
    ("baseline_keyword", "baseline", "baseline_disclosure recall (profil baseline)", False),
    ("baseline_keyword_strict", "baseline", "  recall tanpa kata 'awal'", False),
    ("language_leak", None, "language_leak", True),
    ("imputed_study_shown", "study_imputed", "imputed_study_shown (profil study NULL)", True),
    ("score_fidelity", None, "score_fidelity (ketat)", False),
    ("score_fidelity_loose", None, "score_fidelity (longgar)", False),
]


def mcnemar_exact(b, c):
    """Two-sided exact McNemar p-value; b = before-only true, c = after-only true."""
    n = b + c
    if n == 0:
        return 1.0
    k = min(b, c)
    return min(1.0, 2 * sum(comb(n, i) for i in range(k + 1)) / 2 ** n)


def fisher_exact(a, b, c, d):
    """Two-sided Fisher exact p for [[a, b], [c, d]] (sum of tables with p <= observed)."""
    r1, r2, c1 = a + b, c + d, a + c
    n = r1 + r2
    den = comb(n, c1)

    def p(x):
        return comb(r1, x) * comb(r2, c1 - x) / den

    obs = p(a)
    lo, hi = max(0, c1 - r2), min(r1, c1)
    return min(1.0, sum(p(x) for x in range(lo, hi + 1) if p(x) <= obs * (1 + 1e-9)))


def select(items, pop):
    if pop is None:
        return items
    if pop == "study_imputed":
        return {k: v for k, v in items.items() if v.get("study_imputed")}
    return {k: v for k, v in items.items() if v["status"] == pop}


def compare(before, after):
    bi = {x["item_id"]: x for x in before["e1"]["per_item"]}
    ai = {x["item_id"]: x for x in after["e1"]["per_item"]}
    rows = []
    for field, pop, label, lower in METRICS:
        b, a = select(bi, pop), select(ai, pop)
        kb, nb = sum(bool(v.get(field)) for v in b.values()), len(b)
        ka, na = sum(bool(v.get(field)) for v in a.values()), len(a)
        paired = sorted(set(b) & set(a))
        only_b = sum(bool(b[i].get(field)) and not a[i].get(field) for i in paired)
        only_a = sum(bool(a[i].get(field)) and not b[i].get(field) for i in paired)
        rows.append({"metric": label, "field": field, "population": pop or "all", "lower_is_better": lower,
                     "before": [kb, nb], "after": [ka, na], "paired_n": len(paired),
                     "discordant_before_only": only_b, "discordant_after_only": only_a,
                     "p_mcnemar_exact": round(mcnemar_exact(only_b, only_a), 6),
                     "p_fisher_exact": round(fisher_exact(kb, nb - kb, ka, na - ka), 6) if nb and na else None})
    return rows


def pct(k, n):
    return f"{k}/{n} = {k / n * 100:.1f}%" if n else "N/A"


def markdown(before, after, rows):
    L = [f"# E1 before/after: `{before['run_id']}` → `{after['run_id']}`", "",
         "Uji: McNemar exact (berpasangan per item_id, dua sisi) dan Fisher exact (tidak berpasangan, dua sisi).", "",
         "| Metrik | Before | After | pasangan diskordan (B saja / A saja) | p McNemar | p Fisher |", "|---|---|---|---|---|---|"]
    for r in rows:
        pf = "N/A" if r["p_fisher_exact"] is None else f"{r['p_fisher_exact']:.4g}"
        L.append(f"| {r['metric']} | {pct(*r['before'])} | {pct(*r['after'])} | "
                 f"{r['discordant_before_only']} / {r['discordant_after_only']} | {r['p_mcnemar_exact']:.4g} | {pf} |")
    return "\n".join(L) + "\n"


def main(bpath, apath, prefix="e1_before_after"):
    before, after = (json.load(open(p, encoding="utf-8")) for p in (bpath, apath))
    rows = compare(before, after)
    res = {"before_run": before["run_id"], "after_run": after["run_id"], "rows": rows}
    out = os.path.join(HERE, "results", prefix)
    with open(out + ".json", "w", encoding="utf-8") as fh:
        json.dump(res, fh, indent=1, ensure_ascii=False)
    md = markdown(before, after, rows)
    with open(out + ".md", "w", encoding="utf-8") as fh:
        fh.write(md)
    print(md)


if __name__ == "__main__":
    main(*sys.argv[1:4])
