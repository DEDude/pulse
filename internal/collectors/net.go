package collectors

import "context"

type NetworkCollector struct{}

func NewNetworkCollector() *NetworkCollector {
	return &NetworkCollector{}
}

func (c *NetworkCollector) Run(ctx context.Context, out chan<- interface{}) error {
	<-ctx.Done()
	return ctx.Err()
}
