package simulation

import "testing"

// Sums in a town counting in pence or cents read as money does, and a
// typed sum reads back as the same sum (cents and pence, money.go).
func TestCentsAndPence(t *testing.T) {
	t.Parallel()
	b := &Town{Pence: true, Region: ""}
	for n, want := range map[int64]string{1: "1p", 40: "40p", 100: "£1", 340: "£3.40", 1205: "£12.05"} {
		if got := b.amount(n); got != want {
			t.Errorf("%d in pence: %q, want %q", n, got, want)
		}
	}
	for word, want := range map[string]int64{"10": 1000, "£3.40": 340, "3.4": 340, "40p": 40, "0.05": 5} {
		if got, ok := b.typedSum(word); !ok || got != want {
			t.Errorf("typed %q: %d %v, want %d", word, got, ok, want)
		}
	}
	for _, word := range []string{"3.405", "x", "£", "-2"} {
		if _, ok := b.typedSum(word); ok {
			t.Errorf("typed %q was read as a sum", word)
		}
	}
	whole := &Town{}
	if got, ok := whole.typedSum("3.40"); ok {
		t.Errorf("whole money took pence: %d", got)
	}
	if got, _ := whole.typedSum("12"); got != 12 || whole.sumTyped(12) != "12" || b.sumTyped(340) != "3.40" {
		t.Error("a whole sum doesn't type back as itself")
	}
}
