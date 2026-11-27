// ネザー座標の計算。自作ツールサーバーの外部ツールのサンプル（Go）。
//
// オーバーワールドの座標を入れるとネザーの座標を、ネザーの座標を入れるとオーバーワールドの座標を出す。
// ネザーの 1 ブロックは、オーバーワールドの 8 ブロックにあたる（Y はそのまま）。
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// 計算の向き
const (
	toNether    = "o" // オーバーワールド → ネザー
	toOverworld = "n" // ネザー → オーバーワールド
)

// convert は X と Z を変換する。ネザーへは 8 で割って切り捨て、オーバーワールドへは 8 をかける
func convert(mode string, x, z int) (int, int) {
	if mode == toNether {
		return floorDiv(x, 8), floorDiv(z, 8)
	}
	return x * 8, z * 8
}

// floorDiv はマイナスでも小さい方に切り捨てる割り算（ゲームのブロック座標と同じ）
func floorDiv(a, b int) int {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

// parseCoords は「X Z」か「X Y Z」の形を読む。Y は計算に使わないので捨てる
func parseCoords(line string) (int, int, error) {
	fields := strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == ',' || r == '\t' || r == '、' })
	if len(fields) != 2 && len(fields) != 3 {
		return 0, 0, fmt.Errorf("「X Z」か「X Y Z」の形で入れてください")
	}
	nums := make([]int, len(fields))
	for i, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			return 0, 0, fmt.Errorf("%q は数ではありません", f)
		}
		nums[i] = n
	}
	return nums[0], nums[len(nums)-1], nil
}

func main() {
	in := bufio.NewScanner(os.Stdin)
	mode := toNether
	fmt.Println("ネザー座標の計算")
	fmt.Println("  座標を「X Z」か「X Y Z」で入れて Enter。o：オーバーワールド→ネザー、n：ネザー→オーバーワールド、q：終わる")
	for {
		if mode == toNether {
			fmt.Print("[オーバーワールド → ネザー] > ")
		} else {
			fmt.Print("[ネザー → オーバーワールド] > ")
		}
		if !in.Scan() {
			return
		}
		line := strings.TrimSpace(in.Text())
		switch strings.ToLower(line) {
		case "":
			continue
		case "q":
			return
		case toNether, toOverworld:
			mode = strings.ToLower(line)
			continue
		}
		x, z, err := parseCoords(line)
		if err != nil {
			fmt.Println("  " + err.Error())
			continue
		}
		cx, cz := convert(mode, x, z)
		fmt.Printf("  X %d  Z %d\n", cx, cz)
	}
}
