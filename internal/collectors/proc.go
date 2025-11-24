package collectors

import "context"

type ProcessCollector struct{}

func NewProcessCollector() *ProcessCollector {
	return &ProcessCollector{}
}

func (c *ProcessCollector) Run(ctx context.Context, out chan<- interface{}) error {
	<-ctx.Done()
	return ctx.Err()
}
