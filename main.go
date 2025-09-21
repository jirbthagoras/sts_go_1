package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// Prompt user for filename input
	fmt.Print("Masukkan nama file input (contoh: input.txt): ")
	
	var inputFile string
	_, err := fmt.Scanln(&inputFile)
	if err != nil {
		fmt.Printf("Error membaca input: %v\n", err)
		return
	}

	// Check if input file exists
	if _, err := os.Stat(inputFile); os.IsNotExist(err) {
		fmt.Printf("Error: File '%s' tidak ditemukan\n", inputFile)
		return
	}

	// Read and process the file
	numbers, err := readNumbersFromFile(inputFile)
	if err != nil {
		fmt.Printf("Error membaca file: %v\n", err)
		return
	}

	if len(numbers) == 0 {
		fmt.Println("File tidak mengandung angka yang valid")
		return
	}

	// Sort numbers in ascending order
	sort.Ints(numbers)

	// Generate output filename
	outputFile := generateOutputFilename(inputFile)

	// Write sorted numbers to output file
	err = writeSortedNumbers(outputFile, numbers)
	if err != nil {
		fmt.Printf("Error menulis file output: %v\n", err)
		return
	}

	fmt.Printf("Program berhasil!\n")
	fmt.Printf("File input: %s\n", inputFile)
	fmt.Printf("File output: %s\n", outputFile)
	fmt.Printf("Jumlah angka yang diurutkan: %d\n", len(numbers))
}

// readNumbersFromFile reads numbers from the input file
func readNumbersFromFile(filename string) ([]int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var numbers []int
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue // Skip empty lines
		}

		// Convert string to integer
		num, err := strconv.Atoi(line)
		if err != nil {
			fmt.Printf("Warning: '%s' bukan angka yang valid, diabaikan\n", line)
			continue
		}

		numbers = append(numbers, num)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return numbers, nil
}

// generateOutputFilename creates output filename with _sorted suffix
func generateOutputFilename(inputFile string) string {
	ext := filepath.Ext(inputFile)
	nameWithoutExt := strings.TrimSuffix(inputFile, ext)
	return nameWithoutExt + "_sorted" + ext
}

// writeSortedNumbers writes the sorted numbers to output file
func writeSortedNumbers(filename string, numbers []int) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	for _, num := range numbers {
		_, err := writer.WriteString(fmt.Sprintf("%d\n", num))
		if err != nil {
			return err
		}
	}

	return nil
}
