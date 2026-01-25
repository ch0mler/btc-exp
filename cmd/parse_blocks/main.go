package main

import (
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"btc_exp/internal/blockchain"
	"btc_exp/internal/utils"

	"github.com/btcsuite/btcd/btcutil"
)

var xorKey []byte

func readBlkFile(file *os.File) {

	// Wrap the file with the XORReader
	fmt.Printf("Reading blocks from %s\n", file.Name())
	xorReader := utils.NewXORReader(file, xorKey)

	block := &btcutil.Block{}
	var err error

	numBlocks := 0

	for {
		block, err = blockchain.ReadNextBlock(xorReader)
		if err == io.EOF {
			break
		} else if err != nil {
			fmt.Printf("Error reading next block! %s\n", err)
			break
		}
		numBlocks++

		if utils.DebugMode() {
			fmt.Printf("%d: %s (%s)\n", numBlocks, block.MsgBlock().Header.Timestamp, block.Hash())
			// blockchain.PrintBlock(block)
		}
	}
	fmt.Printf("Read %d blocks in the file\n", numBlocks)
}

func processFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("error opening file %s: %w", path, err)
	}
	defer file.Close()

	readBlkFile(file)
	return nil
}

func shouldProcessFile(path string, force bool) bool {
	if force {
		return true
	}
	matched, _ := filepath.Match("blk*.dat", filepath.Base(path))
	return matched
}

func main() {
	filePath := flag.String("file", "", "Path to a single block file to parse")
	dirPath := flag.String("dir", "", "Path to a directory containing block files to parse")
	force := flag.Bool("force", false, "Force processing of all files, bypassing the blk*.dat glob pattern check")
	xorKeyFile := flag.String("xor", "", "Specify a path to an XOR key. If not provided, the key path will be determined from the block file or directory.")
	flag.Parse()

	processedFiles := 0

	if *xorKeyFile != "" {
		xorKey = utils.DetermineXorFromPath(*xorKeyFile)
	} else {
		xorKey = utils.DetermineXorFromPath(*filePath)
	}

	if *filePath != "" {
		// Process a single file
		processFile(*filePath)
		processedFiles++
	} else if *dirPath != "" {
		// Process a directory
		filepath.WalkDir(*dirPath, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !entry.IsDir() && shouldProcessFile(path, *force) {
				if err := processFile(path); err != nil {
					fmt.Printf("Error processing file %s: %v\n", path, err)
				} else {
					processedFiles++
				}
			}
			return nil
		})
	} else {
		fmt.Println("Error: Please specify either -file or -dir.")
	}

	if utils.DebugMode() {
		fmt.Printf("Processed %d files.\n", processedFiles)
	}
	if processedFiles == 0 {
		fmt.Println("No files were processed. Please check the provided path and options.")
	}
}
