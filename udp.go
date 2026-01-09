package main

import (
	"errors"
	"net"
	"sync"
)

//
// UDP RECEIVER (learns peer)
//

type UDPReceiver struct {
	conn     *net.UDPConn
	lastPeer *net.UDPAddr
	mu       sync.Mutex
}

func newUDPReceiver(addr string) (*UDPReceiver, error) {
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, err
	}

	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		return nil, err
	}

	return &UDPReceiver{conn: conn}, nil
}

// Receive reads packet AND learns peer
func (r *UDPReceiver) Receive(buf []byte) (int, *net.UDPAddr, error) {
	n, peer, err := r.conn.ReadFromUDP(buf)
	if err != nil {
		return 0, nil, err
	}

	r.mu.Lock()
	r.lastPeer = peer
	r.mu.Unlock()

	return n, peer, nil
}

func (r *UDPReceiver) GetLastPeer() *net.UDPAddr {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lastPeer
}

//
// UDP SENDER
//

type UDPSender struct {
	conn *net.UDPConn
}

// SERVER sender (no fixed peer)
func newUDPSender() (*UDPSender, error) {
	conn, err := net.ListenUDP("udp", nil)
	if err != nil {
		return nil, err
	}
	return &UDPSender{conn: conn}, nil
}

// CLIENT sender (fixed server address)
func newUDPSenderTo(addr string) (*UDPSender, *net.UDPAddr, error) {
	peer, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, nil, err
	}

	conn, err := net.ListenUDP("udp", nil)
	if err != nil {
		return nil, nil, err
	}

	return &UDPSender{conn: conn}, peer, nil
}

func (s *UDPSender) SendTo(b []byte, peer *net.UDPAddr) error {
	if peer == nil {
		return errors.New("no peer available")
	}
	_, err := s.conn.WriteToUDP(b, peer)
	return err
}
