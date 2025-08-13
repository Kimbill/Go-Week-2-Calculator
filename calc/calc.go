package calc

import (
	"errors"
	"strconv"
	"strings"
)

var (
	ErrInvalidExpr   = errors.New("invalid expression")
	ErrMixedOperator = errors.New("mixed operators not allowed")
	ErrNoOperator    = errors.New("no operator found")
)

// Calculate takes a variable number of expression strings and returns
// a result for each expression (same length as inputs).
func Calculate(expressions ...string) ([]float64, error) {
	results := make([]float64, 0, len(expressions))
	for _, expr := range expressions {
		op, nums, err := parseExpression(expr)
		if err != nil {
			return nil, err
		}
		var res float64
		switch op {
		case '+':
			res = Add(nums)
		case '-':
			res = Subtract(nums) // left-associative
		case '*':
			res = Multiply(nums)
		case '/':
			res = Divide(nums) // left-associative
		default:
			return nil, ErrInvalidExpr
		}
		results = append(results, res)
	}
	return results, nil
}

// parseExpression detects the single operator used, splits into numbers, and parses to float64.
func parseExpression(expr string) (rune, []float64, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return 0, nil, ErrInvalidExpr
	}

	ops := []rune{'+', '-', '*', '/'}
	var found rune
	for _, o := range ops {
		if strings.ContainsRune(expr, o) {
			if found != 0 {
				return 0, nil, ErrMixedOperator
			}
			found = o
		}
	}
	if found == 0 {
		return 0, nil, ErrNoOperator
	}

	parts := strings.Split(expr, string(found))
	if len(parts) < 2 {
		return 0, nil, ErrInvalidExpr
	}

	nums := make([]float64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			return 0, nil, ErrInvalidExpr
		}
		f, err := strconv.ParseFloat(p, 64)
		if err != nil {
			return 0, nil, err
		}
		nums = append(nums, f)
	}
	return found, nums, nil
}

// Operator functions:

func Add(nums []float64) float64 {
	var sum float64
	for _, n := range nums {
		sum += n
	}
	return sum
}

func Subtract(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}
	res := nums[0]
	for i := 1; i < len(nums); i++ {
		res -= nums[i]
	}
	return res
}

func Multiply(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}
	res := 1.0
	for _, n := range nums {
		res *= n
	}
	return res
}

func Divide(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}
	res := nums[0]
	for i := 1; i < len(nums); i++ {
		res /= nums[i]
	}
	return res
}