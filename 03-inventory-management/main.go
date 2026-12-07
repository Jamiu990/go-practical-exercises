package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type Product struct {
	ID       int
	Name     string
	Category string
	Price    float64
	Quantity int
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	inventory := []Product{
		{
			ID:       1000,
			Name:     "Hand Fan",
			Category: "Appliances",
			Price:    500,
			Quantity: 15,
		},
		{
			ID:       1001,
			Name:     "Bucket",
			Category: "Home Use",
			Price:    1500,
			Quantity: 10,
		},
		{
			ID:       1002,
			Name:     "Ceramic Pot",
			Category: "Home Use",
			Price:    3000,
			Quantity: 30,
		},
		{
			ID:       1003,
			Name:     "Le Multiprise",
			Category: "Appliance",
			Price:    5000,
			Quantity: 13,
		},
		{
			ID:       1004,
			Name:     "Le Congelateur",
			Category: "Appliance",
			Price:    29300,
			Quantity: 50,
		},
		{
			ID:       1005,
			Name:     "La Television",
			Category: "Appliance",
			Price:    55000,
			Quantity: 18,
		},
		{
			ID:       1006,
			Name:     "Le Lit",
			Category: "Home Use",
			Price:    12500,
			Quantity: 41,
		},
		{
			ID:       1007,
			Name:     "L'oreiller",
			Category: "Home Use",
			Price:    4300,
			Quantity: 41,
		},
		{
			ID:       1008,
			Name:     "Le Lavabo",
			Category: "Washing",
			Price:    45000,
			Quantity: 39,
		},
		{
			ID:       1009,
			Name:     "Le Levier",
			Category: "Washing",
			Price:    25000,
			Quantity: 21,
		},
	}

	for {
		fmt.Println("\n 1. Add Product | 2. Delete Product | 3. Update Quantity | 4. Search Product | 5. Total Value | 6. Zero Stock | 7. View Inventory | 8. Price Sort | 9. Quantity Sort | 10. Name Sort | 11. Filter Product | 12. Exit")
		choice, err := readString(scanner, "Choose an option: ")
		if err != nil {
			if err == io.EOF {
				fmt.Println("\nExiting program.")
				return
			}

			fmt.Println("Error reading choice:", err)
			continue
		}

		switch choice {
		case "1":
			inventory, err = addProduct(inventory, scanner)
			if err != nil {
				fmt.Println("Error adding product:", err)
				continue
			}
			fmt.Println("New product added successfully!")
		case "2":
			inventory, err = removeProduct(inventory, scanner)
			if err != nil {
				fmt.Println("Error removing product:", err)
				continue
			}
			fmt.Println("Product deleted successfully!")
		case "3":
			product, err := readString(scanner, "Enter product name: ")
			if err != nil {
				fmt.Println("Error reading product name:", err)
				continue
			}
			found := false

			for index := range inventory {
				if strings.EqualFold(inventory[index].Name, product) {
					err = updateQuantity(&inventory[index], scanner)
					if err != nil {
						fmt.Println("Error updating product quantity:", err)
						continue
					}
					fmt.Println("Product quantity updated successfully.")
					found = true
					break
				}
			}
			if !found {
				fmt.Println("Product not found.")
			}
		case "4":
			foundProduct, ok := searchProduct(inventory, scanner)
			if ok {
				fmt.Printf("Product found: %v \n", foundProduct)
			} else {
				fmt.Println("Product not found.")
			}
		case "5":
			total := totalValue(inventory)
			fmt.Printf("The total value of this inventory is: %v \n", total)
		case "6":
			outOfStock, ok := zeroStock(inventory)
			if ok {
				fmt.Printf("Products with zero stock: %v \n", outOfStock)
			} else {
				fmt.Println("No product with zero stock.")
			}
		case "7":
			fmt.Printf("Current Inventory: %v\n", inventory)
		case "8":
			priceSort, err := sortProducts(inventory, "Price")
			if err != nil {
				fmt.Println("Error sorting by price:", err)
			} else {
				fmt.Println(priceSort)
			}
		case "9":
			quantitySort, err := sortProducts(inventory, "Quantity")
			if err != nil {
				fmt.Println("Error sorting by quantity:", err)
			} else {
				fmt.Println(quantitySort)
			}
		case "10":
			nameSort, err := sortProducts(inventory, "Name")
			if err != nil {
				fmt.Println("Error sorting by name:", err)
			} else {
				fmt.Println(nameSort)
			}
		case "11":
			fmt.Println("\n 1. Above Price | 2. Below Quantity | 3. By Category")
			choice, err := readString(scanner, "Choose an option: ")
			if err != nil {
				if err == io.EOF {
					fmt.Println("\nExiting program.")
					return
				}

				fmt.Println("Error reading choice:", err)
				continue
			}

			switch choice {
			case "1":
				// Filter products above a certain price
				testAmount, err := readFloat(scanner, "Enter the price threshold: ", 0)
				if err != nil {
					fmt.Println("Error reading price threshold:", err)
					continue
				}
				if expensive, ok := filterProducts(inventory, abovePrice(testAmount)); ok {
					fmt.Printf("Products above N%v are: %v \n", testAmount, expensive)
				} else {
					fmt.Printf("No product above N%v found. \n", testAmount)
				}
			case "2":
				// Filter products below a certain quantity
				quantityThreshold, err := readInt(scanner, "Enter the quantity threshold: ")
				if err != nil {
					fmt.Println("Error reading quantity threshold:", err)
					continue
				}
				if lowStock, ok := filterProducts(inventory, belowQuantity(quantityThreshold)); ok {
					fmt.Printf("Products below %d are: %v \n", quantityThreshold, lowStock)
				} else {
					fmt.Printf("No product below %d found. \n", quantityThreshold)
				}
			case "3":
				// Filter products by category
				category, err := readString(scanner, "Enter the category to filter: ")
				if err != nil {
					fmt.Println("Error reading category:", err)
					continue
				}
				if filtered, ok := filterProducts(inventory, byCategory(category)); ok {
					fmt.Printf("Products in category '%s' are: %v \n", category, filtered)
				} else {
					fmt.Printf("No product in category '%s' found. \n", category)
				}
			default:
				fmt.Println("Invalid choice.")
				continue
			}
		case "12":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func addProduct(inventory []Product, scanner *bufio.Scanner) ([]Product, error) {
	newItem := Product{}

	name, err := readString(scanner, "Enter product name: ")
	if err != nil {
		return inventory, err
	}

	newItem.Name = name

	for {
		id, err := readInt(scanner, "Enter product ID: ")
		if err != nil {
			return inventory, err
		}
		newItem.ID = id

		if id <= 0 {
			fmt.Println("Product ID must be greater than 0.")
			continue
		}

		if idExists(inventory, id) {
			fmt.Printf("Product ID %d already exists. Try another.\n", id)
			continue
		}

		newItem.ID = id
		break
	}

	category, err := readString(scanner, "Enter product category: ")
	if err != nil {
		return inventory, err
	}

	newItem.Category = category

	price, err := readFloat(scanner, "Enter product price: ", 0)
	if err != nil {
		return inventory, err
	}
	newItem.Price = price

	for {
		quantity, err := readInt(scanner, "Enter product quantity: ")
		if err != nil {
			return inventory, err
		}

		if quantity > 0 {
			newItem.Quantity = quantity
			break
		}

		fmt.Println("Initial quantity must be greater than 0.")
	}

	inventory = append(inventory, newItem)
	return inventory, nil
}

func readLine(scanner *bufio.Scanner, prompt string) (string, error) {
	fmt.Print(prompt)

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}

		return "", io.EOF
	}

	return strings.TrimSpace(scanner.Text()), nil
}

func readString(scanner *bufio.Scanner, prompt string) (string, error) {
	for {
		input, err := readLine(scanner, prompt)

		if err != nil {
			return "", err
		}

		if input != "" {
			return input, nil
		}

		fmt.Println("Input cannot be empty. Please try again.")
	}
}

func readInt(scanner *bufio.Scanner, prompt string) (int, error) {
	for {
		input, err := readLine(scanner, prompt)
		if err != nil {
			return 0, err
		}

		val, err := strconv.Atoi(input)
		if err == nil && val >= 0 {
			return val, nil
		}

		fmt.Println("Invalid input. Please enter a non-negative whole number.")
	}
}

func readFloat(scanner *bufio.Scanner, prompt string, min float64) (float64, error) {
	for {
		input, err := readLine(scanner, prompt)
		if err != nil {
			return 0, err
		}

		val, err := strconv.ParseFloat(input, 64)
		if err == nil && val > min && !math.IsNaN(val) && !math.IsInf(val, 0) {
			return val, nil
		}
		fmt.Printf("Invalid input. Please enter a number greater than %.2f\n", min)
	}
}

func removeProduct(inventory []Product, scanner *bufio.Scanner) ([]Product, error) {
	targetId, err := readInt(scanner, "Enter product ID: ")
	if err != nil {
		return inventory, err
	}

	for index, item := range inventory {
		if item.ID == targetId {
			inventory = slices.Delete(inventory, index, index+1)
			return inventory, nil
		}
	}

	return inventory, fmt.Errorf("Product ID not found")
}

func idExists(inventory []Product, id int) bool {
	for _, item := range inventory {
		if item.ID == id {
			return true
		}
	}
	return false
}

func updateQuantity(inventory *Product, scanner *bufio.Scanner) error {
	addQty, err := readInt(scanner, "Enter number to be added: ")
	if err != nil {
		return err
	}

	if addQty <= 0 {
		return fmt.Errorf("Error: quantity to add must be greater than 0")
	}

	inventory.Quantity += addQty

	return nil
}

func searchProduct(inventory []Product, scanner *bufio.Scanner) (Product, bool) {
	productId, err := readInt(scanner, "Enter product ID: ")
	if err != nil {
		fmt.Println(err.Error())
		return Product{}, false
	}

	for _, item := range inventory {
		if item.ID == productId {
			return item, true
		}
	}
	return Product{}, false
}

func totalValue(inventory []Product) float64 {
	total := 0.0
	for _, item := range inventory {
		total += item.Price * float64(item.Quantity)
	}
	return total
}

func zeroStock(inventory []Product) ([]Product, bool) {
	var outOfStock []Product
	for _, item := range inventory {
		if item.Quantity == 0 {
			outOfStock = append(outOfStock, item)
		}
	}

	if len(outOfStock) > 0 {
		return outOfStock, true
	}

	return nil, false
}

func filterProducts(inventory []Product, otherFunc func(Product) bool) ([]Product, bool) {
	var result []Product

	for _, item := range inventory {
		if otherFunc(item) {
			result = append(result, item)
		}
	}

	if len(result) > 0 {
		return result, true
	}

	return nil, false
}

func abovePrice(minPrice float64) func(Product) bool {
	return func(p Product) bool {
		return p.Price > minPrice
	}
}

func belowQuantity(threshold int) func(Product) bool {
	return func(p Product) bool {
		return p.Quantity < threshold
	}
}

func byCategory(category string) func(Product) bool {
	return func(p Product) bool {
		return strings.EqualFold(p.Category, category)
	}
}

func sortProducts(inventory []Product, criteria string) ([]Product, error) {
	criteria = strings.ToLower(strings.TrimSpace(criteria))
	sortingCriteria := []string{"price", "quantity", "name"}
	if !strings.EqualFold(criteria, sortingCriteria[0]) && !strings.EqualFold(criteria, sortingCriteria[1]) && !strings.EqualFold(criteria, sortingCriteria[2]) {
		return nil, fmt.Errorf("Invalid sorting criteria. Please choose from: %v", sortingCriteria)
	}

	sorted := slices.Clone(inventory)
	sort.Slice(sorted, func(i, j int) bool {
		// strings.EqualFold(criteria)
		switch criteria {
		case "price":
			return sorted[i].Price < sorted[j].Price
		case "quantity":
			return sorted[i].Quantity > sorted[j].Quantity
		case "name":
			return strings.ToLower(sorted[i].Name) < strings.ToLower(sorted[j].Name)
		default:
			return false
		}
	})

	return sorted, nil
}
