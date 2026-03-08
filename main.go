package main

import (
	"fmt"
	// Ensure this import path matches your local module setup
	"assignment01/assignment01bca"
)

func main() {
	// 1. Personalized Genesis Block
	// Nonce is the sum of digits of i221597: 2+2+1+5+9+7 = 26
	fmt.Println("Initializing Genesis Block...")
	assignment01bca.NewBlock("Genesis Block - i221597", 26, "")

	// 2. Adding subsequent blocks
	fmt.Println("Mining new blocks into the chain...")
	
	// Block 1 (Includes the required last 3 digits injection: 597)
	prevHash1 := assignment01bca.Blockchain[0].CurrentHash
	assignment01bca.NewBlock("Payment of 597 coins from Bob to Alice", 101, prevHash1) 

	// Block 2
	prevHash2 := assignment01bca.Blockchain[1].CurrentHash
	assignment01bca.NewBlock("Alice pays rent to Landlord", 102, prevHash2)

	// Block 3
	prevHash3 := assignment01bca.Blockchain[2].CurrentHash
	assignment01bca.NewBlock("Landlord pays utilities", 103, prevHash3)

	// 3. Print the entire blockchain
	fmt.Println("\n--- Current Blockchain Ledger ---")
	assignment01bca.ListBlocks()

	// 4. Verify the initial blockchain
	fmt.Println("\n--- Initial Verification ---")
	assignment01bca.VerifyChain()

	// 5. Tamper Demonstration
	fmt.Println("\n--- Tampering with Block 1 ---")
	// Modifying the transaction to test immutability
	assignment01bca.ChangeBlock(1, "Payment of 999 coins from Bob to Alice") 

	// 6. Verify again to show failure
	fmt.Println("\n--- Post-Tamper Verification ---")
	assignment01bca.VerifyChain()
}