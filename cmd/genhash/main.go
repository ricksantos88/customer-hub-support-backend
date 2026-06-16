// Command genhash prints the bcrypt hash (cost 12) of a password, for generating
// the master seed hashes outside the repository (feature 04, RN04). The plaintext
// is never persisted — pipe the output into the MASTER_*_PASSWORD_HASH env vars.
//
// Usage: go run ./cmd/genhash 'SomeStr0ng@Pass'
package main

import (
	"fmt"
	"os"

	"github.com/gwtech/customer-hub-support-backend/internal/infrastructure/auth"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] == "" {
		fmt.Fprintln(os.Stderr, "usage: genhash <password>")
		os.Exit(2)
	}
	hash, err := auth.NewHasher().Hash(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(hash)
}
