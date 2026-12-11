package application

import "time"

type DateCache struct {
	// поля придумай сам
}

func NewDateCache() *DateCache

func (c *DateCache) Parse(s string) (time.Time, error)

func (c *DateCache) Len() int

func (c *DateCache) Hits() int
