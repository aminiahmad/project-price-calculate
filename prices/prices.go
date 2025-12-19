package prices

import "fmt"

type TaxIncludedPriceJob struct {
	Prices           []float64
	TaxRate          float64
	TaxIncludedPrice map[string]float64
}

func (job TaxIncludedPriceJob) Process() {
	result := map[string]float64{}
	for _, price := range job.Prices {
		result[fmt.Sprintf("%.2f", price)] = price * (1 + job.TaxRate)
	}
	fmt.Println(result)
}
func NewTaxIncludedPriceJob(taxRate float64) *TaxIncludedPriceJob {
	return &TaxIncludedPriceJob{
		TaxRate: taxRate,
		Prices:  []float64{19.99, 29.99, 4.99, 49.99, 9.99},
	}
}
