package main

import (
	"fmt"
	"sync"
	"time"
)

type OrderType string

const (
	Buy  OrderType = "BUY"
	Sell OrderType = "SELL"
)

type Order struct {
	ID        int
	Type      OrderType
	Price     float64
	Quantity  int
	Timestamp time.Time
}

type Trade struct {
	BuyOrderID  int
	SellOrderID int
	Price       float64
	Quantity    int
}

type OrderBook struct {
	BuyOrders  []Order
	SellOrders []Order
	mu         sync.Mutex
}

func (ob *OrderBook) Match() []Trade {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	var trades []Trade

	for len(ob.BuyOrders) > 0 && len(ob.SellOrders) > 0 {
		buy := &ob.BuyOrders[0]
		sell := &ob.SellOrders[0]

		if buy.Price >= sell.Price {
			qty := min(buy.Quantity, sell.Quantity)

			trade := Trade{
				BuyOrderID:  buy.ID,
				SellOrderID: sell.ID,
				Price:       sell.Price,
				Quantity:    qty,
			}

			trades = append(trades, trade)

			buy.Quantity -= qty
			sell.Quantity -= qty

			if buy.Quantity == 0 {
				ob.BuyOrders = ob.BuyOrders[1:]

			}
			if sell.Quantity == 0 {
				ob.SellOrders = ob.SellOrders[1:]

			}
		} else {
			break
		}
	}
	return trades
}

func mactchingEngine(orderChan chan Order, ob *OrderBook) {
	for order := range orderChan {
		ob.mu.Lock()

		if order.Type == Buy {
			ob.BuyOrders = append(ob.BuyOrders, order)
		} else {
			ob.SellOrders = append(ob.SellOrders, order)
		}

		ob.mu.Unlock()

		trades := ob.Match()
		for _, trade := range trades {
			fmt.Printf("Trade Exectued %+v\n", trade)
		}
	}
}

func main() {
	orderChan := make(chan Order)
	OrderBook := &OrderBook{}

	go mactchingEngine(orderChan, OrderBook)

	for i := 1; i <= 5; i++ {
		go func(id int) {
			orderChan <- Order{
				ID:        id,
				Type:      Buy,
				Price:     100 + float64(id),
				Quantity:  10,
				Timestamp: time.Now(),
			}
		}(i)
	}

	for i := 6; i <= 10; i++ {
		go func(id int) {
			orderChan <- Order{
				ID:        id,
				Type:      Sell,
				Price:     102,
				Quantity:  5,
				Timestamp: time.Now(),
			}

		}(i)
	}
	time.Sleep(2 * time.Second)

}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
