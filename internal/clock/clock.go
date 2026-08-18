package clock

import "time"

type Clock interface {
	Now() time.Time
}

type RealClock struct{}

func (RealClock) Now() time.Time {
	return time.Now().UTC()
}

type FixedClock struct {
	Value time.Time
}

func (c FixedClock) Now() time.Time {
	return c.Value.UTC()
}

type SequenceClock struct {
	values []time.Time
	index  int
}

func NewSequenceClock(values ...time.Time) *SequenceClock {
	return &SequenceClock{values: append([]time.Time(nil), values...)}
}

func (c *SequenceClock) Now() time.Time {
	if len(c.values) == 0 {
		return time.Time{}
	}
	if c.index >= len(c.values) {
		return c.values[len(c.values)-1].UTC()
	}
	value := c.values[c.index].UTC()
	c.index++
	return value
}
