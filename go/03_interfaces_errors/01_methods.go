package main

import "fmt"

type Rectangle struct {
	Width  float64
	Height float64
}

// 値レシーバのメソッド（読み取りのみ。呼び出し時にコピーされる）
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// ポインタレシーバのメソッド（値を変更できる）
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

// メソッドチェーンも可能（ポインタレシーバなら自分を返せる）
func (r *Rectangle) SetSize(w, h float64) *Rectangle {
	r.Width = w
	r.Height = h
	return r
}

// 任意の型にメソッドを定義できる（typeで定義した型に限る）
type MyInt int

func (m MyInt) Double() MyInt {
	return m * 2
}

func main() {
	rect := Rectangle{Width: 10, Height: 5}

	// 値レシーバの呼び出し
	fmt.Println("面積:", rect.Area())

	// ポインタレシーバの呼び出し（&rect と書かなくても自動で解決される）
	rect.Scale(2)
	fmt.Printf("2倍後: Width=%.0f, Height=%.0f\n", rect.Width, rect.Height)
	fmt.Println("2倍後の面積:", rect.Area())

	// メソッドチェーン
	rect.SetSize(100, 50).Scale(0.5)
	fmt.Printf("SetSize+Scale後: Width=%.0f, Height=%.0f\n", rect.Width, rect.Height)

	// 独自型のメソッド
	n := MyInt(5)
	fmt.Println("Double:", n.Double())
}
