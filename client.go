package main

import (
	"fmt"
)

func runClient() {
	fmt.Println("[client] starting")

	// Create TUN
	tun, err := createTun("tun0")
	if err != nil {
		panic(err)
	}

	// Crypto
	aead, err := newAEAD()
	if err != nil {
		panic(err)
	}

	// UDP receiver (from server)
	receiver, err := newUDPReceiver(":51821")
	if err != nil {
		panic(err)
	}

	// UDP sender (to server)
	sender, serverPeer, err := newUDPSenderTo("65.2.127.131:51820")
	if err != nil {
		panic(err)
	}

	// Initial handshake
	hello := []byte("HELLO")
	packet, _ := encryptPacket(aead, DirClientToServer, 1, hello)
	sender.SendTo(packet, serverPeer)

	// UDP -> TUN
	go udpToTun(tun, aead, receiver)

	// TUN -> UDP (client has fixed peer)
	tunToUDPClient(tun, aead, sender, serverPeer)
}


