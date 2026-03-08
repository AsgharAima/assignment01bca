package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

type Block struct {
	Index        int
	Transaction  string
	Nonce        int
	PreviousHash string
	Hash         string
	Timestamp    string
}

var Blockchain []Block

// CalculateHash = transaction + nonce + previousHash + index + timestamp
func CalculateHash(b Block) string {
	stringToHash := b.Transaction + strconv.Itoa(b.Nonce) + b.PreviousHash + strconv.Itoa(b.Index) + b.Timestamp
	hash := sha256.Sum256([]byte(stringToHash))
	return hex.EncodeToString(hash[:])
}

func NewBlock(transaction string, nonce int, previousHash string) *Block {
	newBlock := Block{
		Index:        len(Blockchain),
		Transaction:  transaction,
		Nonce:        nonce,
		PreviousHash: previousHash,
		Timestamp:    time.Now().String(),
	}
	newBlock.Hash = CalculateHash(newBlock)
	Blockchain = append(Blockchain, newBlock)
	return &newBlock
}

func ListBlocks() {
	fmt.Println("----------------- BLOCKCHAIN -----------------")
	for _, block := range Blockchain {
		fmt.Printf("Index:         %d\n", block.Index)
		fmt.Printf("Transaction:   %s\n", block.Transaction)
		fmt.Printf("Nonce:         %d\n", block.Nonce)
		fmt.Printf("Previous Hash: %s\n", block.PreviousHash)
		fmt.Printf("Current Hash:  %s\n", block.Hash)
		fmt.Printf("Timestamp:     %s\n", block.Timestamp)
		fmt.Println("----------------------------------------------")
	}
}

func ChangeBlock(index int, newTransaction string) {
	if index >= 0 && index < len(Blockchain) {
		Blockchain[index].Transaction = newTransaction
	}
}

func VerifyChain() bool {
	for i := 1; i < len(Blockchain); i++ {
		currentBlock := Blockchain[i]
		previousBlock := Blockchain[i-1]
		
		recalculatedHash := CalculateHash(currentBlock)
		
		if currentBlock.Hash != recalculatedHash {
			fmt.Printf("Verification Failed: Block %d hash is invalid!\n", i)
			return false
		}
		if currentBlock.PreviousHash != previousBlock.Hash {
			fmt.Printf("Verification Failed: Block %d previous hash mismatch!\n", i)
			return false
		}
	}
	fmt.Println("Blockchain is valid.")
	return true
}

func main() {
	// Genesis Block
	NewBlock("Genesis Block", 0, "0")
	
	// Add some blocks
	NewBlock("Alice sends 10 BTC to Bob", 123, Blockchain[0].Hash)
	NewBlock("Bob sends 5 BTC to Charlie", 456, Blockchain[1].Hash)
	
	ListBlocks()
	VerifyChain()
	
	fmt.Println("\nChanging transaction in Block 1...")
	ChangeBlock(1, "Alice sends 100 BTC to Bob")
	
	ListBlocks()
	VerifyChain()
}