package relay_test

import (
	"net"
	"testing"

	"github.com/pion/turn/v4"

	"app/relay"
)

func TestTheRelayOnlyReachesTheInternet(t *testing.T) {
	for addr, want := range map[string]bool{
		"203.0.113.7": true, "10.0.0.5": false, "192.168.1.2": false,
		"127.0.0.1": false, "169.254.169.254": false, "0.0.0.0": false,
	} {
		if got := relay.Public(nil, net.ParseIP(addr)); got != want {
			t.Errorf("%s: %v, want %v", addr, got, want)
		}
	}
}

func TestAPhoneCanAllocateWithItsLogin(t *testing.T) {
	r, err := relay.Start(relay.Config{PublicIP: "127.0.0.1", Port: 34780, MinPort: 50100, MaxPort: 50110, Secret: "s"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ice := r.ICE("call")
	if len(ice) != 2 || ice[1].Username == "" {
		t.Fatalf("ice: %+v", ice)
	}

	for user, pass := range map[string]string{ice[1].Username: ice[1].Credential, "9999999999:call": "wrong"} {
		conn, err := net.ListenPacket("udp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		c, err := turn.NewClient(&turn.ClientConfig{
			STUNServerAddr: "127.0.0.1:34780", TURNServerAddr: "127.0.0.1:34780",
			Conn: conn, Username: user, Password: pass, Realm: "strangerlevel",
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Listen(); err != nil {
			t.Fatal(err)
		}
		relayed, err := c.Allocate()
		if ok := pass != "wrong"; ok != (err == nil) {
			t.Fatalf("allocate as %s: %v", user, err)
		}
		if relayed != nil {
			relayed.Close()
		}
		c.Close()
		conn.Close()
	}
}
