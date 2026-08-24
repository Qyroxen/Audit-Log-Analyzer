package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: audit-analyzer <audit.log>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	users := map[string]int{}
	actions := map[string]int{}
	scanner := bufio.NewScanner(f)
	total := 0
	for scanner.Scan() {
		line := scanner.Text()
		total++
		parts := strings.Fields(line)
		if len(parts) >= 3 {
			users[parts[0]]++
			actions[parts[1]]++
		}
	}
	fmt.Println("Audit Log Analysis")
	fmt.Println("==================")
	fmt.Printf("Total events: %d\n\n", total)
	fmt.Println("By user:")
	for u, c := range users {
		fmt.Printf("  %-20s %d events\n", u, c)
	}
	fmt.Println("\nBy action:")
	for a, c := range actions {
		fmt.Printf("  %-20s %d occurrences\n", a, c)
	}
}