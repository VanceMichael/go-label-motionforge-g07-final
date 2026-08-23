package worker

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestTask0030StopRunsFinalizationHookAfterWorkerExit(t *testing.T) {
	var ticks atomic.Int32
	var finalized atomic.Int32
	runtime, err := NewRuntime("task0030", time.Millisecond, func(context.Context) error {
		ticks.Add(1)
		return nil
	}, func(context.Context) error {
		finalized.Add(1)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for ticks.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if err := runtime.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	if finalized.Load() != 1 {
		t.Fatalf("worker stop skipped finalization hook; ticks=%d finalized=%d", ticks.Load(), finalized.Load())
	}
}
