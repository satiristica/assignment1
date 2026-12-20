# Assignment 1 Decisions

## First question

In `library/library.go`, I used a map because I can find a book directly by its ID. In `bank/bank.go`, I used a slice because I can add each new transaction to the end and show transactions in the order they happened. With a slice for books, I would have to go through the books one by one to find an ID. With a map for transactions, I would have to keep track of their order separately.

## Second question

In `bank/bank.go`, `Deposit` needs a pointer receiver (`*BankAccount`) because it changes `Balance` and `Transactions`. With a value receiver, it would change only a copy of the account. I checked this by changing `Deposit` to `(a BankAccount)` for a moment: after depositing `100`, the program printed "Transaction complete.", but Balance stayed `0.00` and the history was empty. After I changed it back, Balance showed `100.00`.

## Third question

In `company/company.go`, `Company` stores employees in a `map[uint64]Employee`. Both `FullTimeEmployee` and `PartTimeEmployee` have a `GetDetails()` method, so either type can go into the map. `ListEmployees()` loops through the map and calls `employee.GetDetails()` for each employee. Go calls the method for the actual employee type, so John’s line shows his monthly salary and Jane’s line shows her hourly rate and hours worked.

## Fourth question

I would add a field `order []string` to the `Library` struct and append `b.ID` to it in `AddBook`, only after the book is saved in the map. `ListAvailableBooks` would loop over `l.order` instead of `l.books` and look up each book in the map. This is needed because Go does not keep any order when ranging over a map, so now the books can come out in a different order each time. `BorrowBook` and `ReturnBook` stay the same, because they only change `IsBorrowed`.

## Fifth question

I started the checkpoint with two classmates and finished it on my own after class. All four checks passed, and the least clear name was `s` in `Triangle.Area()` in `shapes/triangle.go`. After the checkpoint, I renamed `s` to `halfPerimeter` (commit `f1c8741`) and moved `Transaction` to `bank/transaction.go` (commit `0a3f8b0`).

---

## Checkpoint – week 2 practice, 20.12.2026

Alzhan, SE-2539. I started with two classmates and finished on my own. For the solo stages, I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 2 card(s) (✓ 1, ~ 1, ✗ 0), asked or judged 4.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: Employees in order – 3/3 tests in 10:17.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                                                 |
| --- | -------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | I ran go run . , opened all four menu options, and exited with 0. go vet produced no output.                                                         |
| 2   | Library errors       | Passed | I added B1 twice. The second attempt returned Book ID-B1 already exists. Trying to borrow X9 returned Book ID-X9 is not found.                       |
| 3   | Shapes 3-4-5         | Passed | I selected Shapes. The 3-4-5 triangle showed an area of 6.00 and a perimeter of 12.00.                                                               |
| 4   | Bank edge cases      | Passed | The program rejected a deposit of 0 and a withdrawal of 150 after a deposit of 100. The balance was 100.00, and history showed only Deposit: 100.00. |

- The clearest name, and why: MonthlySalary is clear because it tells me both what the amount represents and the period it covers.
- The least clear name, and why: s in Triangle.Area() is easy to miss. A name like halfPerimeter would show what the value represents.

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() \*Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() \*Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card            | Req. | Topic             | Result | My prediction         | Did what A1 asks |
| --------------- | ---- | ----------------- | ------ | --------------------- | ---------------- |
| Remove one star | B2   | Pointer receivers | ~      | –                     | –                |
| 3-4-5           | S2   | Interfaces        | ✓      | Triangle, 6.00, 12.00 | –                |

### Bug forecast – on my own

| Bug                    | My forecast                                                                                                                                                                                                           | What I saw                                                                                                                                                                                  | Result |
| ---------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Wrong key              | if I add 2 books with id b1 and different titles, AddBook will accept both. The 2nd book will overwrite the first, so list available books willl show only the 2nd book                                               | I added two books with id B1 and different titles. The program accepted both, but when I listed the available books, only Second Book was there. go vet gave no issues.                     | ✓      |
| Lost side              | the triangle’s perimeter will be 7.00 instead of 12.00 because SideC is missing from the sum. The area will also change from 6.00 to 1.15 because Area() uses the perimeter. The program should still compile finely. | in the Shapes menu, the triangle showed an area of 1.15 and a perimeter of 7.00. go vet printed no issues.                                                                                  | ✓      |
| Borrowed but not saved | the menu will say Book borrowed, but the book will still appear in List available books. BorrowBook changes a copy of the book, and the map still holds the original value.                                           | The program printed Book borrowed., but the book still appeared in the available list. After I restored l.books[id] = book and ran the same test again, the list showed No books available. | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                               | Result |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction                                                                              | ✓      |
| The exact error message when you borrow a book that does not exist.            | Book ID-X9 is not found (for book ID X9).                                                               | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw, GetBalance, RunMenu, readTransaction, and printTransactions all use (a \*BankAccount) | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | The loop uses %T in fmt.Printf to print the concrete type, such as shapes.Rectangle.                    | ✓      |
| Key type and value type of the map in Company.                                 | The key type is uint64, and the value type is Employee: map[uint64]Employee.                            | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

See answer 5 for the changes I made after the checkpoint.
