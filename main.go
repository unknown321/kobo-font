package main

import (
	"bytes"
	"compress/zlib"
	"crypto/aes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
)

var key = []byte{0x5f, 0x5a, 0x4e, 0x39, 0x51, 0x48, 0x61, 0x73, 0x68, 0x44, 0x61, 0x74, 0x61, 0x31, 0x34, 0x64}

func DecryptAes128Ecb(data, key []byte) []byte {
	cipher, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}

	pad := aes.BlockSize - len(data)%aes.BlockSize
	decrypted := make([]byte, len(data)+pad)

	cipher.Decrypt(decrypted, data)

	for bs, be := 0, aes.BlockSize; bs < len(data); bs, be = bs+aes.BlockSize, be+aes.BlockSize {
		if be > len(data) {
			block := make([]byte, aes.BlockSize)
			copy(block, data[bs:len(data)])
			cipher.Decrypt(decrypted[bs:be], block)
			return decrypted
		}

		cipher.Decrypt(decrypted[bs:be], data[bs:be])
	}

	return decrypted
}

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("KOBO TTF decoder\n")
		fmt.Printf("Usage:\n")
		fmt.Printf("\t%s <filename>\n", os.Args[0])
		os.Exit(1)
	}

	fName := os.Args[1]
	data, err := os.ReadFile(fName)
	if err != nil {
		panic(err)
	}

	encByte := data[2]

	data = data[3:]
	var rawData []byte
	var length uint32

	if encByte == byte('E') {
		res := DecryptAes128Ecb(data, key[:])
		length = binary.BigEndian.Uint32(res)
		rawData = res[4:]
	} else {
		length = binary.BigEndian.Uint32(data)
		rawData = data[4:]
	}

	r, err := zlib.NewReader(bytes.NewBuffer(rawData))
	if err != nil {
		panic(err)
	}
	un, err := io.ReadAll(r)
	if err != nil {
		panic(err)
	}

	outName := strings.TrimSuffix(fName, ".ttf") + "_converted.ttf"
	fmt.Printf("Converted to %s\n", outName)

	if err = os.WriteFile(outName, un[0:length], 0644); err != nil {
		panic(err)
	}
}
