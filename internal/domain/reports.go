package domain

import (
	"slices"
)

func CountByStatus(orders []Order) map[Status]int {
	m := make(map[Status]int)
	if len(orders) == 0 {
		return m
	}
	for _, order := range orders {
		_, ok := m[order.Status()]
		if ok {
			m[order.Status()] += 1
		} else {
			m[order.Status()] = 1
		}
	}
	return m
}

func UniqueCategories(orders []Order) []string {
	m := make(map[string]bool)
	for _, order := range orders {
		m[order.Category()] = true
	}

	sl := make([]string, 0)
	for status, _ := range m {
		sl = append(sl, string(status))
	}
	slices.Sort(sl)
	return sl
}

type CustomerStats struct {
	Orders  int
	Revenue Money
}

func StatsByCustomer(orders []Order) map[string]CustomerStats {
	m := make(map[string]CustomerStats)

	for _, order := range orders {
		o, ok := m[order.Customer()]
		if !ok {
			m[order.Customer()] = CustomerStats{}
		}
		if order.IsPaid() {
			m[order.Customer()] = CustomerStats{Orders: o.Orders + 1, Revenue: o.Revenue + order.Amount()}
		} else {
			m[order.Customer()] = CustomerStats{Orders: o.Orders + 1, Revenue: o.Revenue}
		}
	}

	return m
}
