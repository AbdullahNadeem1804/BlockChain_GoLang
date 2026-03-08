package assignment01bca

import (
	"crypto/sha256"
	"fmt"
	"strconv"
	"time"
)

// Block structure adhering to the required fields
type Block struct {
	Index        int
	Transaction  string
	Nonce        int
	PreviousHash string
	CurrentHash  string
	Timestamp    int64
}

// Global blockchain slice
var Blockchain []*Block

// CalculateHash generates a SHA-256 hash from a concatenated string
func CalculateHash(stringToHash string) string {
	h := sha256.New()
	h.Write([]byte(stringToHash))
	return fmt.Sprintf("%x", h.Sum(nil))
}

// NewBlock adds a new block to the blockchain
func NewBlock(transaction string, nonce int, previousHash string) *Block {
	block := &Block{
		Index:        len(Blockchain),
		Transaction:  transaction,
		Nonce:        nonce,
		PreviousHash: previousHash,
		Timestamp:    time.Now().UnixNano(),
	}

	// Concatenate: transaction + nonce + previousHash + index + timestamp
	stringToHash := block.Transaction + strconv.Itoa(block.Nonce) + block.PreviousHash + strconv.Itoa(block.Index) + strconv.FormatInt(block.Timestamp, 10)
	
	block.CurrentHash = CalculateHash(stringToHash)
	Blockchain = append(Blockchain, block)
	
	return block
}

// ListBlocks prints all the blocks in a readable format
func ListBlocks() {
	for _, block := range Blockchain {
		fmt.Printf("Index:         %d\n", block.Index)
		fmt.Printf("Transaction:   %s\n", block.Transaction)
		fmt.Printf("Nonce:         %d\n", block.Nonce)
		fmt.Printf("Previous Hash: %s\n", block.PreviousHash)
		fmt.Printf("Current Hash:  %s\n", block.CurrentHash)
		fmt.Println("--------------------------------------------------")
	}
}

// ChangeBlock modifies the transaction of a given block index to simulate tampering
func ChangeBlock(index int, newTransaction string) {
	if index >= 0 && index < len(Blockchain) {
		Blockchain[index].Transaction = newTransaction
		// We intentionally DO NOT recalculate the hash here to demonstrate tamper detection.
	} else {
		fmt.Println("Invalid block index.")
	}
}

// VerifyChain checks the integrity of the blockchain
func VerifyChain() bool {
	for i := range Blockchain {
		block := Blockchain[i]
		
		// Re-calculate hash to see if data was modified
		stringToHash := block.Transaction + strconv.Itoa(block.Nonce) + block.PreviousHash + strconv.Itoa(block.Index) + strconv.FormatInt(block.Timestamp, 10)
		validHash := CalculateHash(stringToHash)
		
		if block.CurrentHash != validHash {
			fmt.Printf("🚨 TAMPER DETECTED: Block %d data has been modified!\n", block.Index)
			return false
		}
		
		// Check the linkage to the previous block (skip Genesis block)
		if i > 0 {
			prevBlock := Blockchain[i-1]
			if block.PreviousHash != prevBlock.CurrentHash {
				fmt.Printf("🚨 LINK BROKEN: Block %d previous hash doesn't match Block %d current hash!\n", i, i-1)
				return false
			}
		}
	}
	fmt.Println("✅ Blockchain is completely valid and secure.")
	return true
}