# Decisions and Checkpoint

## 1. Collections: map vs slice
In `library/library.go`, `Library.books` is a `map[string]Book` because lookups, duplicate checks, borrowing, and returning by book `ID` are fast by key. In `bank/bank.go`, `BankAccount.transactions` is a `slice` (`[]string`) because transaction history is an ordered append-only log. Swapping them would hurt: a slice for books forces linear scans and manual duplicate checks, while a map for transactions loses natural chronological order or needs synthetic keys.

## 2. Pointer receivers
In `bank/bank.go`, `Deposit` and `Withdraw` use pointer receivers (`*BankAccount`) so changes to `Balance` and `transactions` mutate the actual account instead of a copy. With a value receiver, `a.Balance += amount` and `append` would only modify a temporary copy and leave the caller's account unchanged. I verified state updates through `GetBalance()`, `Transactions()`, and menu checks.

## 3. Polymorphism in Company
In `company/company.go`, `Company.employees` stores `map[uint64]Employee`, where `Employee` requires `GetDetails() string`. Both `FullTimeEmployee` and `PartTimeEmployee` implement `GetDetails()` with their own formatting. `Company.ListEmployees()` loops over the map and calls `e.GetDetails()` without type switches or knowing the concrete struct.

## 4. Change request: preserve insertion order for available books
To list available books in the order they were added without implementing it here, I would keep `Library.books` (`map[string]Book`) for O(1) lookup by ID and add an `order []string` slice on `Library` storing book IDs on `AddBook`. `BorrowBook`, `ReturnBook`, and duplicate checks would stay keyed by ID, while `ListAvailableBooks` would iterate `order`, fetch each book from `books`, and return non-borrowed ones in insertion order.

## 5. Checkpoint (self-check)
This checkpoint was completed as a self-check (not peer-reviewed in class). Checks 1-4 passed: `go run .` starts the menu, `go vet ./...` reports no issues, duplicate `Book.ID` and missing `B7` return errors, `Triangle{3, 4, 5}` prints area `6.00` and perimeter `12.00`, and `BankAccount` rejects deposit `0` and over-withdrawals while recording only valid operations. For check 5, the clearest identifier is `ListAvailableBooks`, and the least clear is `RunDemo` in `shapes`/`company` because it hides sample data inside the package.