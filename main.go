package main

import (
	"github.com/aminiahmad/project-price-calculate/prices"
)

func main() {

	taxRates := []float64{0, 0.07, 0.05, 0.09, 0.06}

	for _, taxRate := range taxRates {
		pricesJob := prices.NewTaxIncludedPriceJob(taxRate)
		pricesJob.Process()
	}
}
