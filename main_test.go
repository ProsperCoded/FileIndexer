package main

import (
	"fmt"
	"testing"
)

func TestRegexpMatch(t *testing.T) {
	pattern := "test"
	path := "C:\\Users\\HELLO\\Desktop\\workspace\\Projects\\FileIndexer\\testfile.txt"
	matched := matchesPattern(path, pattern)
	if !matched {
		fmt.Println("Test failed: expected match but got no match")
		t.Fail()
	} else {
		fmt.Println("Test passed: pattern matched successfully")
	}
}