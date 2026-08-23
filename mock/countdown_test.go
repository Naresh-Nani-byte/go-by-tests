package main

import (
	"bytes"
	"testing"
)

func TestCountDown(t *testing.T){
	t.Run("let's print the 3, 2, 1 and Go!", func(t *testing.T) {
		buffer := &bytes.Buffer{}
		sleepy := &SleepySpy{}
		CountDown(buffer, sleepy)
		got := buffer.String()
		want := `3
2
1
Go!`
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}

		if sleepy.Calls != 3 {
			t.Errorf("not enough calls to sleeper, want 3 got %d", sleepy.Calls)
		}
	})
}