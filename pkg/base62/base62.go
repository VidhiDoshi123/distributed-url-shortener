package base62

import (
	"errors"
	"strings"
)

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const base = uint64(len(alphabet))

// ErrInvalidCharacter is returned when a non-base62 character is found during decoding.
var ErrInvalidCharacter = errors.New("invalid character in base62 string")

// Encode converts a uint64 number to a base62 string.
func Encode(num uint64) string {
	if num == 0 {
		return string(alphabet[0])
	}

	var sb strings.Builder
	for num > 0 {
		rem := num % base
		sb.WriteByte(alphabet[rem])
		num = num / base
	}

	// Reverse the string to keep standard significant digit order
	runes := []rune(sb.String())
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Decode converts a base62 string back to a uint64 number.
func Decode(str string) (uint64, error) {
	if len(str) == 0 {
		return 0, errors.New("cannot decode empty string")
	}
	var num uint64 = 0
	for i := 0; i < len(str); i++ {
		idx := strings.IndexByte(alphabet, str[i])
		if idx == -1 {
			return 0, ErrInvalidCharacter
		}
		num = num*base + uint64(idx)
	}
	return num, nil
}
