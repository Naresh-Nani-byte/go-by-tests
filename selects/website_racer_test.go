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
	slowServer := makeDelayedServer( 20 * time.Millisecond)
	fastServer :=  makeDelayedServer(0 * time.Millisecond)

	defer slowServer.Close()
	defer fastServer.Close()

	slowUrl := slowServer.URL
	fastaUrl := fastServer.URL
	
	want := fastaUrl
	got := WebsiteRacer(slowUrl, fastaUrl)

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func makeDelayedServer(delay time.Duration) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		w.WriteHeader(http.StatusOK)
	}))
}