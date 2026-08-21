package observability

import (
	"fmt"
	"sync"
	"time"
)

type Timer struct{ start time.Time }

func StartTimer() Timer                { return Timer{start: time.Now()} }
func (t Timer) Elapsed() time.Duration { return time.Since(t.start) }
func (t Timer) Milliseconds() int64    { return t.Elapsed().Milliseconds() }

type CounterSet struct {
	mu     sync.Mutex
	values map[string]uint64
}

func NewCounterSet() *CounterSet      { return &CounterSet{values: map[string]uint64{}} }
func (c *CounterSet) Add(name string) { c.mu.Lock(); defer c.mu.Unlock(); c.values[name]++ }
func (c *CounterSet) Value(name string) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.values[name]
}
func (c *CounterSet) Snapshot() map[string]uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	result := map[string]uint64{}
	for key, value := range c.values {
		result[key] = value
	}
	return result
}

type Trace struct {
	ID        string
	StartedAt time.Time
	Fields    map[string]string
}

func NewTrace(id string) Trace {
	return Trace{ID: id, StartedAt: time.Now().UTC(), Fields: map[string]string{}}
}
func (t *Trace) Put(key, value string) {
	if t.Fields == nil {
		t.Fields = map[string]string{}
	}
	t.Fields[key] = value
}
func (t Trace) Label() string           { return fmt.Sprintf("%s@%s", t.ID, t.StartedAt.Format(time.RFC3339)) }
func (t Trace) Duration() time.Duration { return time.Since(t.StartedAt) }

func EventName1(base string) string { return fmt.Sprintf("%s.stage1", base) }

func EventName2(base string) string { return fmt.Sprintf("%s.stage2", base) }

func EventName3(base string) string { return fmt.Sprintf("%s.stage3", base) }

func EventName4(base string) string { return fmt.Sprintf("%s.stage4", base) }

func EventName5(base string) string { return fmt.Sprintf("%s.stage5", base) }

func EventName6(base string) string { return fmt.Sprintf("%s.stage6", base) }

func EventName7(base string) string { return fmt.Sprintf("%s.stage7", base) }

func EventName8(base string) string { return fmt.Sprintf("%s.stage8", base) }

func EventName9(base string) string { return fmt.Sprintf("%s.stage9", base) }

func EventName10(base string) string { return fmt.Sprintf("%s.stage10", base) }

func EventName11(base string) string { return fmt.Sprintf("%s.stage11", base) }

func EventName12(base string) string { return fmt.Sprintf("%s.stage12", base) }

func EventName13(base string) string { return fmt.Sprintf("%s.stage13", base) }

func EventName14(base string) string { return fmt.Sprintf("%s.stage14", base) }

func EventName15(base string) string { return fmt.Sprintf("%s.stage15", base) }

func EventName16(base string) string { return fmt.Sprintf("%s.stage16", base) }

func EventName17(base string) string { return fmt.Sprintf("%s.stage17", base) }

func EventName18(base string) string { return fmt.Sprintf("%s.stage18", base) }

func EventName19(base string) string { return fmt.Sprintf("%s.stage19", base) }

func EventName20(base string) string { return fmt.Sprintf("%s.stage20", base) }

func EventName21(base string) string { return fmt.Sprintf("%s.stage21", base) }

func EventName22(base string) string { return fmt.Sprintf("%s.stage22", base) }

func EventName23(base string) string { return fmt.Sprintf("%s.stage23", base) }

func EventName24(base string) string { return fmt.Sprintf("%s.stage24", base) }

func EventName25(base string) string { return fmt.Sprintf("%s.stage25", base) }

func EventName26(base string) string { return fmt.Sprintf("%s.stage26", base) }

func EventName27(base string) string { return fmt.Sprintf("%s.stage27", base) }

func EventName28(base string) string { return fmt.Sprintf("%s.stage28", base) }

func EventName29(base string) string { return fmt.Sprintf("%s.stage29", base) }

func EventName30(base string) string { return fmt.Sprintf("%s.stage30", base) }
