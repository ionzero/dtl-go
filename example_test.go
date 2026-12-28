package dtl_test

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ionzero.com/dtl/v7"
)

func Example() {
	engine, err := dtl.New(dtl.WithTimezone("America/Denver"), dtl.WithTimeLimit(time.Second))
	if err != nil {
		panic(err)
	}
	type Order struct {
		Price    float64 `json:"price"`
		Quantity int     `json:"quantity"`
	}
	total, err := engine.Apply(context.Background(), Order{2.5, 4}, "(: $price * $quantity :)")
	fmt.Println(total, err)
	// Output: 10 <nil>
}

func ExampleEngine_ApplyTo() {
	engine, _ := dtl.New()
	people := []map[string]any{{"name": "Ann", "age": 41}, {"name": "Bob", "age": 17}}
	adults := "(: map(grep($. '(: $item.age >= 18 :)') '(: $item.name :)') :)"
	var names []string
	err := engine.ApplyTo(context.Background(), &names, people, adults)
	fmt.Println(names, err)
	// Output: [Ann] <nil>
}

func ExampleEngine_Register() {
	engine, _ := dtl.New()
	prices := map[string]float64{"pen": 1.5}
	_ = engine.Register("price_of", dtl.KindText, func(call *dtl.Call, args []any) (any, error) {
		if price, ok := prices[args[0].(string)]; ok {
			return price, nil
		}
		return dtl.Undefined, nil
	})
	result, err := engine.Apply(context.Background(), nil, "(: [price_of('pen') (price_of('cup') || 0)] :)")
	fmt.Println(result, err)
	// Output: [1.5 0] <nil>
}

func ExampleError() {
	engine, _ := dtl.New()
	_, err := engine.Apply(context.Background(), nil, "(: 1 + :)")
	fmt.Println(errors.Is(err, dtl.ErrParse))
	// Output: true
}
