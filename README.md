# Assignment 1 – Go Basics

Four small Go programs (library, shapes, company, bank) behind one main menu.

## How to run

Requires Go 1.21 or newer.

```
go run .
go vet ./...
gofmt -l .
```

In the main menu choose 1 (Library), 2 (Shapes), 3 (Company), 4 (Bank) or 0 (Exit).

## Project structure

- `main.go` – main menu
- `library/` – Book, Library, library menu
- `shapes/` – Shape interface with Rectangle, Circle, Square, Triangle
- `company/` – Employee interface, FullTimeEmployee, PartTimeEmployee, Company
- `bank/` – BankAccount, transactions, bank menu

## Sample output

### Exercise 1 – Library

=== Library ===
1. Add book
2. Borrow book
3. Return book
4. List available books
0. Back
Choose: 1
ID: 1
Title: Formula 1:The Impossible Collection 
Author: Brad Spurgeon; Jean Todt
Book added!


Choose: 1
ID: 1
Title: Little Women
Author: Louisa May Alcott
Error: book with this ID already exists


Choose: 4
1 | Formula 1:The Impossible Collection | Brad Spurgeon; Jean Todt

Choose: 2
Enter book ID: 1
Book borrowed!


Choose: 2
Enter book ID: 1
Error: book is already borrowed

Choose: 2
Enter book ID: 7
Error: book not found

Choose: 3
Enter book ID: 1
Book returned!

Choose: 7
Invalid choice.

Choose: 0

=== Main menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit

### Exercise 2 – Shapes

=== Main menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
Choose: 2
shapes.Rectangle area: 12.00 perimeter: 14.00
shapes.Circle area: 3.14 perimeter: 6.28
shapes.Square area: 4.00 perimeter: 8.00
shapes.Triangle area: 6.00 perimeter: 12.00

### Exercise 3 – Company

=== Main menu ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
Choose: 3
Error: employee with ID 2 already exists
=== Employees ===
Full-time | ID: 1 | Name: Aigerim | Monthly salary: 450000.00
Part-time | ID: 2 | Name: Dana | Pay: 180000.00
Part-time | ID: 3 | Name: Aruzhan | Pay: 240000.00
Full-time | ID: 4 | Name: Khanzada | Monthly salary: 420000.00

### Exercise 4 – Bank


=== Bank: Student (ACC-001) ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
Choose: 

Choose: 1
Amount: 450
Deposited 450.00

Choose: 2
Amount: 120
Withdrew 120.00

Choose: 3
Balance: 330.00

Choose: 4
1. deposit 450.00
2. withdraw 120.00

Choose: 1
Amount: 0
Error: deposit amount must be greater than 0