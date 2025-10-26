package snowflake

import (
	"testing"
)

func TestSIDEncodingRoundTrip(t *testing.T) {
	sample := []SID{
		0,
		1,
		42,
		1024,
		SID((1 << defaultTimestampBits) - 1),
		SID((1 << defaultTimestampBits) + (1 << defaultNodeBits) + (1 << defaultStepBits) - 1),
	}

	type codec struct {
		name   string
		encode func(SID) string
		decode func(string) (SID, error)
	}

	codecs := []codec{
		{"Base58", SID.Base58, ParseBase58},
		{"Base62", SID.Base62, ParseBase62},
		{"Base36", SID.Base36, ParseBase36},
		{"Base32", SID.Base32, ParseBase32},
		{"Base16", SID.Base16, ParseBase16},
		{"Base64", SID.Base64, ParseBase64},
	}

	for _, c := range sample {
		for _, codec := range codecs {
			t.Run(codec.name, func(t *testing.T) {
				encoded := codec.encode(c)
				decoded, err := codec.decode(encoded)
				AssertNoError(t, err)
				AssertEqual(t, decoded, c)
			})
		}
	}
}

func TestParseBase32Aliases(t *testing.T) {
	for _, sample := range []string{"O", "o"} {
		decoded, err := ParseBase32(sample)
		AssertNoError(t, err)
		AssertEqual(t, decoded, SID(0))
	}
}

func TestParseBase64TrimsPadding(t *testing.T) {
	id := SID(987654321)
	code := id.Base64()
	withPadding := code + "=="

	got, err := ParseBase64(withPadding)
	AssertNoError(t, err)
	AssertEqual(t, got, id)
}
