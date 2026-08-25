package selects

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestWebsiteRace(t *testing.T)  {
	t.Run("Let's test the two websites", func(t *testing.T) {
		slowURL := "http://www.facebook.com"
		fastURL := "http://www.quii.dev"

		want := fastURL
		got := WebsiteRacer(slowURL, fastURL)

		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

// lets use the  net/http/httptest from standard library 
func TestWebsiteRacer(t *testing.T)  {
	slowServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))

	fastServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//time.Sleep(20 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))

	slowUrl := slowServer.URL
	fastaUrl := fastServer.URL
	
	want := fastaUrl
	got := WebsiteRacer(slowUrl, fastaUrl)

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// func makeDelayedServer(delay time.Duration) *http.Server {
	
// }