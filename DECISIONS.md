# DECISIONS

## 1. Map for books, slice for transactions

I chose a map for books because every book has a unique ID. It makes searching for books and checking duplicate IDs easier. For example, when I tried to add a second book with ID 1, the program returned an error.

I chose a slice for transactions because their order is important. If I used a slice for books, I would need to loop through the books to find a specific ID and manually check for duplicates. If I used a map for transactions, the order of deposits and withdrawals would not be guaranteed.

## 2. Pointer receiver

I used a pointer receiver in `Deposit()` and `Withdraw()` because these methods need to change the original bank account. Without a pointer, Go copies the structure and changes only the copy. The original balance remains unchanged.

To check this, I temporarily removed `*` from `Deposit()` and deposited 450. The balance was 0.00, and the history was empty. After I restored `*BankAccount`, the same deposit showed a balance of 450.00, and the transaction appeared in the history.

I also used pointer receivers in the `Library` package for consistency, although a map can be modified without a pointer receiver.

## 3. Two kinds of employees in one map

I used `map[uint64]Employee` because both `FullTimeEmployee` and `PartTimeEmployee` implement the same interface.

The `ListEmployees()` method calls `GetDetails()` for every employee. Go automatically selects the correct implementation. Full-time employees display their monthly salary, while part-time employees display their calculated pay. For example, Aigerim has a monthly salary of 450000, while Dana's pay is 180000, calculated from her hourly rate and hours worked. I do not need separate maps or manual type checks.

## 4. Change request: list books in the order they were added

I would add a `BookOrder []string` field to the `Library` structure. When a book is successfully added, I would append its ID to this slice.

In `ListAvailableBooks()`, I would loop through `BookOrder`, retrieve each book from the map, and check whether it is available. The slice would preserve the insertion order, because a map does not keep it, while the map would still provide fast access to books by ID. I would not need to change the borrowing or returning methods.

## 5. Checkpoint

I did not have a peer review, so I checked the project myself against the assignment checklist and with help from Claude (see `AI_USAGE.md`). During development, these problems were found:

- A typo in `Perimetr` prevented `Square` from implementing the `Shape` interface.
- Some `readInput()` calls did not handle both return values.
- The `menu.go` file was empty.
- The module name did not match the import paths.
- The library menu was located in `main.go` instead of the `library` package.

I fixed these problems and tested the exercises by running the program: duplicate book IDs, borrowing a book that is already borrowed, a book that does not exist, an invalid menu choice, shape calculations, a duplicate employee ID, bank deposit, withdrawal, balance and history, and a deposit of 0. The results are in the sample output in `README.md`.




## Checkpoint – week 2 practice, 20.12.2026

Zhibek Kypshak, SE-2528. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 5, ~ 1, ✗ 0), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: Hexagon – 3/3 tests in 3:48.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                   |
| --- | -------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | I ran go run . and opened all four menu items. go vet ./... returned no warnings                                       |
| 2   | Library errors       | Passed | Adding B1 twice returned Error: book with this ID already exists. Borrowing X9 returned Error: book not found          |
| 3   | Shapes 3-4-5         | Passed | The output was shapes.Triangle area: 6.00 perimeter: 12.00                                                             |
| 4   | Bank edge cases      | Passed | Deposit 0 and withdrawal 150 were rejected. The balance remained 100.00, and the history showed only 1. deposit 100.00 |

- The clearest name, and why: ListAvailableBooks clearly describes what the function does
- The least clear name, and why: b in AddBook() is too short. book would be clearer

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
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
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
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

| Card              | Req. | Topic                 | Result | My prediction or written answer                                                                                                                                                                                                                                                                                      | Did what A1 asks |
| ----------------- | ---- | --------------------- | ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| Which GetDetails? | C5   | Interfaces            | ~      | In company/company.go, my ListEmployees() function loops through the employee map and calls GetDetails(). Go automatically uses the correct implementation for FullTimeEmployee or PartTimeEmployee. Accessing e.MonthlySalary causes a compilation error because the Employee interface only defines GetDetails()   | yes              |
| Overdraft         | B3   | Errors and edge cases | ✓      | I predict the message will be Error: insufficient funds: balance is 100.00, requested 150.00. The balance will remain 100.00, and the transaction history will contain 1 entry (deposit), because the failed withdrawal is not recorded.                                                                             | yes              |
| go vet            | P2   | Packages and names    | ✓      | go vet ./... will produce no output. After adding fmt.Printf("%d\n", "x") to main.go, it will report a format mismatch because %d expects an integer, but "x" is a string.                                                                                                                                           | yes              |
| Same ID twice     | L3   | Errors and edge cases | ✓      | Error: book with this ID already exists                                                                                                                                                                                                                                                                              | –                |
| Remove one star   | B2   | Pointer receivers     | ✓      | In `bank/bank.go`, my `Deposit()` method uses a pointer receiver `*BankAccount` to modify the original account. If I remove `*`, the method will modify only a copy of the account. After depositing 50 into a new account, I predict that the balance will remain 0.00 and the transaction history will stay empty. | –                |
| Zero and minus    | B2   | Errors and edge cases | ✓      | Both deposits will be rejected with Error: deposit amount must be greater than 0. The balance and transaction history will remain unchanged.                                                                                                                                                                         | yes              |


### Bug forecast – on my own

| Bug | My forecast | What I saw | Result |
| --- | --- | --- | --- |
| Deposit loses its star | Deposit changes a copy of the account. | The balance stays 0.00. | ✓ |
| History lies | The transaction history will not correctly reflect the operations. | Not verified separately. | – |
| Borrowed but not saved | The book remains available because the updated struct is not saved back into the map. | Not verified separately. | – |
### Recall – my code from memory

| Question                                                                       | My answer                                          | Result |
| ------------------------------------------------------------------------------ | -------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction                         | ✓      |
| The exact error message when you borrow a book that does not exist.            | Error: book not found                              | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit(), Withdraw(), GetBalance()                | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | Using %T in fmt.Printf()                           | ✓      |
| Key type and value type of the map in Company.                                 | Key: uint64, value: Employee — map[uint64]Employee | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

No fixes were needed in the original code.
All temporary changes were undone.