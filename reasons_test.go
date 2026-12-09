package main

import (
	"strings"
	"testing"
)

func TestDisconnectLogsClientCloseReason(t *testing.T) {
	s, addr := startRelay(t)
	c := join(t, addr, "alpha")
	c.conn.Write([]byte{0x88, 0x80 | 6, 1, 2, 3, 4, 0x03 ^ 1, 0xe8 ^ 2, 'b' ^ 3, 'y' ^ 4, 'e' ^ 1, '!' ^ 2})
	line := waitLog(t, s, "DISCONNECT name=\"alpha\"")
	if !strings.Contains(line, `reason="client_closed code=1000 bye!"`) || !strings.Contains(line, "last_state=never") {
		t.Fatalf("missing reason: %s", line)
	}
}

func TestDisconnectLogsMissedPong(t *testing.T) {
	s, addr := startRelay(t)
	join(t, addr, "alpha")
	s.heartbeat()
	s.heartbeat()
	line := waitLog(t, s, "DISCONNECT name=\"alpha\"")
	if !strings.Contains(line, "no_pong") {
		t.Fatalf("missing reason: %s", line)
	}
}

func TestDroppedBeforeHelloIsLogged(t *testing.T) {
	s, addr := startRelay(t)
	c := dial(t, addr)
	c.send(map[string]any{"type": "state"})
	line := waitLog(t, s, "NO_HELLO")
	if !strings.Contains(line, "hello required") {
		t.Fatalf("missing reason: %s", line)
	}
}

func TestTooManyConnectionsIsLogged(t *testing.T) {
	s, addr := startRelayWith(t, config{Port: 8787, MaxConnsPerIP: 1})
	join(t, addr, "alpha")
	dial(t, addr)
	if line := waitLog(t, s, "REJECT"); !strings.Contains(line, "too_many_connections") {
		t.Fatalf("missing reason: %s", line)
	}
}
