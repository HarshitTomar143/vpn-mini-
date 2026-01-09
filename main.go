package main



func main() {
	cfg := parseConfig()

	switch cfg.Mode {
	case ModeClient:
		runClient()
	case ModeServer:
		runServer()
	default:
		panic("unknown mode")
	}
}

// func testCrypto() {
// 	aead, err := newAEAD()
// 	if err != nil {
// 		panic(err)
// 	}

// 	rp := &ReplayProtector{}

// 	plaintext := []byte("hello vpn")

// 	packet, err := encryptPacket(aead, DirClientToServer, 1, plaintext)
// 	if err != nil {
// 		panic(err)
// 	}

// 	_, out, err := decryptPacket(aead, rp, packet)
// 	if err != nil {
// 		panic(err)
// 	}

// 	fmt.Println(string(out))
// }
