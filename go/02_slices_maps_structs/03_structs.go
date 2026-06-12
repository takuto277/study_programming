package main

import "fmt"

// 構造体の定義（フィールド名の先頭が大文字なら公開、小文字なら非公開）
type User struct {
	ID   int
	Name string
	Age  int
}

type Point struct {
	X, Y int // 同じ型ならまとめられる
}

func main() {
	// 方法1: フィールド名を指定して初期化（順序は不問）
	u1 := User{
		ID:   1,
		Name: "田中太郎",
		Age:  30,
	}
	fmt.Printf("u1: %+v\n", u1)
	fmt.Println("Name:", u1.Name)

	// 方法2: フィールドの順序で初期化（非推奨）
	p := Point{10, 20}
	fmt.Println("p:", p)

	// 方法3: ゼロ値で初期化
	var u2 User
	fmt.Printf("u2 (zero): %+v\n", u2)

	// フィールドにアクセス
	u1.Age = 31
	fmt.Println("Age after:", u1.Age)

	// ポインタ経由でも . でアクセス可能
	u3 := &User{ID: 2, Name: "鈴木花子", Age: 25}
	fmt.Println(u3.Name) // (*u3).Name と書かなくてよい

	// 埋め込み（継承のようなもの）
	type Admin struct {
		User        // 埋め込み
		Role  string
	}
	admin := Admin{
		User: User{ID: 3, Name: "管理者", Age: 40},
		Role: "super",
	}
	fmt.Println("admin.Name:", admin.Name)       // Userのフィールドを直接参照できる
	fmt.Println("admin.Role:", admin.Role)
	fmt.Printf("admin: %+v\n", admin)
}
