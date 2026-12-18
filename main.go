package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/plikhk/ass1ap/bank"
	"github.com/plikhk/ass1ap/company"
	"github.com/plikhk/ass1ap/library"
	"github.com/plikhk/ass1ap/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			library.RunMenu(scanner)
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu(scanner)
		case "0":
			return
		}
	}
}
