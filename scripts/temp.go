package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)


type SearchResult struct {
	FileName string
	LineNum  int
	LineText string
}

type SearchStats struct {
	TotalFilesSearched int
	TotalMatchesFound  int
}


func matchesPattern(path string, pattern string) bool {
	return strings.Contains(strings.ToLower(path), strings.ToLower(pattern))
}

// Samerphor pattern 
func WalkConcurrent(root string, pattern string, results chan<- string, wg1 *sync.WaitGroup) {
	defer wg1.Done()
    var wg sync.WaitGroup
    sem := make(chan struct{}, 20)

    var walk func(string)
    walk = func(dir string) {
        defer wg.Done()

        sem <- struct{}{}         // acquire
        defer func() { <-sem }()  // release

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

func logger(results <-chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	for result := range results {
		fmt.Println("Found match:", result)
	}
}

// func main() {

// 	reader  := bufio.NewReader(os.Stdin)

// 	fmt.Print("Enter search pattern: ")
// 	pattern, err := reader.ReadString('\n')
// 	if err != nil {
// 		fmt.Println("Error reading input:", err)
// 		return
// 	}
// 	pattern = strings.TrimSpace(pattern)

// 	fmt.Print("Enter Starting Directory :")
// 	rootDir, err := reader.ReadString('\n')
// 	if err != nil {
// 		fmt.Println("Error reading input:", err)
// 		return
// 	}
// 	rootDir = strings.TrimSpace(rootDir)
	
// 	results := make(chan string)

//   var wg sync.WaitGroup
// 	func () {
// 		wg.Add(1)
// 		wg.Add(1)
// 		go WalkConcurrent(rootDir, pattern, results, &wg)
// 		go logger(results, &wg)
// 		}()

// 	wg.Wait()
// }