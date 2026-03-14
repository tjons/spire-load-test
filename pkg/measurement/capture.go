package measurement

import (
	"fmt"
	"strings"
	"time"
)

func NewCapture(name string) *Capture {
	return &Capture{
		name: name,
	}
}

type Capture struct {
	currentStartTime time.Time
	totalTime        time.Duration
	times            []time.Duration
	name             string
}

func (c *Capture) Start() {
	c.currentStartTime = time.Now()
}

func (c *Capture) Stop() {
	if c.currentStartTime.IsZero() {
		return
	}

	duration := time.Since(c.currentStartTime)
	c.times = append(c.times, duration)
}

func (c *Capture) Results() string {
	var (
		totalTime                    time.Duration
		maxTime                      time.Duration
		minTime                      time.Duration
		averageTime                  time.Duration
		slowestRunNum, fastestRunNum int
	)
	for i, t := range c.times {
		if t > maxTime {
			maxTime = t
			slowestRunNum = i
		}
		if minTime == 0 || t < minTime {
			minTime = t
			fastestRunNum = i
		}

		totalTime += t
	}

	if len(c.times) > 0 {
		averageTime = totalTime / time.Duration(len(c.times))
	}

	b := strings.Builder{}
	b.WriteString("\n==========\nLoad Test Results:\n")
	b.WriteString(fmt.Sprintf("Ran %s %d times\n", c.name, len(c.times)))
	b.WriteString(fmt.Sprintf("Total Time: %s\n", totalTime))
	b.WriteString(fmt.Sprintf("Average time: %s\n", averageTime))
	b.WriteString(fmt.Sprintf("Average calls per second: %.2f\n", float64(len(c.times))/totalTime.Seconds()))
	b.WriteString(fmt.Sprintf("Slowest operation (#%d): %s\n", slowestRunNum, maxTime))
	b.WriteString(fmt.Sprintf("Fastest operation (#%d): %s\n", fastestRunNum, minTime))

	return b.String()
}
