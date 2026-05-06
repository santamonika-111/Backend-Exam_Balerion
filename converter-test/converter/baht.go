package converter

import (
	"strings"

	"github.com/shopspring/decimal"
)

var units = []string{"", "หนึ่ง", "สอง", "สาม", "สี่", "ห้า", "หก", "เจ็ด", "แปด", "เก้า"}
var positions = []string{"", "สิบ", "ร้อย", "พัน", "หมื่น", "แสน"}

func ConvertToThaiBaht(d decimal.Decimal) string {
	if d.IsNegative() {
		return "number can not less than 0"
	}

	intPart := d.IntPart()

	fraction := d.Sub(decimal.NewFromInt(intPart)).
		Mul(decimal.NewFromInt(100)).
		Round(0)

	fractionPart := int(fraction.IntPart())

	result := convertInteger(int(intPart)) + "บาท"

	if fractionPart == 0 {
		result += "ถ้วน"
	} else {
		result += convertInteger(fractionPart) + "สตางค์"
	}

	return result
}

func convertInteger(n int) string {
	if n == 0 {
		return "ศูนย์"
	}

	result := ""
	position := 0

	for n > 0 {
		digit := n % 10

		switch position {
		case 0: // หน่วย
			if digit == 1 && n > 10 {
				result = "เอ็ด" + result
			} else if digit > 0 {
				result = units[digit] + result
			}
		case 1: // สิบ
			if digit == 2 {
				result = "ยี่สิบ" + result
			} else if digit == 1 {
				result = "สิบ" + result
			} else if digit > 0 {
				result = units[digit] + "สิบ" + result
			}
		default:
			if digit > 0 {
				result = units[digit] + positions[position] + result
			}
		}

		n /= 10
		position++
	}

	return strings.TrimSpace(result)
}