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

func TestRacer(t *testing.T)  {
	t.Run("Compare the speeds of the Server, returning the url of the fastest ", func(t *testing.T) {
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
	})

	t.Run("return an error if the server doesn't respond in 10s", func(t *testing.T) {
		serverA := makeDelayedServer( 20 * time.Millisecond)
		serverB :=  makeDelayedServer(0 * time.Millisecond)

		defer serverA.Close()
		defer serverB.Close()

		_, err := Racer(serverA.URL, serverB.URL)

		if err == nil {
			t.Error("expected an error but didn't get one")
		}

	})
}


// select

//     Helps you wait on multiple channels.

//     Sometimes you'll want to include time.After in one of your cases to prevent your system blocking forever.

// httptest

//     A convenient way of creating test servers so you can have reliable and controllable tests.

//     Uses the same interfaces as the "real" net/http servers which is consistent and less for you to learn.