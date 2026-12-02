package main

import (
	"fmt"
	"runtime"
	"time"
	"unsafe"
)

type Customer struct {
	Name   string
	Orders int
}

// ---------- Шаг 1. Указатели, стек и куча ----------

// TODO (шаг 1.1): увеличь c.Orders на 1 и напечатай адрес c через %p.
func countByValue(c Customer) {
	c.Orders = c.Orders + 1
	fmt.Printf("%p\n", &c)
}

// TODO (шаг 1.1): увеличь c.Orders на 1 и напечатай адрес, который лежит в c, через %p.
func countByPointer(c *Customer) {
	c.Orders = c.Orders + 1
	fmt.Printf("%p\n", c)
}

// TODO (шаг 1.2): создай внутри функции Customer с именем name
// и верни его Orders + 1. Самого клиента из функции не возвращай.
func localCustomer(name string) int {
	customer := Customer{Name: name}
	return customer.Orders + 1
}

// TODO (шаг 1.2): создай внутри функции Customer с именем name
// и верни указатель на него.
func newCustomer(name string) *Customer {
	customer := Customer{Name: name}
	return &customer
}

func step1() {
	fmt.Println("--- Шаг 1 ---")

	// TODO (шаг 1.1): создай клиента, напечатай его адрес через %p.
	customer := Customer{}
	fmt.Printf("%p\n", &customer)
	// Вызови countByValue, напечатай Orders.
	countByValue(customer)
	fmt.Println(customer.Orders)
	// Вызови countByPointer, напечатай Orders.
	countByPointer(&customer)
	fmt.Println(customer.Orders)

	// TODO (шаг 1.2): вызови localCustomer и newCustomer, напечатай результаты.
	l := localCustomer("Ivan")
	fmt.Printf("%d\n", l)
	p := newCustomer("Sasha")
	fmt.Printf("%+v\n", p)
}

// ---------- Шаг 2. Массив и слайс ----------

// TODO (шаг 2.2): напечатай имя, len, cap и адрес массива, на который смотрит слайс.
// Адрес массива: unsafe.SliceData(s), печатается через %p.
func describe(name string, s []string) {
	fmt.Printf("Имя: %s\n", name)
	fmt.Printf("Длина: %d\n", len(s))
	fmt.Printf("Cap: %d\n", cap(s))
	fmt.Printf("Адрес: %p\n", unsafe.SliceData(s))
}

func step2() {
	fmt.Println("--- Шаг 2 ---")

	// TODO (шаг 2.1): создай массив из 3 строк ([3]string) и скопируй его в другую переменную.
	arr1 := [3]string{"One", "Two", "Three"}
	arr2 := arr1
	arr2[0] = "One_Modified"
	// Поменяй в копии первый элемент. Напечатай обе переменные.
	fmt.Println(arr1)
	fmt.Println(arr2)
	// Потом сделай то же самое со слайсом из 3 строк ([]string).

	sl1 := []string{"One", "Two", "Three"}
	sl2 := sl1
	sl2[0] = "One_Modified"
	fmt.Println(sl1)
	fmt.Println(sl2)
	// TODO (шаг 2.1): напечатай unsafe.Sizeof для:
	//   - массива [3]string и массива [100]string;
	//   - слайса из 3 строк и слайса из 100 строк (make([]string, 100)).

	arrSize3 := [3]string{}
	arrSize100 := [100]string{}
	fmt.Println(unsafe.Sizeof(arrSize3))
	fmt.Println(unsafe.Sizeof(arrSize100))

	sliceSize3 := make([]string, 3)
	sliceSize100 := make([]string, 100)
	fmt.Println(unsafe.Sizeof(sliceSize3))
	fmt.Println(unsafe.Sizeof(sliceSize100))

	// TODO (шаг 2.2): создай слайс categories из 5 строк.

	categories := []string{"Cat1", "Cat2", "Cat3", "Cat4", "Cat5"}

	// Вызови describe для:
	//   - categories;
	//   - same := categories;
	//   - part := categories[1:3];
	//   - grown := append(categories, "music").
	describe("categories", categories)
	same := categories
	describe("same", same)
	part := categories[1:3]
	describe("part", part)
	grown := append(categories, "music")
	describe("grown", grown)
}

// ---------- Шаг 3. Предвыделение памяти ----------

// fillNoPrealloc собирает слайс из n чисел, не зная размера заранее.
func fillNoPrealloc(n int) []int {
	var result []int
	for i := 0; i < n; i++ {
		result = append(result, i)
	}
	return result
}

// TODO (шаг 3.1): собери такой же слайс из n чисел,
// но выдели память под него один раз, до цикла.
func fillPrealloc(n int) []int {
	var result = make([]int, 0, n)
	for i := 0; i < n; i++ {
		result = append(result, i)
	}
	return result
}

// TODO (шаг 3.2): добавляй в слайс n чисел через append и считай,
// сколько раз за это время изменилась ёмкость (cap). Верни это число.
func countGrowths(n int) int {
	var result []int
	growths := 0
	for i := 0; i < n; i++ {
		oldCap := cap(result)
		result = append(result, i)
		if cap(result) != oldCap {
			growths++
		}
	}
	return growths
}

// measure уже готова, менять её не нужно.
// Она вызывает fill(n) несколько раз (rounds) и печатает средние значения
// на один вызов: сколько было выделений памяти в куче (аллокаций),
// сколько байт выделено и сколько времени это заняло.
func measure(name string, n int, rounds int, fill func(int) []int) {
	runtime.GC()

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()

	total := 0
	for i := 0; i < rounds; i++ {
		total += len(fill(n))
	}

	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)

	r := uint64(rounds)
	fmt.Printf("%-18s n=%-8d собрано=%-8d аллокаций=%-3d байт=%-9d время=%v\n",
		name,
		n,
		total/rounds,
		(after.Mallocs-before.Mallocs)/r,
		(after.TotalAlloc-before.TotalAlloc)/r,
		elapsed/time.Duration(rounds),
	)
}

func step3() {
	fmt.Println("--- Шаг 3 ---")

	measure("без предвыделения", 100, 100000, fillNoPrealloc)
	measure("с предвыделением", 100, 100000, fillPrealloc)

	measure("без предвыделения", 1000000, 20, fillNoPrealloc)
	measure("с предвыделением", 1000000, 20, fillPrealloc)

	fmt.Println("ёмкость менялась раз:", countGrowths(100), "для n=100")
	fmt.Println("ёмкость менялась раз:", countGrowths(1000000), "для n=1000000")
}

func main() {
	step1()
	step2()
	step3()
}
