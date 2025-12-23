package main

import (
	"encoding/hex"

	"github.com/oklog/ulid/v2"
)

func GenerateIDs(num int) []string {
	ids := make([]string, num)
	for i := range num {
		ids[i] = hex.EncodeToString(ulid.Make().Bytes())
	}
	return ids
}
