package snowflake_test

import (
	"fmt"
	"log"
	"time"

	"github.com/TinyMurky/snowflake"
)

func ExampleSID_encoding() {
	constructor, err := snowflake.NewIDConstructor(10, 12)
	if err != nil {
		log.Fatal(err)
	}

	id, err := constructor.GenID(1_234_567, 42, 7)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("raw:", int64(id))
	fmt.Println("base58:", id.Base58())
	fmt.Println("base62:", id.Base62())
	fmt.Println("base36:", id.Base36())
	fmt.Println("base32:", id.Base32())
	fmt.Println("base16:", id.Base16())
	fmt.Println("base64:", id.Base64())

	// Output:
	// raw: 5178149478407
	// base58: 3M2ELaut
	// base62: 1TABHVOJ
	// base36: 1U2T4I4NB
	// base32: 4PPGW5807
	// base16: 4B5A1C2A007
	// base64: BLWhwqAH
}

func ExampleGenerator_configurableEpoch() {
	epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	gen, err := snowflake.NewGenerator(
		snowflake.WithNodeBits(8),
		snowflake.WithStepBits(14),
		snowflake.WithEpoch(epoch),
	)
	if err != nil {
		log.Fatal(err)
	}

	id, err := gen.NextID(25)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("ID: %d (base36: %s)\n", id, id.Base36())
}
