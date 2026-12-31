package game

type HPColor uint8

const (
	HPGray HPColor = iota
	HPRed
	HPYellow
	HPGreen
)

// HPGrid returns the fill and color before a display scales the 48 units to fit.
func HPGrid(hp, maxHP int) (int, HPColor) {
	if hp <= 0 || maxHP <= 0 {
		return 0, HPGray
	}
	if hp >= maxHP {
		return 48, HPGreen
	}
	filled := (hp*48 + maxHP - 1) / maxHP
	switch {
	case filled >= 25:
		return filled, HPGreen
	case filled >= 10:
		return filled, HPYellow
	default:
		return filled, HPRed
	}
}
