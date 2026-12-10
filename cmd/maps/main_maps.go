package main

import (
	"fmt"
	"reflect"
	"time"

	"ordersreport/internal/domain"
)

// ---------- Точки подключения ----------

// TODO: замени каждую заглушку на свою функцию или тип и добавь импорт своего пакета.
// Например: var countByStatus = пакет.CountByStatus

// CountByStatus нужна для блока отчёта «По статусам»:
// менеджер хочет видеть, сколько заказов оплачено, сколько ждёт оплаты и сколько отменено.
//
// Цель: создать мапу, где ключ — статус, а значение — число заказов.
// Пройти по слайсу []domain.Order и для каждого заказа увеличить счётчик его статуса на 1.
// Вернуть мапу. Для пустого слайса вернуть пустую мапу, в которую можно писать.
var countByStatus = func(orders []domain.Order) map[domain.Status]int { return nil }

// UniqueCategories нужна, чтобы отчёт перечислял категории товаров без повторов.
// Порядок должен быть одинаковым при каждом запуске: отчёты сравнивают между собой,
// и строки, которые прыгают с места на место, выглядят как изменения в данных.
//
// Цель: получить список категорий из слайса []domain.Order.
// Создать мапу и заполнить её категориями так, чтобы не было дублей.
// Затем создать слайс, заполнить его уникальными категориями из мапы
// и отсортировать по алфавиту. Вернуть слайс.
var uniqueCategories = func(orders []domain.Order) []string { return nil }

// StatsByCustomer нужна для блока отчёта «Клиенты»:
// по каждому клиенту показываем, сколько заказов он сделал и сколько денег реально заплатил.
// Отменённые и неоплаченные заказы в выручку не входят.
//
// Цель: создать мапу, где ключ — имя клиента, а значение — структура CustomerStats.
// Пройти по слайсу []domain.Order и для каждого заказа обновить запись его клиента:
// Orders увеличить на 1, а если заказ оплачен, прибавить его сумму к Revenue.
// Вернуть мапу.
var statsByCustomer = func(orders []domain.Order) map[string]customerStats { return nil }

// NewDateCache создаёт кеш дат для загрузки заказов.
// В файле десятки тысяч строк, а разных дат несколько десятков.
// Разбор даты из строки стоит дорого, поэтому каждую дату разбираем один раз и запоминаем.
//
// Цель: создать структуру DateCache с готовой к записи мапой внутри
// (ключ — строка с датой, значение — time.Time) и вернуть указатель на неё.
var newDateCache = func() *dateCache { return &stubCache{} }

// CustomerStats — итог по одному клиенту: число заказов и выручка.
//
// Цель: объявить структуру с двумя полями: Orders (int) и Revenue (domain.Money).
// Например: type customerStats = пакет.CustomerStats
type customerStats = stubStats

// DateCache — сам кеш дат. Методы: Parse (разобрать или взять готовое),
// Len (сколько дат запомнено), Hits (сколько раз кеш избавил от разбора).
// Hits нужен, чтобы видеть, работает ли кеш на реальных данных.
//
// Цель для Parse: проверить, есть ли строка в мапе. Если есть, увеличить счётчик попаданий
// и вернуть сохранённую дату. Если нет, разобрать строку через time.Parse в формате "2006-01-02".
// При ошибке вернуть её и ничего не сохранять. При успехе положить дату в мапу и вернуть.
// Цель для Len: вернуть число записей в мапе.
// Цель для Hits: вернуть счётчик попаданий.
// Например: type dateCache = пакет.DateCache
type dateCache = stubCache

// ---------- Дальше менять ничего не нужно ----------

// Менять не нужно.
type stubStats struct {
	Orders  int
	Revenue domain.Money
}

// Менять не нужно.
type stubCache struct{}

// Менять не нужно.
func (*stubCache) Parse(string) (time.Time, error) { return time.Time{}, nil }

// Менять не нужно.
func (*stubCache) Len() int { return 0 }

// Менять не нужно.
func (*stubCache) Hits() int { return 0 }

// Менять не нужно.
var failed int

// Менять не нужно.
func check(name string, want, got any) {
	if reflect.DeepEqual(want, got) {
		fmt.Printf("  ОК      %s\n", name)
		return
	}
	failed++
	fmt.Printf("  ОШИБКА  %s\n          ожидалось: %v\n          получено:  %v\n", name, want, got)
}

// Менять не нужно.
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

// Менять не нужно.
func mustOrder(id int, customer, category string, amount domain.Money, status domain.Status) domain.Order {
	order, err := domain.NewOrder(id, customer, category, amount, status, time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		panic(err)
	}
	return order
}

// Менять не нужно.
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

// Менять не нужно.
func checkCountByStatus() {
	group("счётчик по статусам", func() {
		check("результат", map[domain.Status]int{
			domain.StatusPaid:      3,
			domain.StatusPending:   2,
			domain.StatusCancelled: 1,
		}, countByStatus(sample()))
	})
	group("пустой список заказов", func() {
		counts := countByStatus(nil)
		check("размер", 0, len(counts))
		counts[domain.StatusPaid]++
		check("в результат можно писать", 1, counts[domain.StatusPaid])
	})
}

// Менять не нужно.
func checkUniqueCategories() {
	group("категории без повторов, по алфавиту", func() {
		check("результат", []string{"books", "garden", "toys"}, uniqueCategories(sample()))
	})
	group("порядок не зависит от запуска", func() {
		first := uniqueCategories(sample())
		same := true
		for i := 0; i < 50; i++ {
			if !reflect.DeepEqual(first, uniqueCategories(sample())) {
				same = false
			}
		}
		check("50 вызовов дали одинаковый результат", true, same)
	})
	group("пустой список заказов", func() {
		check("размер", 0, len(uniqueCategories(nil)))
	})
}

// Менять не нужно.
func checkStatsByCustomer() {
	group("статистика по клиентам", func() {
		stats := statsByCustomer(sample())
		check("число клиентов", 3, len(stats))
		check("Анна", customerStats{Orders: 3, Revenue: 175050}, stats["Анна"])
		check("Борис", customerStats{Orders: 2, Revenue: 70000}, stats["Борис"])
		check("Виктор", customerStats{Orders: 1, Revenue: 0}, stats["Виктор"])
	})
	group("клиента нет в списке", func() {
		_, found := statsByCustomer(sample())["Галина"]
		check("найден", false, found)
	})
}

// Менять не нужно.
func checkDateCache() {
	day := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)

	group("дата разбирается", func() {
		cache := newDateCache()
		got, err := cache.Parse("2026-09-01")
		check("ошибка", nil, err)
		check("дата", day, got)
	})
	group("повторный запрос берётся из кеша", func() {
		cache := newDateCache()
		cache.Parse("2026-09-01")
		check("попаданий после первого запроса", 0, cache.Hits())
		got, err := cache.Parse("2026-09-01")
		check("ошибка", nil, err)
		check("дата", day, got)
		check("попаданий после второго запроса", 1, cache.Hits())
		check("записей в кеше", 1, cache.Len())
	})
	group("разные даты хранятся отдельно", func() {
		cache := newDateCache()
		cache.Parse("2026-09-01")
		cache.Parse("2026-09-02")
		cache.Parse("2026-09-01")
		check("записей в кеше", 2, cache.Len())
		check("попаданий", 1, cache.Hits())
	})
	group("неверная дата в кеш не попадает", func() {
		cache := newDateCache()
		_, err := cache.Parse("2026-02-30")
		check("есть ошибка", true, err != nil)
		_, err = cache.Parse("2026-02-30")
		check("есть ошибка при повторе", true, err != nil)
		check("записей в кеше", 0, cache.Len())
		check("попаданий", 0, cache.Hits())
	})
}

// Менять не нужно.
func compareSpeed() {
	dates := make([]string, 0, 30)
	for d := 1; d <= 30; d++ {
		dates = append(dates, fmt.Sprintf("2026-09-%02d", d))
	}
	const rounds = 200000

	start := time.Now()
	for i := 0; i < rounds; i++ {
		time.Parse("2006-01-02", dates[i%len(dates)])
	}
	direct := time.Since(start)

	cache := newDateCache()
	start = time.Now()
	for i := 0; i < rounds; i++ {
		cache.Parse(dates[i%len(dates)])
	}
	cached := time.Since(start)

	fmt.Printf("  %d разборов даты: без кеша %v, с кешем %v\n", rounds, direct, cached)
}

// Менять не нужно.
func main() {
	fmt.Println("=== CountByStatus ===")
	checkCountByStatus()
	fmt.Println("=== UniqueCategories ===")
	checkUniqueCategories()
	fmt.Println("=== StatsByCustomer ===")
	checkStatsByCustomer()
	fmt.Println("=== DateCache ===")
	checkDateCache()

	fmt.Println("=== Польза от кеша ===")
	compareSpeed()

	fmt.Println()
	if failed == 0 {
		fmt.Println("Все проверки пройдены")
		return
	}
	fmt.Println("Не пройдено проверок:", failed)
}
