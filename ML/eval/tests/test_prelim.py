import os
import sys

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
from prelim_metrics import format_violations, has_keyword, score_in_text, wilson, percentile, BASELINE_KEYWORDS, LEAK_TERMS  # noqa: E402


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
