package main

import (
	"fmt"

	"github.com/aminiahmad/project-price-calculate/filemanager"
	"github.com/aminiahmad/project-price-calculate/prices"
)

func main() {

	taxRates := []float64{0, 0.07, 0.05, 0.09, 0.06}
	for _, taxRate := range taxRates {
		fm := filemanager.New("prices.txt", fmt.Sprintf("result_%.0f.json", taxRate*100))
		//cm := cmdmanager.New()
		pricesJob := prices.NewTaxIncludedPriceJob(fm, taxRate)
		err := pricesJob.Process()
		if err != nil {
			fmt.Println("could not process the job")
			fmt.Println(err)
		}
	}
}
