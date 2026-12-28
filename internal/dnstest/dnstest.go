// Package dnstest provides a DNS server for tests.
package dnstest

import (
	"net"
	"net/netip"
	"strings"
	"sync"
	"testing"
)

const (
	headerSize = 12
	typeA      = 1
)

// Server answers queries for A records and counts them.
type Server struct {
	// Addr is the address of the server with its port.
	Addr string

	mu      sync.Mutex
	records map[string]netip.Addr
	queries map[string]int
}

// New starts a server without records on a free port of the loopback address. It ends with the test.
func New(t *testing.T) *Server {
	t.Helper()

	conn, err := new(net.ListenConfig).ListenPacket(t.Context(), "udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	s := &Server{
		Addr:    conn.LocalAddr().String(),
		records: make(map[string]netip.Addr),
		queries: make(map[string]int),
	}

	var serving sync.WaitGroup

	serving.Go(func() { s.serve(conn) })
	t.Cleanup(func() {
		_ = conn.Close()

		serving.Wait()
	})

	return s
}

// Set adds or replaces the A record of name.
func (s *Server) Set(name, address string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.records[name] = netip.MustParseAddr(address)
}

// Queries returns how often the A record of name was requested.
func (s *Server) Queries(name string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.queries[name]
}

func (s *Server) serve(conn net.PacketConn) {
	buf := make([]byte, 512)

	for {
		n, client, err := conn.ReadFrom(buf)
		if err != nil {
			return
		}

		_, _ = conn.WriteTo(s.answer(buf[:n]), client)
	}
}

// answer turns a query with one question into its response.
func (s *Server) answer(query []byte) []byte {
	var labels []string

	pos := headerSize
	for query[pos] != 0 {
		length := int(query[pos])
		labels = append(labels, string(query[pos+1:pos+1+length]))
		pos += 1 + length
	}

	name := strings.Join(labels, ".")
	recordType := query[pos+2] // low byte
	end := pos + 5             // the root label, type and class

	s.mu.Lock()
	defer s.mu.Unlock()

	address, known := s.records[name]

	response := append([]byte{}, query[:end]...)
	response[2], response[3] = 0x81, 0x80 // a response, recursion available
	clear(response[6:headerSize])         // no records

	switch {
	case !known:
		response[3] |= 3 // NXDOMAIN
	case recordType == typeA:
		response[7] = 1 // one answer: the name of the question, A, IN, TTL 0, four bytes
		response = append(response, 0xc0, headerSize, 0, typeA, 0, 1, 0, 0, 0, 0, 0, 4)
		response = append(response, address.AsSlice()...)
	}

	if recordType == typeA {
		s.queries[name]++
	}

	return response
}
