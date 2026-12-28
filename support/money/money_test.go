package money

import "testing"

func TestMoney(t *testing.T) {
	for text, cents := range map[string]int64{"0.05": 5, "1,234,567.89": 123456789, "-3.10": -310} {
		if got, err := Parse(text); err != nil || got != cents {
			t.Errorf("Parse(%q) = %d, %v", text, got, err)
		}
		if got := Display(cents); got != text {
			t.Errorf("Display(%d) = %q", cents, got)
		}
	}
	for _, bad := range []string{"", "1", "1.5", "1.234", "a.00", "12345678901234.00"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) should fail", bad)
		}
	}
}
