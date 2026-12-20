# ass1ap — AP1 Go Basics Assignment

## Overview
`ass1ap` is a CLI assignment in Go (`github.com/plikhk/ass1ap`) built to practice core language fundamentals: packages, structs, maps, slices, interfaces, pointer vs. value receivers, and input/error handling. A central `main.go` entry point exposes an interactive menu that routes execution across four domain packages: `library`, `shapes`, `company`, and `bank`.

## Purpose & Architecture
The goal of the project is to keep domain logic isolated inside focused packages instead of dumping everything into `main`:
- `main.go` — reads user input from `stdin` and dispatches to `library.RunMenu`, `shapes.RunDemo`, `company.RunDemo`, and `bank.RunMenu`
- `library/` — manages a book catalog (`map[string]Book`), duplicate ID checks, borrowing/returning state, and listing available titles
- `shapes/` — defines geometric types (such as rectangles and triangles) and calculates area and perimeter
- `company/` — demonstrates polymorphism with an `Employee` interface and multiple employee types (`FullTimeEmployee`, `PartTimeEmployee`, etc.)
- `bank/` — tracks account balance and an append-only transaction log (`[]string`) using pointer receivers on `Deposit`, `Withdraw`, and balance/history queries

## Project Structure
```text
ass1ap/
├── go.mod
├── main.go
├── README.md
├── AI_USAGE.md
├── DECISIONS.md
├── bank/
├── company/
├── library/
└── shapes/
```
Requirements & How to Run
Go (matching the version in go.mod)

Git (if inspecting commit history locally)

From the project root (ass1ap):

Bash
gofmt -w .
go vet ./...
go run .
Sample Sessions
1. Library
Plaintext
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 1
Library: 1. Add book 2. Borrow 3. Return 4. List available 0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
2. Shapes
Plaintext
> 2
shapes.Rectangle
area: 12.00
perimeter: 14.00
shapes.Triangle
area: 6.00
perimeter: 12.00
3. Company
Plaintext
> 3
FullTime #1 Alex (salary: 3000.00)
PartTime #2 Dana (pay: 1000.00)
4. Bank
Plaintext
> 4
Bank: 1. Deposit 2. Withdraw 3. Balance 4. History 0. Back
> 1
Amount: 0
Error: amount must be greater than 0
> 2
Amount: 500
Error: insufficient balance
Notes
Additional design notes and self-check answers live in DECISIONS.md.

AI assistance details are documented in AI_USAGE.md.