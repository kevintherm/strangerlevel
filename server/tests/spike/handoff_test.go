//go:build spike

// Package spike runs the real binary to prove two things the realtime design
// depends on (run with: go test -tags spike -v ./tests/spike):
//
//  1. The WebSocket handler reads the encrypted device cookie.
//  2. On SIGTERM, Laravel's shutdown runs the hub's handoff while sockets are
//     still open, every phone is told to reconnect, and the process exits
//     quickly instead of waiting out SERVER_SHUTDOWN_TIMEOUT.
package spike

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestHandoffOnShutdown(t *testing.T) {
	base := startServer(t)

	// Two phones, each with its own device cookie.
	jar, _ := cookiejar.New(nil)
	web := &http.Client{Jar: jar}
	mustGet(t, web, base+"/online")
	jar2, _ := cookiejar.New(nil)
	mustGet(t, &http.Client{Jar: jar2}, base+"/online")

	first, hello1 := dial(t, base, jar)
	again, helloAgain := dial(t, base, jar)
	if hello1 == "" || hello1 != helloAgain {
		t.Fatalf("one cookie should give one decrypted device, got %q and %q", hello1, helloAgain)
	}
	t.Logf("device cookie decrypted in the raw handler: fingerprint %s", hello1)
	if got := read(t, first); got["t"] != "replaced" {
		t.Fatalf("the older tab should be replaced, got %v", got)
	}
	if _, _, err := first.Read(context.Background()); websocket.CloseStatus(err) != 4001 {
		t.Fatalf("the older tab should close with 4001, got %v", err)
	}
	first = again

	second, hello2 := dial(t, base, jar2)
	if hello2 == hello1 {
		t.Fatal("two cookies should be two devices")
	}

	send(t, first, `{"t":"ping"}`)
	if got := read(t, first); got["t"] != "pong" {
		t.Fatalf("want pong, got %v", got)
	}

	var online struct{ Online int }
	json.Unmarshal(mustGet(t, web, base+"/online"), &online)
	if online.Online != 2 {
		t.Fatalf("want 2 online, got %d", online.Online)
	}

	stopped := time.Now()
	server.Process.Signal(syscall.SIGTERM)

	for _, c := range []*websocket.Conn{first, second} {
		if got := read(t, c); got["t"] != "reconnect" {
			t.Fatalf("want reconnect, got %v", got)
		}
		_, _, err := c.Read(context.Background())
		if websocket.CloseStatus(err) != websocket.StatusServiceRestart {
			t.Fatalf("want close 1012 service restart, got %v", err)
		}
	}
	t.Logf("both phones told to reconnect %s after SIGTERM", time.Since(stopped).Round(time.Millisecond))

	server.Wait()
	took := time.Since(stopped)
	t.Logf("process exited %s after SIGTERM (shutdown timeout is 20s)", took.Round(time.Millisecond))
	if took > 5*time.Second {
		t.Fatalf("shutdown waited on the sockets: %s", took)
	}
}

var server *exec.Cmd

func startServer(t *testing.T) string {
	dir := t.TempDir()
	bin := filepath.Join(dir, "app")
	if out, err := exec.Command("go", "build", "-o", bin, "../..").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	key, err := exec.Command(bin, "key:generate", "--show").Output()
	if err != nil {
		t.Fatalf("key: %v", err)
	}

	port := freePort(t)
	server = exec.Command(bin)
	server.Dir = dir
	server.Env = append(os.Environ(),
		"APP_ENV=production", "APP_KEY="+strings.TrimSpace(string(key)),
		"DATABASE_URL=sqlite:"+filepath.Join(dir, "db.sqlite"),
		"SERVER_PORT="+strconv.Itoa(port), "SERVER_SHUTDOWN_TIMEOUT=20",
		"APP_URL=http://127.0.0.1:"+strconv.Itoa(port),
		"SESSION_DRIVER=cookie", "CACHE_STORE=memory", "QUEUE_CONNECTION=sync",
	)
	if testing.Verbose() {
		server.Stdout, server.Stderr = os.Stdout, os.Stderr
	}
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Process.Kill() })

	base := "http://127.0.0.1:" + strconv.Itoa(port)
	for range 100 {
		if res, err := http.Get(base + "/up"); err == nil && res.StatusCode == 200 {
			return base
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("server never came up")
	return ""
}

func dial(t *testing.T, base string, jar http.CookieJar) (*websocket.Conn, string) {
	u, _ := url.Parse(base)
	header := http.Header{}
	for _, c := range jar.Cookies(u) {
		header.Add("Cookie", c.String())
	}

	c, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(base, "http")+"/ws",
		&websocket.DialOptions{HTTPHeader: header})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}

	hello := read(t, c)
	device, _ := hello["device"].(string)
	return c, device
}

func send(t *testing.T, c *websocket.Conn, msg string) {
	if err := c.Write(context.Background(), websocket.MessageText, []byte(msg)); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, c *websocket.Conn) map[string]any {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, data, err := c.Read(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var m map[string]any
	json.Unmarshal(data, &m)
	return m
}

func mustGet(t *testing.T, c *http.Client, u string) []byte {
	res, err := c.Get(u)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("GET %s: %v %v", u, err, res)
	}
	defer res.Body.Close()
	var buf [1024]byte
	n, _ := res.Body.Read(buf[:])
	return buf[:n]
}

func freePort(t *testing.T) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}
