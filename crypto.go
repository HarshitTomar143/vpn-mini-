package main

import (
	"crypto/cipher"
	"crypto/sha256"
	"encoding/binary"
	"errors"

	"golang.org/x/crypto/chacha20poly1305"
)

const (
	Magic uint32 = 0xBEEFCAFE

	DirClientToServer = 0x01
	DirServerToClient = 0x02

	HeaderSize = 4 + 1 + 3 + 8
)

var preSharedKey = []byte("vpn-learning-psk-change-me")

func deriveKey(psk []byte) []byte {
	sum := sha256.Sum256(psk)
	return sum[:]
}

func writeHeader(buf []byte, dir byte, counter uint64) {
	binary.BigEndian.PutUint32(buf[0:4], Magic)
	buf[4] = dir
	binary.BigEndian.PutUint64(buf[8:16], counter)
}

func parseHeader(buf []byte) (byte, uint64, error) {
	if len(buf) < HeaderSize {
		return 0, 0, errors.New("packet too short")
	}

	if binary.BigEndian.Uint32(buf[0:4]) != Magic {
		return 0, 0, errors.New("bad magic")
	}

	dir := buf[4]
	counter := binary.BigEndian.Uint64(buf[8:16])

	return dir, counter, nil
}

func makeNonce(counter uint64) []byte {
	nonce := make([]byte, chacha20poly1305.NonceSize)
	binary.BigEndian.PutUint64(nonce[4:], counter)
	return nonce
}

func encryptPacket(
	aead cipher.AEAD,
	dir byte,
	counter uint64,
	plaintext []byte,
) ([]byte, error) {

	header := make([]byte, HeaderSize)
	writeHeader(header, dir, counter)

	nonce := makeNonce(counter)

	ciphertext := aead.Seal(
		nil,
		nonce,
		plaintext,
		header,
	)

	packet := append(header, ciphertext...)
	return packet, nil
}

type ReplayProtector struct {
	last uint64
}

func (r *ReplayProtector) Check(counter uint64) error {
	if counter <= r.last {
		return errors.New("replay detected")
	}
	r.last = counter
	return nil
}

func decryptPacket(
	aead cipher.AEAD,
	rp *ReplayProtector,
	packet []byte,
) (byte, []byte, error) {

	if len(packet) < HeaderSize {
		return 0, nil, errors.New("packet too short")
	}

	dir, counter, err := parseHeader(packet)
	if err != nil {
		return 0, nil, err
	}

	if err := rp.Check(counter); err != nil {
		return 0, nil, err
	}

	nonce := makeNonce(counter)

	plaintext, err := aead.Open(
		nil,
		nonce,
		packet[HeaderSize:],
		packet[:HeaderSize],
	)
	if err != nil {
		return 0, nil, err
	}

	return dir, plaintext, nil
}

func newAEAD() (cipher.AEAD, error) {
	key := deriveKey(preSharedKey)
	return chacha20poly1305.New(key)
}
