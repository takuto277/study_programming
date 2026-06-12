package main

import "fmt"

func main() {
	// ----- if -----
	score := 85
	if score >= 90 {
		fmt.Println("A")
	} else if score >= 80 {
		fmt.Println("B")
	} else if score >= 70 {
		fmt.Println("C")
	} else {
		fmt.Println("D")
	}

	// if文の中で変数を宣言（スコープはifブロック内のみ）
	if n := 10; n > 5 {
		fmt.Println("n is greater than 5")
	}
	// fmt.Println(n) // コンパイルエラー：nはここでは見えない

	// ----- for -----
	// 通常のfor
	for i := 0; i < 5; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// while相当（Goにはwhileがない）
	count := 0
	for count < 3 {
		fmt.Println("count:", count)
		count++
	}

	// 無限ループ
	// for {
	// 	fmt.Println("infinite")
	// 	break
	// }

	// rangeを使った繰り返し
	numbers := []int{10, 20, 30, 40, 50}
	for i, v := range numbers {
		fmt.Printf("numbers[%d] = %d\n", i, v)
	}

	// インデックス不要なら _ で捨てる
	for _, v := range numbers {
		fmt.Print(v, " ")
	}
	fmt.Println()

	// ----- switch -----
	day := "月"
	switch day {
	case "月", "火", "水", "木", "金":
		fmt.Println("平日")
	case "土", "日":
		fmt.Println("休日")
	default:
		fmt.Println("不明")
	}

	// 条件式を使ったswitch
	n := 42
	switch {
	case n < 0:
		fmt.Println("負の数")
	case n == 0:
		fmt.Println("ゼロ")
	case n > 0:
		fmt.Println("正の数")
	}
}
