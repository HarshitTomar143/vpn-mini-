package main

import (
	"os"
	"net"
	"fmt"
	"crypto/cipher"
)

//
// UDP → TUN (common for client + server)
//

func udpToTun(
	tun *os.File,
	aead cipher.AEAD,
	receiver *UDPReceiver,
) {
	buf := make([]byte, 2048)
	rp := &ReplayProtector{}

	for {
		n, _, err := receiver.Receive(buf)
		if err != nil {
			continue
		}

		_, plaintext, err := decryptPacket(aead, rp, buf[:n])
		if err != nil {
			continue
		}

		tun.Write(plaintext)
	}
	fmt.Println("[client] UDP -> TUN packet")

}

//
// TUN → UDP (SERVER SIDE)
//

func tunToUDP(
	tun *os.File,
	aead cipher.AEAD,
	sender *UDPSender,
	receiver *UDPReceiver,
) {
	buf := make([]byte, 2000)
	counter := uint64(1)

	for {
		n, err := tun.Read(buf)
		if err != nil {
			continue
		}

		packet, err := encryptPacket(
			aead,
			DirServerToClient,
			counter,
			buf[:n],
		)
		if err != nil {
			continue
		}

		peer := receiver.GetLastPeer()
		if peer != nil {
			sender.SendTo(packet, peer)
		}

		counter++
	}
}


// TUN -> UDP (CLIENT SIDE, fixed peer)
func tunToUDPClient(
	tun *os.File,
	aead cipher.AEAD,
	sender *UDPSender,
	serverPeer *net.UDPAddr,
) {
	buf := make([]byte, 2000)
	counter := uint64(1)

	for {
		n, err := tun.Read(buf)
		if err != nil {
			continue
		}

		packet, err := encryptPacket(
			aead,
			DirClientToServer,
			counter,
			buf[:n],
		)
		if err != nil {
			continue
		}

		sender.SendTo(packet, serverPeer)
		counter++
	}
}
