package main

import (
	"log"

	"github.com/Sanjeever/chatquay/internal/desktop"
)

func main() {
	if err := desktop.Run(); err != nil {
		log.Fatal(err)
	}
}
