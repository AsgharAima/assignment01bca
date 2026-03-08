package main

import (
	"fmt"
	"assignment01bca_21I-2772/assignment01bca"
)

func main() {
	// Roll Number: 21I-2772
	// Last 3 digits: 772
	// Sum of digits: 2+1+2+7+7+2 = 21

	// 1. Personalized Genesis Block
	// Genesis block must contain: Transaction = 'Genesis Block - YourRollNo' and Nonce = Sum of digits of your roll number.
	genesisBlock := assignment01bca.NewBlock("Genesis Block - 21I-2772", 21, "0")
	fmt.Println("Genesis block created.")

	// 2. Create at least 3 blocks
	// Include roll number injection (last 3 digits 772) in at least one block.
	block1 := assignment01bca.NewBlock("Alice to Bob: 50 BTC (Ref: 772)", 1234, genesisBlock.Hash)
	fmt.Println("Block 1 created.")

	block2 := assignment01bca.NewBlock("Bob to Charlie: 20 BTC", 5678, block1.Hash)
	fmt.Printf("Block 2 created with hash: %s\n", block2.Hash)

	// 3. Print the blockchain
	fmt.Println("\nPrinting Blockchain:")
	assignment01bca.ListBlocks()

	// 4. Verify the blockchain
	fmt.Println("\nVerifying Blockchain:")
	isValid := assignment01bca.VerifyChain()
	if isValid {
		fmt.Println("Blockchain is currently valid.")
	} else {
		fmt.Println("Blockchain is currently invalid.")
	}

	// 5. Tamper with Block 1 using ChangeBlock()
	fmt.Println("\nTampering with Block 1...")
	assignment01bca.ChangeBlock(1, "Alice to Bob: 5000 BTC (Ref: 772)")
	fmt.Println("Block 1 transaction changed.")

	// 6. Run VerifyChain() again to show failure
	fmt.Println("\nVerifying Blockchain after tampering:")
	isValidAfterTamper := assignment01bca.VerifyChain()
	if isValidAfterTamper {
		fmt.Println("Blockchain is valid after tampering (This should not happen!).")
	} else {
		fmt.Println("Blockchain is invalid after tampering (As expected).")
	}
}
