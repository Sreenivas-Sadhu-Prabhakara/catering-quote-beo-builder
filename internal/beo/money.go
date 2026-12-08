package beo

import (
	"fmt"
	"strconv"
	"strings"
)

// Money is an amount in minor units: paise for rupees, centavos for pesos.
// Every price, cost and tax in this package is one of these, so no figure on a
// quote ever passes through a binary float.
type Money int64

// Market picks the currency, the name of the tax line and the digit grouping.
type Market string

const (
	India       Market = "IN"
	Philippines Market = "PH"
)

// Valid reports whether m is a market this tool knows.
func (m Market) Valid() bool { return m == India || m == Philippines }

// Symbol is the currency sign printed before an amount.
func (m Market) Symbol() string {
	if m == Philippines {
		return "₱"
	}
	return "₹"
}

// Format prints an amount the way the market writes it: Indian lakh/crore
// grouping for rupees (₹1,23,456.00), thousands grouping for pesos
// (₱123,456.00).
func (m Market) Format(v Money) string {
	sign := ""
	n := int64(v)
	if n < 0 {
		sign = "-"
		n = -n
	}
	whole := strconv.FormatInt(n/100, 10)
	return fmt.Sprintf("%s%s%s.%02d", sign, m.Symbol(), group(whole, m == India), n%100)
}

// group inserts commas: the last three digits, then pairs (Indian) or threes.
func group(digits string, indian bool) string {
	if len(digits) <= 3 {
		return digits
	}
	head, tail := digits[:len(digits)-3], digits[len(digits)-3:]
	step := 3
	if indian {
		step = 2
	}
	var parts []string
	for len(head) > step {
		parts = append([]string{head[len(head)-step:]}, parts...)
		head = head[:len(head)-step]
	}
	parts = append([]string{head}, parts...)
	return strings.Join(parts, ",") + "," + tail
}

// FormatPercent prints basis points as a percentage: 500 -> "5%", 1250 -> "12.5%".
func FormatPercent(bps int64) string {
	s := strconv.FormatInt(bps/100, 10)
	if r := bps % 100; r != 0 {
		s += strings.TrimRight(fmt.Sprintf(".%02d", r), "0")
	}
	return s + "%"
}

// mulDivRound returns a*b/d rounded half up, for non-negative a, b and positive d.
func mulDivRound(a, b, d int64) int64 { return (a*b + d/2) / d }

// mulDivCeil returns a*b/d rounded up, for non-negative a, b and positive d.
func mulDivCeil(a, b, d int64) int64 { return (a*b + d - 1) / d }

// ceilDiv is a/b rounded up for non-negative a and positive b.
func ceilDiv(a, b int64) int64 { return (a + b - 1) / b }
