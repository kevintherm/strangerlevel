//go:build spike

package spike

import (
	"net/http"
	"net/http/cookiejar"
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

// TestAChatOutlivesADeploy runs two copies of the app on one database, as
// deploy.sh does: the old one stops mid-chat, the phones move to the new
// one, and the chat carries on in the same room.
func TestAChatOutlivesADeploy(t *testing.T) {
	app := buildApp(t)
	old, base := app.run(t)

	var phones [2]*websocket.Conn
	var jars [2]http.CookieJar
	for i := range phones {
		jars[i], _ = cookiejar.New(nil)
		mustGet(t, &http.Client{Jar: jars[i]}, base+"/online")
		phones[i], _ = dial(t, base, jars[i])
		send(t, phones[i], `{"t":"find"}`)
	}
	read(t, phones[0]) // waiting
	room := read(t, phones[0])["room"]
	read(t, phones[1])
	send(t, phones[0], `{"t":"say","id":"a1","text":"jangan pergi ya"}`)
	read(t, phones[0])

	_, next := app.run(t)
	old.Process.Signal(syscall.SIGTERM)
	for _, p := range phones {
		for read(t, p)["t"] != "reconnect" {
		}
	}

	for i := range phones {
		phones[i], _ = dial(t, next, jars[i])
		got := read(t, phones[i])
		if got["t"] != "room" || got["room"] != room || got["turns"] != 1.0 {
			t.Fatalf("phone %d after the deploy: %v, want room %v", i, got, room)
		}
	}
	send(t, phones[1], `{"t":"resume","after":0}`)
	if got := read(t, phones[1]); got["text"] != "jangan pergi ya" {
		t.Fatalf("replayed %v", got)
	}
	t.Logf("room %v carried over to the new copy", room)
}

type app struct{ dir, bin, key string }

func buildApp(t *testing.T) app {
	dir := t.TempDir()
	bin := filepath.Join(dir, "app")
	if out, err := exec.Command("go", "build", "-o", bin, "../..").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	key, err := exec.Command(bin, "key:generate", "--show").Output()
	if err != nil {
		t.Fatalf("key: %v", err)
	}

	return app{dir: dir, bin: bin, key: strings.TrimSpace(string(key))}
}

// run migrates the shared database and starts one more copy of the app.
func (a app) run(t *testing.T) (*exec.Cmd, string) {
	port := freePort(t)
	env := append(os.Environ(),
		"APP_ENV=production", "APP_KEY="+a.key,
		"DATABASE_URL=sqlite:"+filepath.Join(a.dir, "db.sqlite"),
		"SERVER_PORT="+strconv.Itoa(port), "SERVER_SHUTDOWN_TIMEOUT=20",
		"APP_URL=http://127.0.0.1:"+strconv.Itoa(port),
		"SESSION_DRIVER=cookie", "CACHE_STORE=memory", "QUEUE_CONNECTION=sync",
	)
	migrate := exec.Command(a.bin, "migrate", "--force")
	migrate.Dir, migrate.Env = a.dir, env
	if out, err := migrate.CombinedOutput(); err != nil {
		t.Fatalf("migrate: %v\n%s", err, out)
	}

	cmd := exec.Command(a.bin)
	cmd.Dir, cmd.Env = a.dir, env
	if testing.Verbose() {
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill() })

	base := "http://127.0.0.1:" + strconv.Itoa(port)
	for range 100 {
		if res, err := http.Get(base + "/up"); err == nil && res.StatusCode == 200 {
			return cmd, base
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("server never came up")
	return nil, ""
}
