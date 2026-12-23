package utils

import (
	"fmt"
	"math"
)

// TokensPerMillion 百万Token单位
const TokensPerMillion = 1_000_000

// MillionToTokens 前端百万Token -> 数据库精确Token数 (<0 统一存为 -1 表示不限制)
func MillionToTokens(million float64) (int64, error) {
	if math.IsNaN(million) || math.IsInf(million, 0) {
		return 0, fmt.Errorf("invalid quota value")
	}
	if million < 0 {
		return -1, nil
	}
	return int64(math.Round(million * TokensPerMillion)), nil
}

// TokensToMillion 数据库精确Token数 -> 前端百万Token (保留4位小数, -1表示不限制)
func TokensToMillion(tokens int64) float64 {
	if tokens < 0 {
		return -1
	}
	val := float64(tokens) / float64(TokensPerMillion)
	return math.Round(val*10000) / 10000
}
