// Package snowflake implement lock free
// generator that can generate snowflake
package snowflake

import (
	"errors"
	"fmt"
	"math"
)

// SID implement snow flake id defined by twitter,
// first digit of []Byte(SID) will be zero,
// indicate that SID will always be positive
type SID int64

// Base58 match the encode of Bitcoin Base58
const (
	encodeBase58Map    = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	encodeBase62Map    = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	noEncodeCharHolder = 0xFF
)

// maximun of byte is 256
var (
	decodeBase58Map [256]byte
	decodeBase62Map [256]byte
)

func init() {
	for i := range decodeBase58Map {
		decodeBase58Map[i] = noEncodeCharHolder
	}

	for i, ch := range encodeBase58Map {
		// ex: a = 97, decodeBaseMap[97] = 10, 10 is the index of "a" in encodeBase58Map
		decodeBase58Map[ch] = byte(i)
	}

	for i := range decodeBase62Map {
		decodeBase62Map[i] = noEncodeCharHolder
	}

	for i, ch := range encodeBase62Map {
		// ex: a = 97, decodeBaseMap[97] = 11, 11 is the index of "a" in encodeBase62Map
		decodeBase62Map[ch] = byte(i)
	}
}

// Base58 encode snowflakeID into Base58
func (sid SID) Base58() string {
	encoded, _ := encodeBaseN(uint64(sid), encodeBase58Map, '1') // base58 use 1 to indicate zero value
	return encoded
}

// Base62 encode snowflakeID into Base62
func (sid SID) Base62() string {
	encoded, _ := encodeBaseN(uint64(sid), encodeBase62Map, '0')
	return encoded
}

// encodeBaseN used alphabet to encode into baseLen(alphabet)；
// zeroCh indicates which character to represent the zero value
func encodeBaseN(v uint64, alphabet string, zeroCh byte) (string, error) {
	base := len(alphabet)
	if base < 2 {
		return "", errors.New("encode alphabet length must be >= 2")
	}

	if v == 0 {
		return string([]byte{zeroCh}), nil
	}

	// log_58(2^63) = 10.75...
	// log_62(2^63) = 10.58...
	// use 11 bytes can garantee no reallocate
	buf := make([]byte, 0, 11)
	for v > 0 {
		rem := v % uint64(base)
		buf = append(buf, alphabet[rem])
		v /= uint64(base)
	}

	// reverse, we need higher exponent digit to be in the front of array
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf), nil
}

// ParseBase58 will parse the SnowflakeID (string) that has been encoded by Base58
// back to SID
func ParseBase58(code string) (SID, error) {
	return ParseBase58Bytes([]byte(code))
}

// ParseBase62 will parse the SnowflakeID (string) that has been encoded by Base62
// back to SID
func ParseBase62(code string) (SID, error) {
	return ParseBase62Bytes([]byte(code))
}

// ParseBase58Bytes will parse the SnowflakeID ([]byte) that has been encoded by Base58
// back to SID
func ParseBase58Bytes(buf []byte) (SID, error) {
	return parseBaseNBytes(buf, decodeBase58Map, 58)
}

// ParseBase62Bytes will parse the SnowflakeID ([]byte) that has been encoded by Base62
// back to SID
func ParseBase62Bytes(buf []byte) (SID, error) {
	return parseBaseNBytes(buf, decodeBase62Map, 62)
}

func parseBaseNBytes(buf []byte, decodeMap [256]byte, base int64) (SID, error) {
	if len(buf) == 0 {
		return 0, errors.New("empty string")
	}

	id := int64(0)
	for i, ch := range buf {
		idx := decodeMap[ch]
		if idx == noEncodeCharHolder {
			return 0, fmt.Errorf("invalid character %q at pos %d", ch, i)
		}

		// check overflow：id*base + idx <= MaxInt64
		if id > math.MaxInt64/base {
			return 0, errors.New("overflow while decoding")
		}

		id = id*base + int64(idx)
	}

	return SID(int64(id)), nil
}
