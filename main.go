package main

import "fmt"

func main() {

	prices := []float64{19.99, 29.99, 4.99, 49.99, 9.99}
	taxRates := []float64{0, 0.07, 0.05, 0.09, 0.06}

	result := make(map[float64][]float64)

	for _, taxRate := range taxRates {
		taxIncludedPrices := make([]float64, len(prices))
		for indexPrice, price := range prices {
			taxIncludedPrices[indexPrice] = price * (1 + taxRate)
		}
		result[taxRate] = taxIncludedPrices
	}
	fmt.Println(result)
}
