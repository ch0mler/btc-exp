package blockchain

import (
	"btc_exp/internal/utils"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"

	"github.com/btcsuite/btcd/btcutil"
)

func ReadNextBlock(xr *utils.XORReader) (*btcutil.Block, error) {
	blockPtr := &btcutil.Block{}
	var err error

	// Read the magic header for blocks using XORReader
	var magic [4]byte
	_, err = xr.Read(magic[:])
	if err == io.EOF {
		// nothing left in the file to read
		return blockPtr, err
	} else if err != nil {
		fmt.Printf("Error reading magic bytes: %v\n", err)
		return blockPtr, err
	}

	// Read the block size using XORReader
	var blockSize uint32
	err = binary.Read(xr, binary.LittleEndian, &blockSize)
	if err != nil {
		fmt.Printf("Error reading block size: %v\n", err)
		return blockPtr, err
	}

	if utils.DebugMode() {
		fmt.Printf("Found block of size %d with header %x\n", blockSize, magic)
	}

	// Read the block data
	blockData := make([]byte, blockSize)
	_, err = xr.Read(blockData)
	if err != nil {
		fmt.Printf("Error reading block data: %v\n", err)
		return blockPtr, err
	}

	blockPtr, err = btcutil.NewBlockFromBytes(blockData)
	if err != nil {
		fmt.Printf("Error deserializing block: %v\n", err)
		return blockPtr, err
	}

	return blockPtr, nil
}

func PrintBlock(block *btcutil.Block) {
	fmt.Printf("Block Hash: %s\n", block.Hash())
	fmt.Printf("Height: %d\n", block.Height())

	msgBlock := block.MsgBlock()
	fmt.Printf("Version: %d\n", msgBlock.Header.Version)
	fmt.Printf("Previous Block: %s\n", msgBlock.Header.PrevBlock)
	fmt.Printf("Merkle Root: %s\n", msgBlock.Header.MerkleRoot)
	fmt.Printf("Timestamp: %s\n", msgBlock.Header.Timestamp)
	fmt.Printf("Bits: %d\n", msgBlock.Header.Bits)
	fmt.Printf("Nonce: %d\n", msgBlock.Header.Nonce)

	fmt.Printf("Number of Transactions: %d\n", len(block.Transactions()))
	PrintBlockTransactions(block)
}

func PrintBlockTransactions(block *btcutil.Block) {
	// Print transaction details
	for i, tx := range block.Transactions() {
		txHash := tx.Hash()
		fmt.Printf("  Transaction %d: %s\n", i+1, txHash)
		for j, txIn := range tx.MsgTx().TxIn {
			fmt.Printf("    Input %d: %s\n", j+1, txIn.PreviousOutPoint)
		}
		for j, txOut := range tx.MsgTx().TxOut {
			fmt.Printf("    Output %d: %d satoshis\n", j+1, txOut.Value)
			fmt.Printf("      Script: %s\n", hex.EncodeToString(txOut.PkScript))
		}
	}
}
