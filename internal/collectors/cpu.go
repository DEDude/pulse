package collectors

import "context"

// CPUCollector samples CPU metrics and sends them downstream.
type CPUCollector struct{}

func NewCPUCollector() *CPUCollector {
	return &CPUCollector{}
}

func (c *CPUCollector) Run(ctx context.Context, out chan<- interface{}) error {
	<-ctx.Done()
	return ctx.Err()
}
