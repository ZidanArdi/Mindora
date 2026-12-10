"""Verify dataset A scores (Go production Predict) against ML/scripts/infer.py.

Usage: .venv/bin/python -I verify_scores.py
Writes datasets/verify_scores_report.json. Two comparisons on 20 profiles sampled with random.Random(42):
  1. supplied: infer.predict() gets the *_supplied values from the Go snapshot (already imputed by Go).
     Expected identical; any difference is classified (half-even vs half-away rounding).
  2. none (baseline profiles only): infer.predict() gets None for unrecorded features, so it imputes the
     full-precision mean. Differences are attributed per feature: round2 imputation (study/sleep/phone)
     and integer stress imputation (int(round(5.4698)) = 5).
Exits 1 only if a 'supplied' difference exceeds 0.01 (more than a rounding tie = real mismatch).
"""
import json
import math
import os
import random
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "..", "scripts"))
import infer  # noqa: E402  (ML/scripts/infer.py)

FEATS = ["study_hours", "sleep_hours", "phone_usage_hours", "stress_level"]
META = json.load(open(infer.METADATA_PATH, encoding="utf-8"))


def go_round2(x):
    # Go: math.Round(x*100)/100 (half away from zero, after the float multiplication)
    return math.copysign(math.floor(abs(x * 100) + 0.5), x) / 100


def clamped(values):
    raw = META["intercept"] + sum(
        (v - f["scaler_mean"]) / f["scaler_scale"] * f["coefficient"] for v, f in zip(values, META["features"]))
    return max(0.0, min(100.0, raw))


def main():
    items = [json.loads(l) for l in open(os.path.join(HERE, "datasets", "explain_profiles.jsonl"), encoding="utf-8")]
    idx = sorted(random.Random(42).sample(range(len(items)), 20))
    rows = []
    for i in idx:
        it = items[i]
        snap = json.loads(it["prediction"]["features_snapshot"])
        go = it["prediction"]["predicted_score"]
        supplied = [snap[f + "_supplied"] for f in FEATS]
        py1 = infer.predict(*supplied)["predicted_score"]
        row = {"id": it["id"], "status": it["status"], "null_features": it["null_features"], "go": go,
               "supplied": {"py": py1, "diff": round(py1 - go, 2), "cause": None}}
        if row["supplied"]["diff"] != 0:
            c = clamped(supplied)
            row["supplied"]["cause"] = ("half-even vs half-away" if go_round2(c) == go and round(c, 2) == py1
                                        else "unexplained")
        if it["null_features"]:
            given = [None if f in it["null_features"] else snap[f + "_supplied"] for f in FEATS]
            py2 = infer.predict(*given)["predicted_score"]
            causes = []
            for f, meta in zip(FEATS, META["features"]):
                if f in it["null_features"]:
                    delta = (snap[f + "_supplied"] - meta["imputation_default"]) / meta["scaler_scale"] * meta["coefficient"]
                    causes.append({"feature": f, "cause": "stres int" if f == "stress_level" else "round2 imputasi",
                                   "go_value": snap[f + "_supplied"], "py_value": meta["imputation_default"],
                                   "score_delta": round(delta, 4)})
            row["none"] = {"py": py2, "diff": round(py2 - go, 2), "causes": causes}
        rows.append(row)

    sup = [r["supplied"]["diff"] for r in rows]
    non = [r["none"]["diff"] for r in rows if "none" in r]
    summary = {
        "sample_ids": [r["id"] for r in rows],
        "supplied": {"n": len(sup), "n_diff": sum(d != 0 for d in sup), "max_abs_diff": max(map(abs, sup))},
        "none": {"n": len(non), "n_diff": sum(d != 0 for d in non), "max_abs_diff": max(map(abs, non), default=0)},
    }
    with open(os.path.join(HERE, "datasets", "verify_scores_report.json"), "w", encoding="utf-8") as fh:
        json.dump({"summary": summary, "rows": rows}, fh, indent=1, ensure_ascii=False)
        fh.write("\n")

    print(f"{'id':5} {'status':8} {'go':>6} {'py_sup':>6} {'d_sup':>5} {'py_none':>7} {'d_none':>6}  null/causes")
    for r in rows:
        n = r.get("none", {})
        cs = ", ".join(f"{c['feature']}:{c['cause']}({c['score_delta']:+})" for c in n.get("causes", []))
        print(f"{r['id']:5} {r['status']:8} {r['go']:6.2f} {r['supplied']['py']:6.2f} {r['supplied']['diff']:5.2f} "
              f"{n.get('py', float('nan')):7.2f} {n.get('diff', float('nan')):6.2f}  {cs}")
    print(json.dumps(summary))
    return 1 if summary["supplied"]["max_abs_diff"] > 0.01 else 0


if __name__ == "__main__":
    sys.exit(main())
