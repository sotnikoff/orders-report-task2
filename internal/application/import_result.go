package application

import "ordersreport/internal/domain"

type ImportResult struct {
	Accepted []domain.Order
	Rejected []string
}

func (r *ImportResult) AddAccepted(order domain.Order) {
	r.Accepted = append(r.Accepted, order)
}

func (r *ImportResult) AddRejected(reason string) {
	r.Rejected = append(r.Rejected, reason)
}

func AppendLine(lines []string, line string) []string {
	return append(lines, line)
}
