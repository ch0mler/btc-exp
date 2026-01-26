package blockchain

import (
	"btc_exp/internal/utils"
	"bytes"
	"encoding/binary"
	"io"
	"testing"
	"time"

	"github.com/btcsuite/btcd/wire"
)

// createMockBlockData creates a minimal valid block for testing
func createMockBlockData(t *testing.T) []byte {
	msgBlock := &wire.MsgBlock{
		Header: wire.BlockHeader{
			Version:   1,
			Timestamp: time.Now(),
			Bits:      0x207fffff,
			Nonce:     0,
		},
	}

	buf := new(bytes.Buffer)
	err := msgBlock.Serialize(buf)
	if err != nil {
		t.Fatalf("Failed to serialize mock block: %v", err)
	}
	return buf.Bytes()
}

// createMockBlockStream creates a byte stream with magic, blockSize, and block data
func createMockBlockStream(t *testing.T) []byte {
	blockData := createMockBlockData(t)
	blockSize := uint32(len(blockData))

	var buf bytes.Buffer

	// Write magic bytes (Bitcoin mainnet)
	magic := [4]byte{0xD9, 0xB4, 0xBE, 0xF9}
	buf.Write(magic[:])

	// Write block size (little endian)
	err := binary.Write(&buf, binary.LittleEndian, blockSize)
	if err != nil {
		t.Fatalf("Failed to write block size: %v", err)
	}

	// Write block data
	buf.Write(blockData)

	return buf.Bytes()
}

func TestReadNextBlock_ValidBlock(t *testing.T) {
	stream := createMockBlockStream(t)
	xorKey := []byte{0x00} // No XOR
	reader := utils.NewXORReader(bytes.NewReader(stream), xorKey)

	block, err := ReadNextBlock(reader)
	if err != nil {
		t.Fatalf("Unexpected error reading block: %v", err)
	}

	if block == nil {
		t.Fatal("Expected block to be non-nil")
	}
}

func TestReadNextBlock_EmptyStream(t *testing.T) {
	emptyStream := []byte{}
	xorKey := []byte{0x00}
	reader := utils.NewXORReader(bytes.NewReader(emptyStream), xorKey)

	_, err := ReadNextBlock(reader)
	if err != io.EOF {
		t.Fatalf("Expected EOF, got %v", err)
	}
}

func TestReadNextBlock_WithXORKey(t *testing.T) {
	stream := createMockBlockStream(t)
	xorKey := []byte{0xFF}

	// Apply XOR to stream
	xoredStream := make([]byte, len(stream))
	for i, b := range stream {
		xoredStream[i] = b ^ xorKey[i%len(xorKey)]
	}

	reader := utils.NewXORReader(bytes.NewReader(xoredStream), xorKey)
	block, err := ReadNextBlock(reader)
	if err != nil {
		t.Fatalf("Unexpected error reading XOR'd block: %v", err)
	}

	if block == nil {
		t.Fatal("Expected block to be non-nil")
	}
}
