package calc

func Add(a, b int) int {
	return a + b
}

func Division(a, b int) int {
	if b != 0 {
		return a / b
	}

	return 0
}

func Subtract(a, b int) int {
	return a - b
}
