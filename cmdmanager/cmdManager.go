package cmdmanager

import "fmt"

type CMDManager struct {
}

func (cm CMDManager) ReadLine() ([]string, error) {

	prices := []string{}
	fmt.Println("Reading line from CMD")
	for {
		var price string
		fmt.Print(" enter your price:")
		fmt.Scan(&price)
		prices = append(prices, price)
		if price == "0" {
			break
		}
	}
	return prices, nil
}

func (cm CMDManager) WriteResult(data any) error {
	fmt.Println(data)
	return nil
}

func New() CMDManager {
	return CMDManager{}
}
