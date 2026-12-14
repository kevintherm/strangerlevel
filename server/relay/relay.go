// Package relay is the TURN relay built into the binary. Video goes phone
// to phone; when two phones can't reach each other (strict NAT, many mobile
// networks), it goes through here instead, still encrypted end to end by
// WebRTC, so the relay never sees it.
package relay

import (
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/pion/turn/v4"

	"app/realtime"
)

// Login is how long a relay login lasts. A call that outlives it loses the
// relay when its allocation next refreshes.
const Login = 6 * time.Hour

// Config says where the relay listens and how phones reach it.
type Config struct {
	PublicIP string // the server's public address: relayed video goes there
	Host     string // the name or address phones use for it; the public IP if empty
	Port     int    // UDP port phones talk to the relay on
	MinPort  int    // the UDP range relayed video uses
	MaxPort  int
	Secret   string // signs the short-lived logins
}

// Relay is a running TURN server.
type Relay struct {
	srv    *turn.Server
	stun   string
	turn   string
	secret string
}

// Start listens on the relay's port.
func Start(c Config) (*Relay, error) {
	ip := net.ParseIP(c.PublicIP)
	if ip == nil {
		return nil, fmt.Errorf("relay: %q is not an IP address", c.PublicIP)
	}
	conn, err := net.ListenPacket("udp4", "0.0.0.0:"+strconv.Itoa(c.Port))
	if err != nil {
		return nil, err
	}
	srv, err := turn.NewServer(turn.ServerConfig{
		Realm:       "strangerlevel",
		AuthHandler: turn.LongTermTURNRESTAuthHandler(c.Secret, nil),
		PacketConnConfigs: []turn.PacketConnConfig{{
			PacketConn: conn,
			RelayAddressGenerator: &turn.RelayAddressGeneratorPortRange{
				RelayAddress: ip, Address: "0.0.0.0",
				MinPort: uint16(c.MinPort), MaxPort: uint16(c.MaxPort),
			},
			PermissionHandler: Public,
		}},
	})
	if err != nil {
		conn.Close()
		return nil, err
	}
	host := c.Host
	if host == "" {
		host = c.PublicIP
	}
	addr := net.JoinHostPort(host, strconv.Itoa(c.Port))

	return &Relay{srv: srv, stun: "stun:" + addr, turn: "turn:" + addr + "?transport=udp", secret: c.Secret}, nil
}

// ICE is where a phone on a call may reach the relay, with a fresh login.
func (r *Relay) ICE(user string) []realtime.ICE {
	name, pass, err := turn.GenerateLongTermTURNRESTCredentials(r.secret, user, Login)
	if err != nil {
		return []realtime.ICE{{URLs: []string{r.stun}}}
	}

	return []realtime.ICE{
		{URLs: []string{r.stun}},
		{URLs: []string{r.turn}, Username: name, Credential: pass},
	}
}

func (r *Relay) Close() error {
	return r.srv.Close()
}

// Public lets the relay pass video only to addresses on the internet, never
// into the server's own network.
func Public(_ net.Addr, peer net.IP) bool {
	return peer.IsGlobalUnicast() && !peer.IsPrivate() && !peer.IsLoopback()
}
