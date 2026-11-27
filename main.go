package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"strings"
)

func run(args []string) error {

	if len(args) < 1 || len(args) > 2 {
		return fmt.Errorf("usage: go-file-fingerprint FILE [SHA256]")
	}
	file, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return err
	}
	sum := fmt.Sprintf("%x", hash.Sum(nil))
	if len(args) == 2 && !strings.EqualFold(args[1], sum) {
		return fmt.Errorf("checksum mismatch: %s", sum)
	}
	fmt.Println(sum)

	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
