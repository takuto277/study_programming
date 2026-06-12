package main

import "fmt"

func main() {
	// 型を明示した変数宣言
	var name string = "Go言語"
	var age int = 15
	var version float64 = 1.21
	var isFun bool = true

	fmt.Println(name, age, version, isFun)

	// 型推論（:= で宣言）
	lang := "Go"
	year := 2009
	pi := 3.14

	fmt.Println(lang, year, pi)

	// 定数
	const author = "Google"
	fmt.Println(author)

	// 複数宣言
	var x, y, z int = 1, 2, 3
	fmt.Println(x, y, z)

	// ゼロ値（初期化しない場合のデフォルト値）
	var defaultInt int
	var defaultStr string
	var defaultBool bool
	fmt.Printf("zero values: int=%d, string=%q, bool=%t\n", defaultInt, defaultStr, defaultBool)
}
