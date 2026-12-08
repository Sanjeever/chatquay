package main

import (
	"flag"
	"log"

	"github.com/Sanjeever/chatquay/internal/desktop"
)

func main() {
	workspace := flag.String("workspace", "", "open a ChatQuay workspace")
	flag.Parse()
	if err := desktop.Run(*workspace); err != nil {
		log.Fatal(err)
	}
}
