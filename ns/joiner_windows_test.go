package ns

import (
	"errors"
	"testing"
	"time"
)

type failingJoiner struct{ err error }

func (j failingJoiner) Revert() error { return nil }

func (j failingJoiner) Run(func() (interface{}, error)) (interface{}, error) { return nil, j.err }

func TestRunFuncUsesNewJoiner(t *testing.T) {
	injected := errors.New("injected joiner failure")
	orig := NewJoiner
	t.Cleanup(func() { NewJoiner = orig })
	NewJoiner = func(string, time.Duration) (JoinerInterface, error) { return failingJoiner{err: injected}, nil }

	ran := false
	_, err := RunFunc(func() (interface{}, error) { ran = true; return nil, nil }, 0)
	if !errors.Is(err, injected) {
		t.Fatalf("RunFunc error = %v, want the substituted joiner's error", err)
	}
	if ran {
		t.Fatal("RunFunc ran the function itself instead of through the substituted joiner")
	}
}

func TestRunFuncRunsTheFunction(t *testing.T) {
	result, err := RunFunc(func() (interface{}, error) { return "done", nil }, 0)
	if err != nil || result != "done" {
		t.Fatalf("RunFunc = %v, %v, want done, nil", result, err)
	}
}
