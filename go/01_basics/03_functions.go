package main

import "fmt"

// 基本的な関数：引数2つ、戻り値1つ
func add(a, b int) int {
	return a + b
}

// 複数の戻り値を返す関数
func divmod(a, b int) (int, int) {
	return a / b, a % b
}

// エラーも戻り値の一部（Goの定番パターン）
func safeDiv(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

// 可変長引数
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	// 基本的な呼び出し
	result := add(3, 5)
	fmt.Println("3 + 5 =", result)

	// 複数戻り値を受け取る
	quotient, remainder := divmod(10, 3)
	fmt.Printf("10 ÷ 3 = %d 余り %d\n", quotient, remainder)

	// エラーハンドリング
	if result, err := safeDiv(10, 0); err != nil {
		fmt.Println("エラー:", err)
	} else {
		fmt.Println("10 ÷ 0 =", result)
	}

	// 可変長引数
	fmt.Println("sum(1,2,3,4,5) =", sum(1, 2, 3, 4, 5))

	// _ で不要な戻り値を捨てる
	q, _ := divmod(20, 7)
	fmt.Println("20 ÷ 7 =", q)
}
