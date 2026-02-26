package array

import (
	"fmt"
	"math"
)

// Given an array of prices where prices[i] is the price of a given stock on an ith day.
// maximize your profit by choosing a single day to buy one stock
// and choosing a different day in the future to sell that stock

func MaxProfit() (maxProfit int) {
	prices := []int{8, 4, 0, 2, 1, 9}
	maxProfit = 0
	minPrice := math.Inf(1)
	for i := 0; i < len(prices); i++ {
		minPrice = math.Min(minPrice, float64(prices[i]))
		maxProfit = int(
			math.Max(
				float64(maxProfit),
				float64(prices[i]-int(minPrice)),
			),
		)
	}
	fmt.Println("Max profit...", maxProfit)
	return
}
