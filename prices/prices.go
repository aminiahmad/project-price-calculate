package prices

import (
	"bufio"
	"fmt"
	"os"

	"github.com/aminiahmad/project-price-calculate/conversions"
)

type TaxIncludedPriceJob struct {
	Prices           []float64
	TaxRate          float64
	TaxIncludedPrice map[string]float64
}

func (job *TaxIncludedPriceJob) LoadData() {
	file, err := os.Open("prices.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	lines := []string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	err = scanner.Err()
	if err != nil {
		fmt.Println("Error reading file:", err)
		file.Close()
		return
	}

	prices, err := conversions.StringToFloat(lines)
	if err != nil {
		fmt.Println(err)
		file.Close()
		return
	}
	job.Prices = prices
	file.Close()

}
func (job *TaxIncludedPriceJob) Process() {
	job.LoadData()
	result := map[string]string{}
	for _, price := range job.Prices {
		taxIncludedPrice := price + (price * job.TaxRate)
		result[fmt.Sprintf("%.2f", price)] = fmt.Sprintf("%.2f", taxIncludedPrice)
	}
	fmt.Println(result)
}
func NewTaxIncludedPriceJob(taxRate float64) *TaxIncludedPriceJob {
	return &TaxIncludedPriceJob{
		TaxRate: taxRate,
		Prices:  []float64{},
	}
}
