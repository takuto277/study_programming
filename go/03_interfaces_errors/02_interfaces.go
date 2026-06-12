package main

import (
	"fmt"
	"math"
)

// インターフェースは「メソッドの集合」を定義する
type Shape interface {
	Area() float64
}

// 具体的な型たち
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

// インターフェースを引数に取る関数（どんな図形でも受け取れる）
func printArea(s Shape) {
	fmt.Printf("Area of %T: %.2f\n", s, s.Area())
}

// ----- 空インターフェース -----
// interface{} は任意の型を受け取れる（Go 1.18以降は any も使える）
func describe(v interface{}) {
	fmt.Printf("Value: %v, Type: %T\n", v, v)
}

// ----- 型スイッチ -----
func do(i interface{}) {
	switch v := i.(type) {
	case int:
		fmt.Printf("int: %d (×2 = %d)\n", v, v*2)
	case string:
		fmt.Printf("string: %s (len=%d)\n", v, len(v))
	case bool:
		fmt.Printf("bool: %t\n", v)
	default:
		fmt.Printf("unknown type: %T\n", v)
	}
}

// ----- 型アサーション -----
func checkType(i interface{}) {
	// カンマokイディオムで安全に型アサーション
	if s, ok := i.(string); ok {
		fmt.Println("stringだよ:", s)
	} else {
		fmt.Println("stringじゃないよ")
	}
}

func main() {
	c := Circle{Radius: 5}
	s := Square{Side: 4}

	// 同じインターフェースで異なる型を扱える（ポリモーフィズム）
	printArea(c)
	printArea(s)

	// スライスに異なる型を混ぜて格納
	shapes := []Shape{c, s, Circle{Radius: 10}, Square{Side: 6}}
	for _, shape := range shapes {
		printArea(shape)
	}

	// 空インターフェース
	describe(42)
	describe("hello")
	describe(true)

	// 型スイッチ
	do(42)
	do("hello")
	do(true)
	do(3.14)

	// 型アサーション
	checkType("こんにちは")
	checkType(100)
}
