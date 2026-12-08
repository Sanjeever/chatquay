package main

import (
	"flag"
	"log"

	"github.com/Sanjeever/chatquay/internal/desktop"
)

func main() {
	workspace := flag.String("workspace", "", "open a ChatQuay workspace")
	smoke := flag.Bool("smoke-test", false, "verify the native window in a temporary profile")
	flag.Parse()
	if err := desktop.Run(*workspace, *smoke); err != nil {
		log.Fatal(err)
	}
}
