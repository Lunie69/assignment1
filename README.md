# Assignment 1 - Go Basics

## Description

This project contains four exercises created using the Go programming language.

The project demonstrates basic Go concepts such as structs, methods, interfaces, maps, slices, loops and functions.

## Project Structure

```text
assignment1/
├── bank/
│   └── bank.go
├── company/
│   └── company.go
├── library/
│   └── library.go
├── shapes/
│   └── shapes.go
├── main.go
├── go.mod
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Exercises

### Exercise 1 - Library
- Add books to the library.
- Borrow books.
- Return books.
- Display available books.

Books are stored using a map with their IDs as keys.

### Exercise 2 - Shapes
- Calculate the area and perimeter of rectangles.
- Calculate the area and perimeter of circles.
- Calculate the area and perimeter of squares.
- Calculate the area and perimeter of triangles.

The Shape interface is used to work with different shapes.

### Exercise 3 - Company
- Add full-time employees.
- Add part-time employees.
- Display employee information.

The Employee interface allows storing different employee types in one map.

### Exercise 4 - Bank
- Create a bank account.
- Deposit money.
- Withdraw money.
- Check the balance.
- View transaction history.

Invalid transactions are rejected.

## Requirements

- Go installed on your computer.

## How to Run

Open a terminal in the project directory and run:

```bash
go run .
```

## Main Menu

```text
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
```

Select an option to open the corresponding exercise.
