package prices

import (
	"fmt"

	"github.com/aminiahmad/project-price-calculate/conversions"
	"github.com/aminiahmad/project-price-calculate/iomanager"
)

type TaxIncludedPriceJob struct {
	ioManager        iomanager.IOManager `json:"-"`
	Prices           []float64           `json:"prices"`
	TaxRate          float64             `json:"tax_rate"`
	TaxIncludedPrice map[string]string   `json:"tax_included_price"`
}

func (job *TaxIncludedPriceJob) LoadData() error {
	lines, err := job.ioManager.ReadLine()
	if err != nil {
		return err
	}
	prices, err := conversions.StringToFloat(lines)
	if err != nil {
		return err
	}
	job.Prices = prices
	return nil
}

func (job *TaxIncludedPriceJob) Process() error {
	err := job.LoadData()
	if err != nil {
		return err
	}
	result := map[string]string{}
	for _, price := range job.Prices {
		taxIncludedPrice := price + (price * job.TaxRate)
		result[fmt.Sprintf("%.2f", price)] = fmt.Sprintf("%.2f", taxIncludedPrice)
	}
	job.TaxIncludedPrice = result
	return job.ioManager.WriteResult(job)
}
func NewTaxIncludedPriceJob(iom iomanager.IOManager, taxRate float64) *TaxIncludedPriceJob {
	return &TaxIncludedPriceJob{
		ioManager: iom,
		TaxRate:   taxRate,
		Prices:    []float64{},
	}
}
