package main

import (
	"fmt"
	"os"
	"strings"

	"als"
)

func main() {
	args := os.Args[1:]

	if len(args) != 2 {
		fmt.Println("Invalid arguments number!")
		return
	}

	input := args[0]
	output := args[1]

	if !(strings.HasSuffix(input, ".txt") && strings.HasSuffix(output, ".txt"))  {
		fmt.Println("Invalid extention used, must use .txt files!")
		return
	}

	Idata, err := os.ReadFile(input)
	if err != nil {
		fmt.Print(err)
		return
	}

	if !als.IsASCII(string(Idata)) {
		fmt.Println("Error: File contains non-English characters")
		return
	}

	result := als.ProcessAll(string(Idata))
	if result == "Usage error\n" {
		fmt.Println("Usage error: Invalid tag usage") // Handle the usage error here
		return
	}
	os.WriteFile(output, []byte(result), 0o777)
	fmt.Println(result)
}
