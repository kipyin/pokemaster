package game

import "testing"

func TestHPGrid(t *testing.T) {
	for _, tc := range []struct {
		hp, maxHP, filled int
		color             HPColor
	}{
		{48, 48, 48, HPGreen}, {25, 48, 25, HPGreen}, {24, 48, 24, HPYellow},
		{10, 48, 10, HPYellow}, {9, 48, 9, HPRed}, {1, 48, 1, HPRed}, {0, 48, 0, HPGray},
		{28, 32, 42, HPGreen}, {16, 32, 24, HPYellow}, {10, 32, 15, HPYellow},
		{6, 32, 9, HPRed}, {1, 32, 2, HPRed}, {0, 32, 0, HPGray},
		{16, 20, 39, HPGreen}, {8, 20, 20, HPYellow}, {4, 20, 10, HPYellow},
		{2, 20, 5, HPRed}, {0, 20, 0, HPGray},
		{0, 0, 0, HPGray}, {-1, 20, 0, HPGray}, {22, 20, 48, HPGreen},
	} {
		if filled, color := HPGrid(tc.hp, tc.maxHP); filled != tc.filled || color != tc.color {
			t.Errorf("HPGrid(%d, %d) = %d, %v, want %d, %v", tc.hp, tc.maxHP, filled, color, tc.filled, tc.color)
		}
	}
}
