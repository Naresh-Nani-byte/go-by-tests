package selects

import "testing"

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