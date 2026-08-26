package id

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

var counter atomic.Uint64

func New(prefix string, now time.Time) string {
	next := counter.Add(1)
	clean := strings.TrimSpace(prefix)
	if clean == "" {
		clean = "cf"
	}
	return fmt.Sprintf("%s-%s-%04d", clean, now.UTC().Format("20060102"), next)
}

