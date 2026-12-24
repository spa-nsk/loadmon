package storages

import (
	"errors"
	"strings"
	"testing"
)

func TestSumFloatOrValueMap(t *testing.T) {
	sum, n := sumFloatOrValueMap(map[string]interface{}{
		"a": " 1.5 ",
		"b": 2.5,
		"c": nil,
		"d": "not-a-number",
		"e": map[string]interface{}{"f": 3.0},
	})
	if sum != 7 || n != 3 {
		t.Fatalf("sum=%v n=%d, ожидали 7/3", sum, n)
	}
	if got, cnt := sumFloatOrValueMap("4.25"); got != 4.25 || cnt != 1 {
		t.Fatalf("строка: %v/%d", got, cnt)
	}
	if got, cnt := sumFloatOrValueMap([]int{1}); got != 0 || cnt != 0 {
		t.Fatalf("неподдерживаемый тип должен давать 0/0: %v/%d", got, cnt)
	}
}

func TestUnityErrorHelpers(t *testing.T) {
	if isUnityRealtimeLimitErr(nil) {
		t.Fatal("nil не должен считаться лимитом")
	}
	limit := errors.New("error 131153956 maximum number of real-time subscriptions")
	if !isUnityRealtimeLimitErr(limit) {
		t.Fatal("код/текст лимита не распознан")
	}
	if got := shortUnityErr(limit); !strings.Contains(got, "лимит real-time") {
		t.Fatalf("shortUnityErr=%q", got)
	}
	long := errors.New(strings.Repeat("я", 200))
	if got := shortUnityErr(long); len([]rune(got)) != 161 || !strings.HasSuffix(got, "…") {
		t.Fatalf("длинная ошибка должна обрезаться: len=%d %q", len([]rune(got)), got)
	}
}
