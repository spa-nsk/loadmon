package controllers

import "testing"

func TestAutoRackMapPositionsSkipsOccupied(t *testing.T) {
	occupied := map[[2]int64]bool{{1, 1}: true, {2, 1}: true}
	positions := autoRackMapPositions(4, 5, 4, occupied)
	seen := map[[2]int64]bool{}
	for i, p := range positions {
		key := [2]int64{int64(p[0]), int64(p[1])}
		if seen[key] {
			t.Fatalf("позиция %d дублирует другую: %v", i, p)
		}
		seen[key] = true
	}
	if seen[[2]int64{1, 1}] || seen[[2]int64{2, 1}] {
		t.Fatalf("явно занятые клетки не должны использоваться: %v", positions)
	}
}

func TestAutoRackMapPositionsTreatsDuplicateAsUnplaced(t *testing.T) {
	occupied := map[[2]int64]bool{{0, 0}: true}
	positions := autoRackMapPositions(3, 4, 3, occupied)
	if positions[0][0] < 0 || positions[1][0] < 0 {
		t.Fatalf("некорректные позиции: %v", positions)
	}
	seen := map[[2]int64]bool{}
	for _, p := range positions {
		key := [2]int64{int64(p[0]), int64(p[1])}
		if seen[key] {
			t.Fatalf("дубликат позиции: %v", positions)
		}
		seen[key] = true
	}
}

func TestRackMapExactCoordKeyDistinguishesHalfCells(t *testing.T) {
	if rackMapExactCoordKey(0.5, 0) == rackMapExactCoordKey(1.0, 0) {
		t.Fatal("координаты 0.5 и 1.0 должны считаться разными клетками")
	}
	if rackMapExactCoordKey(0.5, 1.5) != rackMapExactCoordKey(0.5, 1.5) {
		t.Fatal("одинаковые координаты должны давать одинаковый ключ")
	}
}
