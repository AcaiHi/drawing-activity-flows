package measure_test

import (
	"reflect"
	"testing"

	"actflow/internal/measure"
)

func TestIsWideRune(t *testing.T) {
	wide := []rune{'中', '文', '한', '，', '（', '／', '—', '　'}
	for _, r := range wide {
		if !measure.IsWideRune(r) {
			t.Errorf("expected %q (U+%04X) to be wide", r, r)
		}
	}
	narrow := []rune{'a', 'Z', '0', ' ', '-', '_', '[', ']'}
	for _, r := range narrow {
		if measure.IsWideRune(r) {
			t.Errorf("expected %q (U+%04X) to be narrow", r, r)
		}
	}
}

func TestTextWidthAndBold(t *testing.T) {
	if w := measure.TextWidth("", 11, false); w != 0 {
		t.Fatalf("empty string width = %v, want 0", w)
	}
	if w := measure.TextWidth("abc", 0, false); w != 0 {
		t.Fatalf("zero fontSize width = %v, want 0", w)
	}
	narrow := measure.TextWidth("iii", 10, false)
	wide := measure.TextWidth("MWW", 10, false)
	cjk := measure.TextWidth("中文詞", 10, false)
	if !(narrow < wide && wide < cjk) {
		t.Fatalf("expected narrow(%v) < wide(%v) < cjk(%v)", narrow, wide, cjk)
	}
	normal := measure.TextWidth("Build Pipeline", 11, false)
	bold := measure.TextWidth("Build Pipeline", 11, true)
	if bold <= normal {
		t.Fatalf("expected bold(%v) > normal(%v)", bold, normal)
	}
}

func TestSplitLinesAndMaxLineWidth(t *testing.T) {
	if got := measure.SplitLines(""); got != nil {
		t.Fatalf("SplitLines empty = %v, want nil", got)
	}
	got := measure.SplitLines("line1\r\nline2\rline3\nline4")
	want := []string{"line1", "line2", "line3", "line4"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SplitLines = %v, want %v", got, want)
	}

	maxW := measure.MaxLineWidth("短\n這是一段比較長的中文說明\nab", 11, false)
	single := measure.TextWidth("這是一段比較長的中文說明", 11, false)
	if maxW != single {
		t.Fatalf("MaxLineWidth = %v, want %v", maxW, single)
	}
}

func TestFullWidthEquiv(t *testing.T) {
	cjk := measure.FullWidthEquiv("中文測試")
	if cjk != 4.0 {
		t.Fatalf("FullWidthEquiv(4 CJK) = %v, want 4.0", cjk)
	}
	ascii := measure.FullWidthEquiv("abcd")
	if ascii <= 0 || ascii >= 4.0 {
		t.Fatalf("unexpected ASCII FullWidthEquiv = %v", ascii)
	}
}
