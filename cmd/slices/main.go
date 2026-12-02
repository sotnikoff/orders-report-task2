package main

import (
	"fmt"
	"reflect"
	"runtime"
	"time"

	"ordersreport/internal/domain"
)

// ---------- Точки подключения ----------

// TODO: замени каждую заглушку на свою функцию или тип и добавь импорт своего пакета.
// Например: var firstN = пакет.FirstN

var firstN = func(orders []domain.Order, n int) []domain.Order { return nil }

var batches = func(orders []domain.Order, size int) [][]domain.Order { return nil }

var paidOnly = func(orders []domain.Order) []domain.Order { return nil }

var appendLine = func(lines []string, line string) []string { return nil }

// Например: type importResult = пакет.ImportResult
type importResult = stubResult

// ---------- Дальше менять ничего не нужно ----------

type stubResult struct {
	Accepted []domain.Order
	Rejected []string
}

func (stubResult) AddAccepted(domain.Order) {}

func (stubResult) AddRejected(string) {}

var failed int

func check(name string, want, got any) {
	if reflect.DeepEqual(want, got) {
		fmt.Printf("  ОК      %s\n", name)
		return
	}
	failed++
	fmt.Printf("  ОШИБКА  %s\n          ожидалось: %v\n          получено:  %v\n", name, want, got)
}

func group(name string, f func()) {
	fmt.Println(name)
	defer func() {
		if r := recover(); r != nil {
			failed++
			fmt.Printf("  ПАНИКА  %v\n", r)
		}
	}()
	f()
}

func mustOrder(id int, status domain.Status) domain.Order {
	order, err := domain.NewOrder(id, "Анна", "books", 1000, status, time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		panic(err)
	}
	return order
}

func sample() []domain.Order {
	return []domain.Order{
		mustOrder(1001, domain.StatusPaid),
		mustOrder(1002, domain.StatusPending),
		mustOrder(1003, domain.StatusPaid),
		mustOrder(1004, domain.StatusCancelled),
		mustOrder(1005, domain.StatusPaid),
	}
}

func many(n int) []domain.Order {
	orders := make([]domain.Order, 0, n)
	for i := 0; i < n; i++ {
		status := domain.StatusPending
		if i%2 == 0 {
			status = domain.StatusPaid
		}
		orders = append(orders, mustOrder(i+1, status))
	}
	return orders
}

func ids(orders []domain.Order) []int {
	result := make([]int, 0, len(orders))
	for _, o := range orders {
		result = append(result, o.ID())
	}
	return result
}

func allocsPerCall(rounds int, f func()) uint64 {
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for i := 0; i < rounds; i++ {
		f()
	}
	runtime.ReadMemStats(&after)
	return (after.Mallocs - before.Mallocs) / uint64(rounds)
}

var extra = mustOrder(7777, domain.StatusPaid)

func checkFirstN() {
	group("первые два заказа", func() {
		check("номера заказов", []int{1001, 1002}, ids(firstN(sample(), 2)))
	})
	group("просят больше, чем есть", func() {
		check("n = 100", []int{1001, 1002, 1003, 1004, 1005}, ids(firstN(sample(), 100)))
	})
	group("ноль и отрицательное число", func() {
		check("n = 0", []int{}, ids(firstN(sample(), 0)))
		check("n = -1", []int{}, ids(firstN(sample(), -1)))
	})
	group("добавление в результат не портит исходный слайс", func() {
		all := sample()
		top := firstN(all, 2)
		top = append(top, extra)
		check("результат после append", []int{1001, 1002, 7777}, ids(top))
		check("исходный слайс", []int{1001, 1002, 1003, 1004, 1005}, ids(all))
	})
}

func checkBatches() {
	group("5 заказов по 2", func() {
		parts := batches(sample(), 2)
		check("число частей", 3, len(parts))
		check("часть 0", []int{1001, 1002}, ids(parts[0]))
		check("часть 1", []int{1003, 1004}, ids(parts[1]))
		check("часть 2", []int{1005}, ids(parts[2]))
	})
	group("размер больше числа заказов", func() {
		parts := batches(sample(), 10)
		check("число частей", 1, len(parts))
		check("часть 0", []int{1001, 1002, 1003, 1004, 1005}, ids(parts[0]))
	})
	group("нулевой и отрицательный размер", func() {
		check("size = 0", 0, len(batches(sample(), 0)))
		check("size = -3", 0, len(batches(sample(), -3)))
	})
	group("добавление в одну часть не портит соседнюю", func() {
		parts := batches(sample(), 2)
		parts[0] = append(parts[0], extra)
		check("часть 0 после append", []int{1001, 1002, 7777}, ids(parts[0]))
		check("часть 1", []int{1003, 1004}, ids(parts[1]))
	})
}

func checkPaidOnly() {
	group("только оплаченные", func() {
		check("номера заказов", []int{1001, 1003, 1005}, ids(paidOnly(sample())))
	})
	group("исходный слайс не меняется", func() {
		all := sample()
		paid := paidOnly(all)
		check("исходный слайс после вызова", []int{1001, 1002, 1003, 1004, 1005}, ids(all))
		paid[0] = extra
		check("исходный слайс после изменения результата", []int{1001, 1002, 1003, 1004, 1005}, ids(all))
	})
	group("память выделяется один раз", func() {
		big := many(1000)
		check("оплаченных из 1000", 500, len(paidOnly(big)))
		check("аллокаций за вызов", uint64(1), allocsPerCall(1000, func() { paidOnly(big) }))
	})
}

func checkAppendLine() {
	group("строка добавляется в конец", func() {
		check("результат", []string{"a", "b", "ИТОГО"}, appendLine([]string{"a", "b"}, "ИТОГО"))
	})
	group("функция не пишет в чужой массив", func() {
		report := []string{"a", "b", "c", "d"}
		page := report[:2]
		withTotal := appendLine(page, "ИТОГО")
		check("результат", []string{"a", "b", "ИТОГО"}, withTotal)
		check("исходный отчёт", []string{"a", "b", "c", "d"}, report)
	})
	group("два результата от одного слайса не мешают друг другу", func() {
		base := make([]string, 2, 10)
		base[0], base[1] = "a", "b"
		x := appendLine(base, "X")
		y := appendLine(base, "Y")
		check("x", []string{"a", "b", "X"}, x)
		check("y", []string{"a", "b", "Y"}, y)
	})
}

func checkImportResult() {
	group("результат накапливается", func() {
		var result importResult
		result.AddRejected("строка 10")
		result.AddRejected("строка 11")
		result.AddAccepted(extra)
		check("отклонено", 2, len(result.Rejected))
		check("принято", 1, len(result.Accepted))
	})
}

func main() {
	fmt.Println("=== FirstN ===")
	checkFirstN()
	fmt.Println("=== Batches ===")
	checkBatches()
	fmt.Println("=== PaidOnly ===")
	checkPaidOnly()
	fmt.Println("=== AppendLine ===")
	checkAppendLine()
	fmt.Println("=== ImportResult ===")
	checkImportResult()

	fmt.Println()
	if failed == 0 {
		fmt.Println("Все проверки пройдены")
		return
	}
	fmt.Println("Не пройдено проверок:", failed)
}
