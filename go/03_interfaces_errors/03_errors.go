package main

import (
	"errors"
	"fmt"
)

// Goのエラーは error インターフェース（Error() string メソッドを持つものなら何でもエラー）

// カスタムエラー型
type DivisionError struct {
	Dividend float64
	Divisor  float64
}

func (e *DivisionError) Error() string {
	return fmt.Sprintf("cannot divide %f by %f", e.Dividend, e.Divisor)
}

// エラーを返す関数
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, &DivisionError{Dividend: a, Divisor: b}
	}
	return a / b, nil
}

// エラーをラップして情報を追加
func processFile(filename string) error {
	// 何らかの処理でエラーが発生した想定
	baseErr := errors.New("file not found")
	return fmt.Errorf("processFile(%s): %w", filename, baseErr)
}

func main() {
	// 基本的なエラーハンドリング
	result, err := divide(10, 0)
	if err != nil {
		fmt.Println("エラー:", err)

		// カスタムエラー型を取り出す（型アサーション）
		var divErr *DivisionError
		if errors.As(err, &divErr) {
			fmt.Printf("詳細: 分子=%f, 分母=%f\n", divErr.Dividend, divErr.Divisor)
		}
	} else {
		fmt.Println("結果:", result)
	}

	// 正常系
	result, err = divide(10, 3)
	if err != nil {
		fmt.Println("エラー:", err)
	} else {
		fmt.Println("結果:", result)
	}

	// errors.Is と errors.As
	err = processFile("data.txt")
	fmt.Println("\nラップされたエラー:", err)

	// 元のエラーを取り出す
	fmt.Println("errors.Is(file not found):", errors.Is(err, errors.New("file not found"))) // false（ポインタが違う）
	// 正しくは errors.Is は文字列比較ではない。カスタムエラーの場合は Is メソッドを実装するか、
	// 同じインスタンスを使う必要がある。ここでは errors.Unwrap の例。
	fmt.Println("Unwrap:", errors.Unwrap(err))

	// panic と recover（通常のエラー処理では使わない。本当に致命的な時だけ）
	// safeDiv でデモ
	safeDiv(10, 0)
	fmt.Println("safeDivの後も実行される") // ← ここは実行される
}

// panic から recover する例
func safeDiv(a, b int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("panicをrecoverしました:", r)
		}
	}()

	if b == 0 {
		panic("division by zero!")
	}
	fmt.Println("safeDiv結果:", a/b)
}
