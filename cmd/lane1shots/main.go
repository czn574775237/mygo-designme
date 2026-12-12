package main

import (
	"log"

	"github.com/czn574775237/mygo-designme/fonts"
	"github.com/czn574775237/mygo-designme/internal/lane1shots"
)

func main() {
	if err := fonts.Register(); err != nil {
		log.Fatal(err)
	}
	if err := lane1shots.WriteShots("shots"); err != nil {
		log.Fatal(err)
	}
}
