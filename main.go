package main

import (
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go-dirhash <directory>")
		fmt.Println("       go-dirhash <directory> -sha256")
		os.Exit(1)
	}

	dir := os.Args[1]
	useSHA256 := false
	
	for _, arg := range os.Args[2:] {
		if arg == "-sha256" {
			useSHA256 = true
		}
	}

	fmt.Printf("🔐 Hashing directory: %s\n", dir)
	fmt.Println("========================")
	
	var totalHash string
	
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if !info.IsDir() {
			hash, err := hashFile(path, useSHA256)
			if err != nil {
				fmt.Printf("  ⚠️  %s: %v\n", path, err)
				return nil
			}
			
			algo := "MD5"
			if useSHA256 {
				algo = "SHA256"
			}
			
			fmt.Printf("  [%s] %s: %s\n", algo, path, hash[:16])
			totalHash += hash
		}
		
		return nil
	})
	
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		os.Exit(1)
	}
	
	// Create combined hash
	combined := fmt.Sprintf("%x", md5.Sum([]byte(totalHash)))
	fmt.Printf("\n📦 Combined Hash: %s\n", combined)
}

func hashFile(path string, useSHA256 bool) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	if useSHA256 {
		hash := sha256.New()
		if _, err := io.Copy(hash, file); err != nil {
			return "", err
		}
		return fmt.Sprintf("%x", hash.Sum(nil)), nil
	}
	
	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
