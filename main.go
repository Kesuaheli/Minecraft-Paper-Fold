package main

import (
	"errors"
	"flag"
	"fmt"
	"image/png"
	"os"

	"github.com/Kesuaheli/Minecraft-Paper-Fold/cat"
	"github.com/Kesuaheli/Minecraft-Paper-Fold/paperfold"
	"github.com/Kesuaheli/Minecraft-Paper-Fold/player"
)

var (
	flagType string
	inFile   string
	outFile  string
)

func init() {
	flag.StringVar(&flagType, "type", "player_wide", "The type of the entity or mob. Defaults to \"player\".")
}

func main() {
	flag.Parse()
	if flag.NArg() < 2 {
		fmt.Printf("Usage: %s [-type <type>] <inFile> <outFile>\n", os.Args[0])
		os.Exit(1)
	}
	inFile, outFile = flag.Arg(0), flag.Arg(1)

	file, err := os.Open(inFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	sourceImg, err := png.Decode(file)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	file.Close()

	var Type paperfold.Type
	switch flagType {
	case cat.FLAG_TYPE:
		Type = cat.New(sourceImg)
	case player.FLAG_TYPE_WIDE, player.FLAG_TYPE_SLIM:
		Type = player.New(sourceImg, flagType)
	default:
		fmt.Printf("unknown type: %s\n", flagType)
		os.Exit(1)
	}
	resultImg := Type.Export()

	file, err = os.OpenFile(outFile, os.O_WRONLY|os.O_CREATE, 0644)
	if errors.Is(err, os.ErrNotExist) {
		file, err = os.Create(outFile)
		if err != nil {
			fmt.Printf("could not create out file: %+v\n", err)
			os.Exit(1)
		}
	} else if err != nil {
		fmt.Printf("could not open out file: %+v\n", err)
		os.Exit(1)
	}
	err = png.Encode(file, resultImg)
	if err != nil {
		fmt.Printf("could not write out file: %+v\n", err)
		os.Exit(1)
	}
	file.Close()
}
