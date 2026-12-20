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