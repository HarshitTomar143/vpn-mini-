package main

import "fmt"

func runServer() {
	fmt.Println("[server] starting")

	tun, err := createTun("tun0")
	if err != nil {
		panic(err)
	}

	aead, err := newAEAD()
	if err != nil {
		panic(err)
	}

	receiver, err := newUDPReceiver(":51820")
	if err != nil {
		panic(err)
	}

	sender, err := newUDPSender()
	if err != nil {
		panic(err)
	}

	go udpToTun(tun, aead, receiver)
	tunToUDP(tun, aead, sender, receiver)
}
