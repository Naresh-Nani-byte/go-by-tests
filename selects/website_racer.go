package selects

import (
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