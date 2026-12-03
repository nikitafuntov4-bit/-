package notifier_test

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bookinghub/internal/notifier"
)

func TestHubBroadcast(t *testing.T) {
	hub := notifier.NewHub()
	srv := httptest.NewServer(hub)
	defer srv.Close()

	resp, err := http.Get(srv.URL) //nolint:gosec
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	br := bufio.NewReader(resp.Body)

	readLine := func() string {
		_ = resp
		c := make(chan string, 1)
		go func() {
			s, _ := br.ReadString('\n')
			c <- s
		}()
		select {
		case s := <-c:
			return s
		case <-time.After(3 * time.Second):
			return "<timeout>"
		}
	}

	if got := readLine(); got != "data: connected\n" {
		t.Fatal("handshake:", got)
	}
	readLine() // пустая строка после handshake
	hub.Broadcast("booking.created")
	for {
		got := readLine()
		if got == "data: booking.created\n" {
			break
		}
		if got == "<timeout>" || got == "" {
			t.Fatal("broadcast не доставлен, got:", got)
		}
	}
}
