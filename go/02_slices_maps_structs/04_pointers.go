package main

import "fmt"

// 値渡し：値のコピーが渡されるので元の値は変わらない
func noChange(n int) {
	n = 100
}

// ポインタ渡し：アドレスが渡されるので元の値を変更できる
func change(n *int) {
	*n = 100
}

type Person struct {
	Name string
	Age  int
}

// 値渡し：構造体もコピーされる
func birthdayValue(p Person) {
	p.Age++
}

// ポインタ渡し：構造体を指すアドレス
func birthdayPointer(p *Person) {
	p.Age++ // (*p).Age++ と同じ
}

func main() {
	// ポインタの基本
	x := 10
	var ptr *int = &x
	fmt.Println("x:", x)             // 10
	fmt.Println("ptr:", ptr)         // アドレス（例: 0xc000012028）
	fmt.Println("*ptr:", *ptr)       // 10（デリファレンス）

	*ptr = 20 // ポインタ経由で値を変更
	fmt.Println("x after *ptr=20:", x) // 20

	// 値渡し vs ポインタ渡し
	n := 10
	noChange(n)
	fmt.Println("after noChange:", n) // 10（変わらない）

	change(&n)
	fmt.Println("after change:", n)   // 100（変わる）

	// 構造体の値渡し vs ポインタ渡し
	p1 := Person{Name: "太郎", Age: 20}
	birthdayValue(p1)
	fmt.Println("birthdayValue:", p1.Age) // 20（変わらない）

	p2 := Person{Name: "花子", Age: 20}
	birthdayPointer(&p2)
	fmt.Println("birthdayPointer:", p2.Age) // 21（変わる）

	// new でポインタを作る
	p3 := new(Person) // &Person{} と同じ
	p3.Name = "一郎"
	p3.Age = 30
	fmt.Printf("p3: %+v\n", *p3)
}
