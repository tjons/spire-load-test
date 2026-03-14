package spirecall

import (
	"context"
	"fmt"
	"log"

	"github.com/tjons/spire-load-test/pkg/harness"
	"github.com/tjons/spire-load-test/pkg/measurement"
)

var Calls = map[string]func(clientSet *harness.ClientSet) harness.Call{}

type call struct {
	clientSet    *harness.ClientSet
	status       harness.CallStatus
	err          error
	times        int
	completed    int
	recorder     *measurement.Capture
	runFunc      func(ctx context.Context) error
	name         string
	capabilities capabilitySet
}

func (c *call) Status() (harness.CallStatus, int) {
	return c.status, c.completed
}

func (c *call) WithTimes(times int) harness.Call {
	if !c.capabilities.Has(CapabilitySetTimes) {
		log.Default().Printf("Call does not support setting times, ignoring times value %d", times)
	}
	c.times = times
	return c
}

func (c *call) Succeeded() bool {
	return c.err == nil && c.status == harness.CallStatusCompleted
}

func (c *call) Message() string {
	if c.err != nil {
		return fmt.Sprintf("Call failed on attempt %d: %v\n%s", c.completed+1, c.err, c.recorder.Results())
	}
	return fmt.Sprintf("Call succeeded %d times\n%s", c.completed, c.recorder.Results())
}

func (c *call) Execute(ctx context.Context) {
	c.recorder = measurement.NewCapture(c.name)
	c.status = harness.CallStatusRunning
	for i := 0; i < c.times; i++ {
		c.recorder.Start()
		err := c.runFunc(ctx)
		c.recorder.Stop()
		if err != nil {
			c.err = err
			break
		}
		c.completed++
	}

	c.status = harness.CallStatusCompleted
}
