package selects

import (
	"fmt"
	"net/http"
	"time"
)

// func WebsiteRace(slowURL, fastURL string) (winner string) {
// 	startA := time.Now()
// 	http.Get(slowURL)
// 	aDuration := time.Since(startA)

// 	startB := time.Now()
// 	http.Get(fastURL)
// 	bDuration := time.Since(startB)

// 	if aDuration > bDuration {
// 		return slowURL
// 	}
// 	return fastURL
// }

func WebsiteRacer(a, b string) (winning string) {
	aDuration := measureResponseTime(a)
	bDuration := measureResponseTime(b)

	if aDuration > bDuration {
		return a
	}
	return b
}

func measureResponseTime(url string) time.Duration {
	startTime := time.Now()
	http.Get(url)
	return time.Since(startTime)
}

func Racer(a, b string) (winner string, error error) {
	select{
	case <- ping(a):
		return a, nil
	case <- ping(b):
		return b,nil
	case <- time.After(10 * time.Second):
		return "", fmt.Errorf("timed out waiting for %s and %s", a, b)
	}
}

func ping(url string) chan struct{} {
	ch := make(chan struct{})
	go func ()  {
		http.Get(url)
		close(ch)
	}()
	return ch
}