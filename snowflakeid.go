// Package snowflake implements a lock-free Snowflake ID generator alongside
// encoding and decoding helpers.
package snowflake

import (
	"bytes"
	"errors"
	"fmt"
	"math"
)

// SID represents a Snowflake identifier as a positive 64-bit integer.
type SID int64

// Base58 match the encode of Bitcoin Base58
const (
	encodeBase58Map    = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	encodeBase62Map    = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	encodeBase36Map    = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	encodeBase32Map    = "0123456789ABCDEFGHJKMNPQRSTVWXYZ" // Crockford variant (no I, L, O, U)
	encodeBase16Map    = "0123456789ABCDEF"
	encodeBase64Map    = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	noEncodeCharHolder = 0xFF
)

// maximun of byte is 256
var (
	decodeBase58Map [256]byte
	decodeBase62Map [256]byte
	decodeBase36Map [256]byte
	decodeBase32Map [256]byte
	decodeBase16Map [256]byte
	decodeBase64Map [256]byte
)

func init() {
	initDecodeMap(&decodeBase58Map, encodeBase58Map, false, nil)
	initDecodeMap(&decodeBase62Map, encodeBase62Map, false, nil)
	initDecodeMap(&decodeBase36Map, encodeBase36Map, true, nil)
	initDecodeMap(&decodeBase32Map, encodeBase32Map, true, map[byte]byte{
		'O': 0,
		'o': 0,
	})
	initDecodeMap(&decodeBase16Map, encodeBase16Map, true, nil)
	initDecodeMap(&decodeBase64Map, encodeBase64Map, false, nil)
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

// Base36 encodes the Snowflake ID using the alphanumeric alphabet (0-9, A-Z).
func (sid SID) Base36() string {
	encoded, _ := encodeBaseN(uint64(sid), encodeBase36Map, '0')
	return encoded
}

// Base32 encodes the Snowflake ID using the Crockford alphabet.
func (sid SID) Base32() string {
	encoded, _ := encodeBaseN(uint64(sid), encodeBase32Map, '0')
	return encoded
}

// Base16 returns the hexadecimal representation of the Snowflake ID.
func (sid SID) Base16() string {
	encoded, _ := encodeBaseN(uint64(sid), encodeBase16Map, '0')
	return encoded
}

// Base64 encodes the Snowflake ID using the standard Base64 alphabet without padding.
func (sid SID) Base64() string {
	encoded, _ := encodeBaseN(uint64(sid), encodeBase64Map, 'A')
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
	// use 11 bytes can guarantee no reallocate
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

// ParseBase36 will parse the SnowflakeID (string) that has been encoded by Base36
// back to SID.
func ParseBase36(code string) (SID, error) {
	return ParseBase36Bytes([]byte(code))
}

// ParseBase32 will parse the SnowflakeID (string) that has been encoded by Base32
// back to SID.
func ParseBase32(code string) (SID, error) {
	return ParseBase32Bytes([]byte(code))
}

// ParseBase16 will parse the SnowflakeID (string) that has been encoded by Base16
// (hexadecimal) back to SID.
func ParseBase16(code string) (SID, error) {
	return ParseBase16Bytes([]byte(code))
}

// ParseBase64 will parse the SnowflakeID (string) that has been encoded by Base64
// back to SID. Padding characters (`=`) are ignored.
func ParseBase64(code string) (SID, error) {
	return ParseBase64Bytes([]byte(code))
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

// ParseBase36Bytes parses a Base36 encoded Snowflake ID.
func ParseBase36Bytes(buf []byte) (SID, error) {
	return parseBaseNBytes(buf, decodeBase36Map, 36)
}

// ParseBase32Bytes parses a Crockford Base32 encoded Snowflake ID.
func ParseBase32Bytes(buf []byte) (SID, error) {
	return parseBaseNBytes(buf, decodeBase32Map, 32)
}

// ParseBase16Bytes parses a hexadecimal encoded Snowflake ID.
func ParseBase16Bytes(buf []byte) (SID, error) {
	return parseBaseNBytes(buf, decodeBase16Map, 16)
}

// ParseBase64Bytes parses an unpadded Base64 encoded Snowflake ID.
func ParseBase64Bytes(buf []byte) (SID, error) {
	trimmed := bytes.TrimRight(buf, "=")
	return parseBaseNBytes(trimmed, decodeBase64Map, 64)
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

func initDecodeMap(decodeMap *[256]byte, alphabet string, caseInsensitive bool, aliases map[byte]byte) {
	for i := range decodeMap {
		decodeMap[i] = noEncodeCharHolder
	}

	for i := 0; i < len(alphabet); i++ {
		ch := alphabet[i]
		decodeMap[ch] = byte(i)

		if caseInsensitive && ch >= 'A' && ch <= 'Z' {
			lower := ch + ('a' - 'A')
			if decodeMap[lower] == noEncodeCharHolder {
				decodeMap[lower] = byte(i)
			}
		}
	}

	for ch, alias := range aliases {
		decodeMap[ch] = alias
	}
}
