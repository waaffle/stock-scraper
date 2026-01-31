package main

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/gocolly/colly/v2"
)

var tickers = []string{
	"AAPL",
	"MSFT",
	"ORCL",
	"TSLA",
	"NVDA",
	"PHOE",
	"SNDK",
	"META",
	"AMZN",
	"GOOG",
}

type Stock struct {
	Name        string
	Price       string
	Diff        string
	DiffPercent string
}

func main() {
	c := colly.NewCollector()

	stocks := []Stock{}

	c.OnRequest(func(r *colly.Request) {
		fmt.Println("Visiting", r.URL)
	})

	c.OnHTML(`section[data-testid="quote-hdr"]`, func(e *colly.HTMLElement) {
		stock := Stock{}
		stock.Name = e.ChildText(`h1`)
		fmt.Println("Name: ", stock.Name)
		stock.Price = e.ChildText(`span[data-testid="qsp-price"]`)
		fmt.Println("Price: ", stock.Price)
		stock.Diff = e.ChildText(`span[data-testid="qsp-price-change"]`)
		fmt.Println("Diff: ", stock.Diff)
		stock.DiffPercent = e.ChildText(`span[data-testid="qsp-price-change-percent"]`)
		fmt.Println("DiffPercent: ", stock.DiffPercent)

		stocks = append(stocks, stock)
	})

	for _, t := range tickers {
		c.Visit("https://finance.yahoo.com/quote/" + t + "/")
	}

	c.Wait()

	file, err := os.Create("stocks.csv")
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)

	writer.Write([]string{"Компания", "Цена", "Разница в цене", "Разница в цене в процентах"})
	for _, v := range stocks {
		row := []string{v.Name, v.Price, v.Diff, v.DiffPercent}
		writer.Write(row)
	}

	defer writer.Flush()
}
