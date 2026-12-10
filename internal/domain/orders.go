package domain

func FirstN(orders []Order, n int) []Order {

	if n <= 0 {
		return []Order{}
	}
	if n > len(orders) {
		n = len(orders)
	}
	newArray := make([]Order, n)
	_ = copy(newArray, orders[:n])
	return newArray
}

func PaidOnly(orders []Order) []Order {
	paidOrders := make([]Order, 0, len(orders))
	for _, val := range orders {
		if val.IsPaid() {
			paidOrders = append(paidOrders, val)
		}
	}
	return paidOrders
}

func Batches(orders []Order, size int) [][]Order {
	if size <= 0 {
		return nil
	}

	var batches [][]Order

	for start := 0; start < len(orders); start += size {
		// Шаг 1. Посчитай, где часть заканчивается: end = start + size.
		// Если end получился больше длины orders, приравняй его к длине.
		end := start + size
		if end > len(orders) {
			end = len(orders)
		}

		newArray := make([]Order, end-start)
		copy(newArray, orders[start:end])

		// Шаг 2. Возьми из orders часть от start до end и добавь её в batches.
		batches = append(batches, newArray)
	}

	return batches
}

func AppendLine(lines []string, line string) []string {
	newLines := make([]string, len(lines), len(lines)+1)
	copy(newLines, lines)
	newLines = append(newLines, line)
	return newLines
}
