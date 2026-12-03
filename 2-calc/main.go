package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func sum(items []float64) float64 {
	result := 0.0
	for _, value := range items {
		result += value
	}
	return result
}

func main() {
	valueOfUser := bufio.NewScanner(os.Stdin)

	ops := map[string]func([]float64) (float64, error){
		"AVG": func(arrNumbers []float64) (float64, error) {
			if len(arrNumbers) == 0 {
				return 0, errors.New("empty input")
			}
			return sum(arrNumbers) / float64(len(arrNumbers)), nil
		},
		"SUM": func(arrNumbers []float64) (float64, error) {
			return sum(arrNumbers), nil
		},
		"MED": func(arrNumbers []float64) (float64, error) {
			return medianFloat(arrNumbers), nil
		},
	}
	for {
		typeOperationUser := getTypeOperation(valueOfUser)
		if typeOperationUser == "EXIT" {
			fmt.Println("bye")
			return
		}
		if _, ok := ops[typeOperationUser]; !ok {
			fmt.Println("Unknown operation, try again")
			continue
		}
		lineOfNumbers, err := getValueOfUser(valueOfUser)
		if err != nil {
			fmt.Println(err)
			continue
		}

		arrNumbers, err := convertStrToSlice(lineOfNumbers)
		if err != nil {
			fmt.Println(err)
			continue
		}
		result, err := ops[typeOperationUser](arrNumbers)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("%s = %.2f\n", typeOperationUser, result)
	}
}

func convertStrToSlice(values string) ([]float64, error) {
	line := strings.Split(values, ",")
	nums := make([]float64, 0, len(line))

	for _, value := range line {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		num, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return nil, errors.New("not all items in the row are numbers")
		}
		nums = append(nums, num)
	}
	if len(nums) == 0 {
		return nil, errors.New("empty line of numbers")
	}
	return nums, nil

}

func getValueOfUser(scan *bufio.Scanner) (string, error) {
	fmt.Println("Enter the numbers separated by commas")
	if !scan.Scan() {
		fmt.Println("bye")
		os.Exit(0)
	}
	return scan.Text(), nil

}

func getTypeOperation(scan *bufio.Scanner) string {
	fmt.Println("Enter type operation (AVG, SUM, MED) or EXIT for quit")
	if !scan.Scan() {
		os.Exit(0)
	}
	typeOperationToUpper := strings.ToUpper(strings.TrimSpace(scan.Text()))

	return typeOperationToUpper

}

func medianFloat(nums []float64) float64 {

	sorted := slices.Clone(nums)
	slices.Sort(sorted)

	n := len(sorted)
	mid := n / 2
	if n%2 == 1 {
		return float64(sorted[mid])
	}
	return float64(sorted[mid-1]+sorted[mid]) / 2.0
}
