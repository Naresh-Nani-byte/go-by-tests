package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

type Sleeper interface{
	Sleep()
}

type DefaultSleeper struct{}

type SleepySpy struct{
	Calls int
}

func (s *SleepySpy) Sleep() {
	s.Calls++
}

func main(){
	sleeper := &DefaultSleeper{}
	CountDown(os.Stdout, sleeper)
}

func CountDown(out io.Writer, sleeper Sleeper) {
	for i := 3; i>0; i--{
		fmt.Fprintln(out, i)
		sleeper.Sleep()
	}
	fmt.Fprint(out, "Go!")
}

func (d DefaultSleeper) Sleep() {
	time.Sleep(1 * time.Second)
}