package main

import "fmt"

func main() {
	// 配列（固定長・あまり使わない）
	var arr [3]int = [3]int{1, 2, 3}
	fmt.Println("配列:", arr)

	// スライス（可変長・これが主力）
	// リテラルでの作成
	sl := []int{10, 20, 30}
	fmt.Println("スライス:", sl, "len:", len(sl), "cap:", cap(sl))

	// makeで作成（長さと容量を指定）
	sl2 := make([]int, 3, 5) // len=3, cap=5
	fmt.Println("make:", sl2, "len:", len(sl2), "cap:", cap(sl2))

	// appendで要素追加
	sl = append(sl, 40, 50)
	fmt.Println("append後:", sl, "len:", len(sl), "cap:", cap(sl))

	// スライスの結合（append + ...）
	s1 := []int{1, 2}
	s2 := []int{3, 4}
	s1 = append(s1, s2...)
	fmt.Println("結合:", s1)

	// 部分スライス（スライシング）
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Println("nums[2:5] =", nums[2:5])   // インデックス2から5の手前まで
	fmt.Println("nums[:3] =", nums[:3])     // 先頭から
	fmt.Println("nums[7:] =", nums[7:])     // 7から最後まで
	fmt.Println("nums[:] =", nums[:])       // 全要素

	// スライスは参照型 → 元配列を共有する
	origin := []int{1, 2, 3, 4, 5}
	part := origin[1:3] // [2, 3]
	part[0] = 99
	fmt.Println("origin:", origin) // [1, 99, 3, 4, 5] ← 変わってる！

	// copyで独立したスライスを作る
	origin2 := []int{1, 2, 3, 4, 5}
	dest := make([]int, len(origin2))
	copy(dest, origin2)
	dest[0] = 100
	fmt.Println("copy後 origin2:", origin2) // [1, 2, 3, 4, 5] ← 変わらない
	fmt.Println("copy後 dest:", dest)       // [100, 2, 3, 4, 5]
}
