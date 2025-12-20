package prices

import (
	"fmt"

	"github.com/aminiahmad/project-price-calculate/conversions"
	"github.com/aminiahmad/project-price-calculate/filemanager"
)

type TaxIncludedPriceJob struct {
	ioManager        filemanager.FileManager
	Prices           []float64
	TaxRate          float64
	TaxIncludedPrice map[string]string
}

func (job *TaxIncludedPriceJob) LoadData() {
	lines, err := job.ioManager.ReadLine()
	if err != nil {
		fmt.Println(err)
		return
	}
	prices, err := conversions.StringToFloat(lines)
	if err != nil {
		fmt.Println(err)
		return
	}
	job.Prices = prices
}

func (job *TaxIncludedPriceJob) Process() {
	job.LoadData()
	result := map[string]string{}
	for _, price := range job.Prices {
		taxIncludedPrice := price + (price * job.TaxRate)
		result[fmt.Sprintf("%.2f", price)] = fmt.Sprintf("%.2f", taxIncludedPrice)
	}
	job.TaxIncludedPrice = result
	job.ioManager.WriteResult(job)
}
func NewTaxIncludedPriceJob(fm filemanager.FileManager, taxRate float64) *TaxIncludedPriceJob {
	return &TaxIncludedPriceJob{
		ioManager: fm,
		TaxRate:   taxRate,
		Prices:    []float64{},
	}
}
