package main

import (
	"flag"
	"log"
	"os"

	"github.com/Sanjeever/chatquay/internal/desktop"
	"github.com/Sanjeever/chatquay/internal/rich"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == rich.PDFWorkerFlag {
		if err := rich.ExtractPDF(os.Stdin, os.Stdout); err != nil {
			os.Exit(1)
		}
		return
	}
	workspace := flag.String("workspace", "", "open a ChatQuay workspace")
	smoke := flag.Bool("smoke-test", false, "verify the native window in a temporary profile")
	flag.Parse()
	if err := desktop.Run(*workspace, *smoke); err != nil {
		log.Fatal(err)
	}
}
