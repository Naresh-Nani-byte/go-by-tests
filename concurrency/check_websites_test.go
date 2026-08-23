package concurrency

import (
	"reflect"
	"testing"
	"time"
)

// a colleague has written a function, CheckWebsites, that checks the status of a list of URLs.

func mockWebsiteChecker(url string) bool {
	return url != "waat://furhurterwe.geds"
}


func TestCheckWebsites(t *testing.T)  {
	websites := []string{
		"http://google.com",
		"http://blog.gypsydave5.com",
		"waat://furhurterwe.geds",
	}	

	want := map[string]bool{
		"http://google.com":          true,
		"http://blog.gypsydave5.com": true,
		"waat://furhurterwe.geds":    false,
	}

	got := CheckWebsites(mockWebsiteChecker, websites)

	if !reflect.DeepEqual(want, got) {
		t.Fatalf("wanted %v, got %v", want, got)
	}
}

func BenchmarkCheckWebsiteChecker(b *testing.B) {
	urls := make([]string, 100)

	for i := 0; i < len(urls); i++ {
		urls[i] = "a url"
	}

	for b.Loop(){
		CheckWebsites(slowStubWebsiteChecker, urls)
	}
}

func slowStubWebsiteChecker(_ string) bool {
	time.Sleep(20 * time.Millisecond)
	return true
}

// goos: darwin
// goarch: arm64
// pkg: github.com/nareshpentala/go-by-tests/concurrency
// cpu: Apple M4 Max
// === RUN   BenchmarkCheckWebsiteChecker
// BenchmarkCheckWebsiteChecker
// BenchmarkCheckWebsiteChecker-14                1        2065629125 ns/op             368 B/op          4 allocs/op
// PASS
// ok      github.com/nareshpentala/go-by-tests/concurrency        2.863s
