package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"reflect"
	"sync"
	"time"

	"ordersreport/internal/adapters/textreport"
	"ordersreport/internal/domain"
)

// ---------- Точки подключения ----------

// Замени заглушки своими реализациями. Если функция находится в другом пакете,
// подключи её здесь и добавь импорт этого пакета.

// formatCustomerReport формирует текстовый отчёт по клиентам.
// Для каждого клиента выводит имя, количество заказов и выручку.
// Имена идут в алфавитном порядке, выручка — с двумя знаками после точки.
//
// Пример результата:
//
//	Анна: заказов 3, выручка 1750.50
//	Борис: заказов 2, выручка 700.00
//	Виктор: заказов 1, выручка 0.00
//
// После последней строки переноса нет. Если клиентов нет, верни пустую строку.
// Не изменяй исходную мапу и не копируй весь накопленный текст при добавлении каждого клиента.
var formatCustomerReport = textreport.FormatCustomerReport

// shortCustomerName сокращает длинное имя клиента для отчёта.
// Если имя длиннее maxLen рун, оставь первые maxLen и добавь три точки.
// Точки не входят в ограничение длины. Короткие имена не меняй.
// При maxLen <= 0 верни пустую строку. Не повреждай многобайтовые символы.
//
// Примеры: ("Александр", 4) -> "Алек...", ("Анна", 4) -> "Анна".
var shortCustomerName = textreport.ShortCustomerName

// runReports запускает расчёт трёх частей отчёта в отдельных горутинах.
// Цель — посмотреть, в каком порядке заканчиваются независимые задачи.
// В каждой горутине вызови соответствующую функцию и после неё выведи
// её название через fmt.Fprintln(out, ...): CountByStatus, UniqueCategories или StatsByCustomer.
// Порядок вывода задавать не нужно.
var runReports = func(orders []domain.Order, out io.Writer) {
	go func() {
		domain.CountByStatus(orders)
		fmt.Fprintln(out, "CountByStatus")
	}()
	go func() {
		// Уникальные категории.
		domain.UniqueCategories(orders)
		fmt.Fprintln(out, "UniqueCategories")
	}()
	go func() {
		// Статистика по клиентам.
		domain.StatsByCustomer(orders)
		fmt.Fprintln(out, "StatsByCustomer")
	}()
}

// countOrdersUnsafe считает заказы двумя обработчиками.
// Цель — увидеть, почему при одновременном изменении общего счётчика
// часть обновлений может потеряться (data race).
// Каждый обработчик должен увеличить totalOrders n раз.
// runTogether уже запускает оба обработчика в горутинах и ждёт их завершения.
// Ожидаем 2*n, но результат может отличаться. Исправлять ошибку пока не нужно.
var countOrdersUnsafe = func(n int) int {
	totalOrders := 0
	runTogether(func() {
		totalOrders++
	}, func() {
		totalOrders++
	})
	return totalOrders
}

// processOrder показывает, как порядок выполнения влияет на бизнес-логику.
// По правилам магазина заказ можно отправить только после оплаты.
// Запусти две горутины: одна выводит «Заказ оплачен», другая — «Заказ отправлен».
// Для вывода используй fmt.Fprintln(out, ...).
// Сообщения условно обозначают выполнение этих действий.
// Посмотри, может ли отправка произойти раньше оплаты.
// Общих изменяемых данных здесь нет. Исправлять порядок пока не нужно.
var processOrder = func(out io.Writer) {
	go func() {
		// Оплата заказа.
		fmt.Fprintln(out, "Заказ оплачен")
	}()
	go func() {
		// Отправка заказа.
		fmt.Fprintln(out, "Заказ отправлен")
	}()
}

// ---------- Дальше менять ничего не нужно ----------

// Запускает задачи и ждёт, пока все закончат работу.
func runTogether(tasks ...func()) {
	var wg sync.WaitGroup
	wg.Add(len(tasks))
	for _, task := range tasks {
		go func(f func()) {
			defer wg.Done()
			f()
		}(task)
	}
	wg.Wait()
}

var failed int

func check(name string, want, got any) {
	if reflect.DeepEqual(want, got) {
		fmt.Printf(" ОК %s\n", name)
		return
	}
	failed++
	fmt.Printf(" ОШИБКА %s\n ожидалось: %#v\n получено: %#v\n", name, want, got)
}

func group(name string, f func()) {
	fmt.Println("===", name, "===")
	defer func() {
		if r := recover(); r != nil {
			failed++
			fmt.Println(" ПАНИКА", r)
		}
	}()
	f()
}

func mustOrder(id int, customer, category string, amount domain.Money, status domain.Status) domain.Order {
	order, err := domain.NewOrder(id, customer, category, amount, status, time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		panic(err)
	}
	return order
}

func sample() []domain.Order {
	return []domain.Order{
		mustOrder(1001, "Анна", "books", 150000, domain.StatusPaid),
		mustOrder(1002, "Борис", "toys", 50000, domain.StatusPending),
		mustOrder(1003, "Анна", "toys", 25050, domain.StatusPaid),
		mustOrder(1004, "Виктор", "books", 99900, domain.StatusCancelled),
		mustOrder(1005, "Анна", "garden", 10000, domain.StatusPending),
		mustOrder(1006, "Борис", "books", 70000, domain.StatusPaid),
	}
}

func checkReport() {
	stats := map[string]domain.CustomerStats{
		"Виктор": {Orders: 1, Revenue: 0},
		"Анна":   {Orders: 3, Revenue: 175050},
		"Борис":  {Orders: 2, Revenue: 70000},
	}
	original := make(map[string]domain.CustomerStats)
	for k, v := range stats {
		original[k] = v
	}
	want := "Анна: заказов 3, выручка 1750.50\nБорис: заказов 2, выручка 700.00\nВиктор: заказов 1, выручка 0.00"
	check("текст отчёта", want, formatCustomerReport(stats))
	check("исходная мапа не изменена", original, stats)
	check("пустая мапа", "", formatCustomerReport(map[string]domain.CustomerStats{}))
	check("nil", "", formatCustomerReport(nil))
	check("один клиент", "Яна: заказов 1, выручка 0.05", formatCustomerReport(map[string]domain.CustomerStats{"Яна": {Orders: 1, Revenue: 5}}))
	same := true
	for i := 0; i < 20; i++ {
		if formatCustomerReport(stats) != want {
			same = false
		}
	}
	check("20 одинаковых результатов", true, same)
	check("отчёт из StatsByCustomer", want, formatCustomerReport(domain.StatsByCustomer(sample())))
}

func checkShortCustomerName() {
	check("длинное имя", "Алек...", shortCustomerName("Александр", 4))
	check("имя помещается точно", "Анна", shortCustomerName("Анна", 4))
	check("короткое имя", "Ян", shortCustomerName("Ян", 5))
	check("латиница", "Ale...", shortCustomerName("Alexander", 3))
	check("смешанные символы", "A🙂...", shortCustomerName("A🙂Я", 2))
	check("имя с эмодзи", "Яна🙂", shortCustomerName("Яна🙂", 4))
	check("одна руна", "Я...", shortCustomerName("Яна", 1))
	check("пустое имя", "", shortCustomerName("", 4))
	check("нулевой лимит", "", shortCustomerName("Анна", 0))
	check("отрицательный лимит", "", shortCustomerName("Анна", -1))
}

// Собирает строки, которые вывели горутины. Менять не нужно.
func collectOutput(n int, run func(io.Writer)) []string {
	reader, writer, err := os.Pipe()
	if err != nil {
		panic(err)
	}
	// Ограничиваем ожидание, чтобы незаполненная заглушка не зависала.
	if err := reader.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		reader.Close()
		writer.Close()
		panic(err)
	}
	run(writer)
	var lines []string
	scanner := bufio.NewScanner(reader)
	for len(lines) < n && scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	writer.Close()
	reader.Close()
	return lines
}

func checkOrder() {
	orders := sample()
	variants := make(map[string]bool)
	for i := 0; i < 10; i++ {
		got := collectOutput(3, func(out io.Writer) { runReports(orders, out) })
		counts := make(map[string]int)
		for _, name := range got {
			counts[name]++
		}
		fmt.Printf(" Запуск %d: %v\n", i+1, got)
		check("все части готовы ровно по одному разу", map[string]int{"CountByStatus": 1, "UniqueCategories": 1, "StatsByCustomer": 1}, counts)
		if len(got) != 3 {
			break
		}
		variants[fmt.Sprint(got)] = true
	}
	fmt.Println(" Различных порядков:", len(variants), "(любой порядок допустим)")
}

func checkDataRace() {
	const n = 100000
	observed := false
	for i := 0; i < 5; i++ {
		got := countOrdersUnsafe(n)
		if got <= 0 || got > 2*n {
			check("счётчик в допустимых пределах", true, false)
		}
		if got > 0 && got < 2*n {
			observed = true
		}
		fmt.Printf(" Запуск %d: ожидалось %d, получено %d\n", i+1, 2*n, got)
	}
	if observed {
		fmt.Println(" Потеря обновлений обнаружена.")
	} else {
		fmt.Println(" Потеря обновлений не обнаружена; проверь с -race")
	}
	fmt.Println(" Для поиска гонки данных запусти программу с -race.")
}

func checkRaceCondition() {
	observed := false
	for i := 0; i < 10; i++ {
		got := collectOutput(2, processOrder)
		fmt.Printf(" Запуск %d: %v\n", i+1, got)
		counts := make(map[string]int)
		for _, message := range got {
			counts[message]++
		}
		check("оба действия выполнены", map[string]int{"Заказ оплачен": 1, "Заказ отправлен": 1}, counts)
		if len(got) != 2 {
			break
		}
		if got[0] == "Заказ отправлен" {
			observed = true
		}
	}
	if observed {
		fmt.Println(" Заказ отправлен до оплаты: бизнес-правило нарушено.")
	} else {
		fmt.Println(" Нарушение порядка не наблюдалось. Это не гарантирует его отсутствие.")
	}
}

func main() {
	task := flag.String("task", "all", "all, strings, order, data-race, race-condition")
	flag.Parse()
	switch *task {
	case "all":
		group("Строки", checkReport)
		group("Сокращение имени", checkShortCustomerName)
		group("Порядок горутин", checkOrder)
		group("Гонка данных", checkDataRace)
		group("Состояние гонки", checkRaceCondition)
	case "strings":
		group("Строки", checkReport)
		group("Сокращение имени", checkShortCustomerName)
	case "order":
		group("Порядок горутин", checkOrder)
	case "data-race":
		group("Гонка данных", checkDataRace)
	case "race-condition":
		group("Состояние гонки", checkRaceCondition)
	default:
		flag.Usage()
		os.Exit(2)
	}
	if failed > 0 {
		fmt.Println("Не пройдено проверок:", failed)
		os.Exit(1)
	}
	fmt.Println("Проверки пройдены. Ответь на вопросы из homework.md.")
}
