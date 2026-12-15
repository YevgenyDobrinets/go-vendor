package main

import (
	"fmt"
	"log"

	"github.com/google/uuid"
)

func main() {
	id := uuid.New()
	fmt.Println("uuid:", id.String())
	log.Printf("uuid version: %d, variant: %s", id.Version(), id.Variant())
}
