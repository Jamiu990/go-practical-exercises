# Bank Account Management System

A command-line banking application built with Go. The program allows users to create and manage bank accounts, perform deposits and withdrawals, transfer money between accounts, and calculate or apply annual interest.

## Features

- **Create New Account:** Create a bank account with a unique 10-digit account number and account holder's name.
- **View All Accounts:** Display the details of all registered accounts.
- **View Account Details:** Retrieve and display information about a specific account.
- **Deposit Money:** Add money to an account while validating the deposit amount.
- **Withdraw Money:** Withdraw money while preventing invalid withdrawals and insufficient balances.
- **Transfer Money:** Transfer funds between two different accounts, with refund handling if the recipient's deposit fails.
- **Calculate Annual Interest:** Calculate the interest an account will earn without changing its balance.
- **Apply Annual Interest:** Calculate and add annual interest to an account balance.

## Account Structure

Each bank account is represented using a `BankAccount` struct containing:

| Field           | Type    | Description             |
| --------------- | ------- | ----------------------- |
| `accountNumber` | string  | Unique account number   |
| `owner`         | string  | Account holder's name   |
| `balance`       | float64 | Current account balance |
| `interestRate`  | float64 | Annual interest rate    |

The interest rate is represented as a decimal fraction. For example, `0.05` represents 5% annual interest.

## Validation and Error Handling

The application includes input validation and error handling to maintain data consistency.

- Account numbers must contain exactly 10 ASCII digits.
- Duplicate account numbers are rejected.
- Account holder names must contain valid letters, spaces, or hyphens.
- Empty inputs are rejected.
- Deposit and withdrawal amounts must be greater than zero.
- Withdrawals cannot exceed the available balance.
- Transfers between the same account are not permitted.
- Invalid account numbers and unavailable accounts are handled appropriately.
- Transfer failures trigger an attempt to refund the sender.
- Scanner errors and end-of-file conditions are handled.

## Methods

The `BankAccount` type has methods for its main operations:

| Method                  | Purpose                                 | Receiver |
| ----------------------- | --------------------------------------- | -------- |
| `Deposit`               | Adds money to an account                | Pointer  |
| `Withdraw`              | Removes money from an account           | Pointer  |
| `AnnualInterest`        | Calculates annual interest              | Value    |
| `DisplayAccountDetails` | Displays account information            | Value    |
| `ApplyAnnualInterest`   | Adds calculated interest to the balance | Pointer  |

Pointer receivers are used when an operation needs to modify the original account. Value receivers are used for operations that only need to read account information.

## Project Structure

```text
04-bank-account-management/
├── main.go
└── README.md
```

## Technologies Used

- **Go (Golang)**
- Standard Go library:
  - `bufio` – Reading user input.
  - `fmt` – Displaying information and formatting output.
  - `errors` – Checking and handling errors.
  - `io` – Handling end-of-file conditions.
  - `math` – Validating floating-point values.
  - `strconv` – Converting string input into numeric values.
  - `strings` – String manipulation and validation.

## How to Run

1. Make sure Go is installed on your computer.
2. Clone the repository or download the project files.
3. Open a terminal in the project directory.
4. Run the application:

```bash
go run main.go
```

## Concepts Practised

This project provides practical experience with:

- Structs and custom types.
- Methods and method receivers.
- Pointer receivers and value receivers.
- Pointers and slices of pointers.
- Functions and return values.
- Error handling and error wrapping.
- Input validation.
- Loops and conditional statements.
- String manipulation.
- Floating-point operations.
- Managing related data through slices.
- Basic compensating operations when a transfer fails.

## Limitations

This is an educational command-line project. Account information is stored in memory and is lost when the program exits. It does not use a database, authentication, persistent transaction records, or production-grade banking transaction guarantees.

## Author

**Jamiu Sanni**

A practical Go programming project focused on applying fundamental language concepts to a real-world-inspired banking scenario.
