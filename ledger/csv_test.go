package ledger

import "testing"

func TestPlainCell(t *testing.T) {
	for in, want := range map[string]string{"": "", "KEDAI KOPI": "KEDAI KOPI", "=1+1": "'=1+1", "@SUM(A1)": "'@SUM(A1)", "-5": "'-5", "+6": "'+6"} {
		if got := plainCell(in); got != want {
			t.Errorf("plainCell(%q) = %q, want %q", in, got, want)
		}
	}
}
