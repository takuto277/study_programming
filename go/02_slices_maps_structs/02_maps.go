package main

import "fmt"

func main() {
	// マップの宣言と初期化
	// 方法1: make
	m1 := make(map[string]int)
	m1["apple"] = 100
	m1["banana"] = 200
	fmt.Println("m1:", m1)

	// 方法2: リテラル
	m2 := map[string]string{
		"ja": "日本語",
		"en": "英語",
		"fr": "フランス語",
	}
	fmt.Println("m2:", m2)

	// 値の取得
	fmt.Println("apple:", m1["apple"])

	// 存在しないキー → ゼロ値が返る
	fmt.Println("grape:", m1["grape"]) // 0

	// 存在確認（ok イディオム）
	value, ok := m1["grape"]
	if ok {
		fmt.Println("grapeはある:", value)
	} else {
		fmt.Println("grapeはない")
	}

	// 簡潔に
	if v, ok := m1["apple"]; ok {
		fmt.Println("appleあった:", v)
	}

	// 削除
	delete(m1, "banana")
	fmt.Println("banana削除後:", m1)

	// 全キーをループ（順序は保証されない！）
	m3 := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4, "e": 5}
	for key, value := range m3 {
		fmt.Printf("%s=%d ", key, value)
	}
	fmt.Println()
}
