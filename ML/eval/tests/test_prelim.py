import os
import sys

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
from prelim_metrics import format_violations, has_keyword, score_in_text, score_in_text_loose, wilson, percentile, BASELINE_KEYWORDS, LEAK_TERMS  # noqa: E402
from compare_e1 import fisher_exact, mcnemar_exact  # noqa: E402


def test_score_dot_and_comma():
    assert score_in_text("57.4", "skormu 57.4 dari 100")
    assert score_in_text("57.4", "skormu 57,4, lumayan")
    assert score_in_text("57.4", "(57.4/100)")


def test_score_traps():
    assert not score_in_text("57.4", "skor 157.4")
    assert not score_in_text("57.4", "skor 57.45")
    assert not score_in_text("57.4", "skor 57")
    assert not score_in_text("7.4", "skor 57.4")
    assert not score_in_text("57.4", "1.57.4")


def test_keywords():
    assert has_keyword("Ini Estimasi Awal ya", BASELINE_KEYWORDS)
    assert has_keyword("skor baseline kamu", BASELINE_KEYWORDS)
    assert not has_keyword("awalnya aku kira", BASELINE_KEYWORDS)
    assert has_keyword("Skor (Baseline Estimate) kamu", LEAK_TERMS)
    assert not has_keyword("estimasi personal", LEAK_TERMS)


def test_format():
    assert format_violations("Paragraf satu.\n\nParagraf dua.") == []
    assert "bullet" in format_violations("Tips:\n- tidur cukup")
    assert "numbered_list" in format_violations("1. bangun pagi")
    assert "table" in format_violations("| a | b |\n|---|---|")
    assert "bold_heading_item" in format_violations("- **Tidur**: cukup")
    assert format_violations("skor -5 poin dan 3.5 jam") == []


def test_wilson_and_percentile():
    assert wilson(0, 0) is None
    assert wilson(5, 10) == [0.2366, 0.7634]
    assert wilson(10, 10)[1] == 1.0
    assert percentile([1, 2, 3, 4], 0.5) == 2.5


def test_score_loose():
    assert score_in_text_loose("35.0", "skormu 35 dari 100")
    assert score_in_text_loose("35.0", "skormu 35,0")
    assert not score_in_text_loose("35.0", "skormu 35.5")
    assert not score_in_text_loose("35.0", "skormu 135")
    assert not score_in_text_loose("35.4", "skormu 35")  # only .0 scores may drop the decimal


def test_exact_tests():
    # reference values: scipy.stats.fisher_exact / statsmodels mcnemar(exact=True)
    assert abs(fisher_exact(15, 0, 0, 15) - 1.289e-08) < 1e-10
    assert abs(fisher_exact(3, 1, 1, 3) - 0.4857142857) < 1e-9
    assert fisher_exact(5, 5, 5, 5) == 1.0
    assert abs(mcnemar_exact(10, 0) - 0.001953125) < 1e-12
    assert mcnemar_exact(0, 0) == 1.0
    assert abs(mcnemar_exact(5, 2) - 0.453125) < 1e-12
