package convaudit

import (
	"strings"
	"testing"
	"time"
)

type convChild struct {
	Name  string
	Count int
}

type convSample struct {
	Name   string
	Count  int
	Flag   bool
	When   time.Time
	Child  convChild
	Ptr    *convChild
	Items  []convChild
	Map    map[string]int
	hidden int
}

func TestFillAndZeroFields(t *testing.T) {
	var s convSample
	Fill(&s)
	if s.Name == "" || s.Count == 0 || !s.Flag || s.When.IsZero() {
		t.Fatalf("Fill не заполнил скалярные поля: %+v", s)
	}
	if s.Child.Name == "" || s.Ptr == nil || len(s.Items) != 1 || len(s.Map) != 1 {
		t.Fatalf("Fill не заполнил вложенные поля: %+v", s)
	}
	if s.hidden != 0 {
		t.Fatal("Fill не должен трогать неэкспортируемые поля")
	}
	if got := ZeroFields(&s); len(got) != 0 {
		t.Fatalf("после Fill не должно быть нулевых полей: %v", got)
	}

	var empty convSample
	got := ZeroFields(&empty)
	for _, want := range []string{"Name", "Count", "Flag", "When", "Child.Name", "Ptr", "Items", "Map"} {
		found := false
		for _, g := range got {
			if g == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("ZeroFields не вернул %q: %v", want, got)
		}
	}
}

func TestDiff(t *testing.T) {
	a := convSample{Name: "a", Child: convChild{Name: "x"}, Items: []convChild{{Name: "i"}}}
	b := a
	b.Name = "b"
	b.Child.Name = "y"
	b.Items = []convChild{{Name: "j"}}
	got := Diff(&a, &b)
	want := []string{"Child.Name", "Items[].Name", "Name"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("Diff=%v, ожидали %v", got, want)
	}
}

func TestUnexpectedAndReport(t *testing.T) {
	got := Unexpected([]string{"A.B", "A[]x", "C"}, []string{"A"})
	if len(got) != 1 || got[0] != "C" {
		t.Fatalf("Unexpected=%v, ожидали [C]", got)
	}
	report := Report("конвертер", []string{"A", "B"})
	if !strings.Contains(report, "конвертер") || !strings.Contains(report, "A, B") {
		t.Fatalf("Report=%q", report)
	}
}
