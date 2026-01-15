package main

// func main() {

// 	reader  := bufio.NewReader(os.Stdin)

// 	fmt.Print("Enter root: ")
// 	root, err := reader.ReadString('\n')
// 	if err != nil {
// 		fmt.Println("Error reading input:", err)
// 		panic(err)

// 	}
// 	root = strings.TrimSpace(root)
// 	fmt.Println("Walking directory:", root)
// 	fileSystem := os.DirFS(root)

// 	fs.WalkDir(fileSystem, ".", func(path string, d fs.DirEntry, err error) error {
// 		if err != nil {
// 			log.Fatal(err)
// 		}
// 		fmt.Println(path)
// 		return nil
// 	})
// }