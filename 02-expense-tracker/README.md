# Personal Expense Tracker

## Overview

The Personal Expense Tracker is a Go application designed to manage personal expenses and analyse spending patterns.

It works with expense records containing descriptions, categories, and monetary amounts. The program performs calculations, groups expenses by category, and provides different ways to filter transactions.

## Features

- Store expense records using structs.
- Calculate total expenditure.
- Calculate expenditure for a particular category.
- Identify the most expensive transaction.
- Retrieve expense amounts belonging to a particular category.
- Group and calculate expenses using maps.
- Filter expenses using custom filtering functions.
- Create reusable filtering conditions using closures.
- Handle errors such as invalid or unavailable expense categories.

## Go Concepts Practised

- **Structs:** Representing individual expense records.
- **Slices:** Storing and managing expense transactions.
- **Maps:** Organising and accumulating expenses by category.
- **Functions:** Creating reusable operations for expense calculations.
- **Functions as values:** Passing functions as arguments to other functions.
- **Higher-order functions:** Building flexible filtering operations.
- **Closures:** Creating filtering functions that remember external values.
- **Error handling:** Returning and handling errors when operations fail.
- **Loops and conditional statements:** Processing and filtering expense records.

## Technologies

- Go
- Go standard library

## Running the Project

From the root directory of the repository, run:

```bash
go run ./02-expense-tracker
```

## Purpose

This project provided practical experience with Go's functions, maps, higher-order functions, closures, and error-handling mechanisms while building a practical expense management application.