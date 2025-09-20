package main

import (
	"fmt"
	"strconv"
	"strings"
)

// validateInput validates if the input is a valid positive number
func validateInput(input string) (int, error) {
	// Trim whitespace first
	trimmed := strings.TrimSpace(input)

	// Validasi input tidak kosong
	if trimmed == "" {
		return 0, fmt.Errorf("input tidak boleh kosong")
	}

	// Konversi ke integer
	num, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, fmt.Errorf("input harus berupa angka")
	}

	// Validasi angka positif
	if num <= 0 {
		return 0, fmt.Errorf("angka harus positif")
	}

	return num, nil
}

// generateStarPattern generates a star pattern string for the given number
func generateStarPattern(num int) string {
	var result strings.Builder

	for i := 1; i <= num; i++ {
		for j := 1; j <= i; j++ {
			result.WriteString("*")
		}
		result.WriteString("\n")
	}

	return result.String()
}

// processInput processes the input and returns the star pattern or error
func processInput(input string) (string, error) {
	num, err := validateInput(input)
	if err != nil {
		return "", err
	}

	return generateStarPattern(num), nil
}

func main() {
	var input string

	for {
		fmt.Print("Masukkan angka (angka positif): ")
		fmt.Scanln(&input)

		pattern, err := processInput(input)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}

		fmt.Print(pattern)
		break
	}
}
