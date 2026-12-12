package pool

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestProcess(t *testing.T) {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	const numWorkers = 1

	aggregate, _ := Run(ctx, numWorkers, jobs) // don't process jobs at all
	if reflect.DeepEqual(aggregate, Aggregate{}) {
		t.Fatal("Aggregate is empty")
	}
	expAggregate := Aggregate{
		Files:     13,
		Parsed:    12,
		Skipped:   1,
		PerWorker: map[int]int{1: 12},
		// PerWorker can be compared by key:value only for 1 worker
		// if workers > 1, the order reading for map is random
	}
	if aggregate.Files != expAggregate.Files {
		t.Fatalf(
			"Unexpected num of processed files, want: %d, got: %d",
			expAggregate.Files, aggregate.Files,
		)
	}
	if aggregate.Parsed != expAggregate.Parsed {
		t.Errorf(
			"Unexpected num of parsed files, want: %d, got: %d",
			expAggregate.Parsed, aggregate.Parsed,
		)
	}
	if aggregate.Skipped != expAggregate.Skipped {
		t.Errorf(
			"Unexpected num of skipped files, want: %d, got: %d",
			expAggregate.Skipped, aggregate.Skipped,
		)
	}
	if len(aggregate.PerWorker) != len(expAggregate.PerWorker) {
		t.Errorf(
			"Unexpected len for 'PerWorker' map, want: %d, got: %d",
			len(expAggregate.PerWorker), len(aggregate.PerWorker),
		)
	}
	t.Log(aggregate.PerWorker)
	for k, v := range aggregate.PerWorker {
		if val, ok := expAggregate.PerWorker[k]; ok {
			if val != v {
				t.Errorf(
					"Unexpected val of parsed files for worker %d, want: %d, got: %d",
					k, val, v,
				)
			}
		} else {
			t.Errorf(
				"No such a note about worker %d in aggregate.PerWorker",
				k,
			)
		}
	}
}
