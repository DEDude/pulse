package collectors

import "context"

type MemoryCollector struct{}

func NewMemoryCollector() *MemoryCollector {
	return &MemoryCollector{}
}

func (c *MemoryCollector) Run(ctx context.Context, out chan<- interface{}) error {
	<-ctx.Done()
	return ctx.Err()
}
