package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)

func matchesPattern(path string, pattern string) bool {
	return strings.Contains(strings.ToLower(path), strings.ToLower(pattern))
}

// WalkConcurrent walks a directory tree concurrently and sends matching file paths to results channel
func WalkConcurrent(root string, pattern string, results chan<- string, wg1 *sync.WaitGroup) {
	defer wg1.Done()
	var wg sync.WaitGroup
	sem := make(chan struct{}, 20)

	var walk func(string)
	walk = func(dir string) {
		defer wg.Done()

		sem <- struct{}{}        // acquire
		defer func() { <-sem }() // release

		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}

		for _, entry := range entries {
			name := entry.Name()
			path := filepath.Join(dir, entry.Name())

			if matchesPattern(name, pattern) {
				results <- path
			}
			if entry.IsDir() {
				wg.Add(1)
				go walk(path)
			}
		}
	}

	wg.Add(1)
	go walk(root)

	wg.Wait()
	close(results)
}
