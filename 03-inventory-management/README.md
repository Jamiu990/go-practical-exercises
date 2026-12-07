# Inventory Management System

## Overview

The Inventory Management System is an interactive command-line application built with Go for managing product records and monitoring inventory.

It allows users to add, remove, search, and update products. It also provides functionality for calculating inventory value, identifying products with zero stock, sorting products, and filtering inventory using different criteria.

## Features

- Add new products with unique product IDs.
- Validate product names, categories, prices, and quantities.
- Prevent duplicate product IDs.
- Remove products using their IDs.
- Update product quantities.
- Search for products using their IDs.
- Calculate the total value of the inventory.
- Identify products with zero stock.
- View all available products.
- Sort products by:
  - Price (ascending).
  - Quantity (descending).
  - Name (alphabetically).
- Filter products by:
  - Price threshold.
  - Quantity threshold.
  - Product category.
- Handle input errors and unexpected end-of-input conditions.

## Go Concepts Practised

- **Structs:** Defining product records with multiple fields.
- **Slices:** Storing, modifying, and managing product collections.
- **Pointers:** Updating product records through pointer parameters.
- **Functions:** Separating application operations into reusable functions.
- **Higher-order functions:** Passing functions as arguments for flexible filtering.
- **Closures:** Creating reusable filtering conditions that capture external values.
- **Sorting:** Using `sort.Slice()` to arrange products according to different criteria.
- **Slice operations:** Using `slices.Delete()` and `slices.Clone()`.
- **Input handling:** Using `bufio.Scanner` to read user input.
- **Input validation:** Checking user input before processing it.
- **Error handling:** Returning and handling errors using Go's `error` interface.
- **String manipulation:** Using functions from the `strings` package for case-insensitive comparisons.

## Technologies

- Go
- Go standard library

## Running the Project

From the root directory of the repository, run:

```bash
go run ./03-inventory-management
```

## Purpose

This project brought together several Go concepts in a more comprehensive command-line application. It provided practical experience with pointers, closures, higher-order functions, sorting, slice manipulation, input validation, and error handling.