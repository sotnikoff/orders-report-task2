package textreport

import (
	"fmt"
	"ordersreport/internal/domain"
	"slices"
	"strings"
)

type PersonalStats struct {
	name          string
	customerStats domain.CustomerStats
}

func FormatCustomerReport(stats map[string]domain.CustomerStats) string {
	names := make([]string, 0, len(stats))
	var b strings.Builder

	for name := range stats {
		names = append(names, name)
	}

	slices.Sort(names)

	for i, name := range names {
		customerStats := stats[name]

		if i > 0 {
			b.WriteByte('\n')
		}

		fmt.Fprintf(&b, "%s: заказов %d, выручка %s",
			name, customerStats.Orders, customerStats.Revenue)
	}
	return b.String()
}

func ShortCustomerName(name string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	runes := []rune(name)
	if maxLen >= len(runes) {
		return string(runes)
	}
	runesSliced := runes[:maxLen]
	return string(runesSliced) + "..."
}
