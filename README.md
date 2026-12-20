# Assignment 1 - Go Basics

A Go console app with four exercises: Library, Shapes, Company, and Bank.

## Run

From the `assignment1` directory, run:

```bash
go run .
```

Choose an exercise with `1`–`4`. In Library and Bank, `0` returns to the main menu. In the main menu, `0` exits.

## Sample sessions

Repeated menus are omitted from the examples.

### 1. Library

```text
> 1
> 1
ID: B1
Title: First Book
Author: Author One
Book added.
> 2
ID: B1
Book borrowed.
> 4
No books available.
> 3
ID: B1
Book returned.
> 4
B1 | First Book | Author One
> 0
```

### 2. Shapes

```text
> 2
shapes.Rectangle  area: 12.00  perimeter: 14.00
shapes.Circle  area: 3.14  perimeter: 6.28
shapes.Square  area: 4.00  perimeter: 8.00
shapes.Triangle  area: 6.00  perimeter: 12.00
```

### 3. Company

```text
> 3
ID: 1 | John | Full-time | Monthly salary: 600000.00
ID: 2 | Jane | Part-time | Hourly rate: 2700.00 | Hours: 36.00
```

Company can display the employees in either order.

### 4. Bank

```text
> 4
> 1
Amount: 100
Transaction complete.
> 2
Amount: 150
Error: withdrawal exceeds the available balance
> 2
Amount: 25
Transaction complete.
> 3
Balance: 75.00
> 4
Deposit: 100.00
Withdraw: 25.00
> 0
```
