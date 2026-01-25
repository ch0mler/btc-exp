package utils

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type XORReader struct {
	reader io.Reader
	key    []byte
	pos    int
}

func NewXORReader(r io.Reader, key []byte) *XORReader {
	return &XORReader{
		reader: r,
		key:    key,
		pos:    0,
	}
}

func (xr *XORReader) Read(p []byte) (int, error) {
	n, err := xr.reader.Read(p)
	if err != nil {
		return n, err
	}

	keyLen := len(xr.key)
	if keyLen == 0 {
		return n, nil
	}

	for i := 0; i < n; i++ {
		p[i] ^= xr.key[xr.pos%keyLen]
		xr.pos++
	}

	return n, nil
}

// https://learnmeabitcoin.com/technical/block/blkdat/#xor
// blocks are now stored as XOR-encrypted files on disk rather than plaintext
// but the key is stored in a local xor.dat file to make decryption easy
func DetermineXorFromBlockFile(path string) []byte {
	var xorKey []byte

	blockDir := filepath.Dir(path)
	xorPath := filepath.Join(blockDir, "xor.dat")

	// Check if the provided path is valid
	if path == "" {
		fmt.Println("Error: Provided path is empty")
		return xorKey
	}

	// Ensure the file exists before attempting to read
	if _, err := os.Stat(xorPath); os.IsNotExist(err) {
		fmt.Printf("Error: XOR key file does not exist at path '%s'\n", xorPath)
		return xorKey
	}

	// Attempt to read the XOR key file
	xorKey, err := os.ReadFile(xorPath)
	if err != nil {
		fmt.Printf("Problem reading XOR key from path '%s': %v\n", xorPath, err)
		return []byte{0}
	}

	if DebugMode() {
		fmt.Printf("Read XOR key as %x\n", xorKey)
	}
	// Use the entire content of the XOR key file
	return xorKey
}
