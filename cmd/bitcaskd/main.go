// Package main is a simple Bitcask server that implements a basic Redis API
package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/pprof"

	log "github.com/sirupsen/logrus"
	flag "github.com/spf13/pflag"

	"go.mills.io/bitcask/v2/internal"
)

var (
	bind    string
	debug   bool
	version bool

	enableProfiling bool
)

func init() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <path>\n", os.Args[0])
		flag.PrintDefaults()
	}

	flag.BoolVarP(&version, "version", "v", false, "display version information")
	flag.BoolVarP(&debug, "debug", "d", false, "enable debug logging")

	flag.StringVarP(&bind, "bind", "b", ":6379", "interface and port to bind to")

	flag.BoolVar(&enableProfiling, "profile", false, "enable cpu and memory profiling")
}

func checkErr(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	flag.Parse()

	if debug {
		log.SetLevel(log.DebugLevel)
	} else {
		log.SetLevel(log.InfoLevel)
	}

	if version {
		fmt.Printf("bitcaskd version %s", internal.FullVersion())
		os.Exit(0)
	}

	if len(flag.Args()) < 1 {
		flag.Usage()
		os.Exit(1)
	}

	path := flag.Arg(0)

	var (
		cpuWriter  io.Writer
		heapWriter io.Writer
	)

	if enableProfiling {
		cpuFile, err := os.Create("cpu.prof")
		checkErr(err)
		defer cpuFile.Close()
		cpuWriter = cpuFile

		heapFile, err := os.Create("heap.prof")
		checkErr(err)
		defer heapFile.Close()
		heapWriter = heapFile

		checkErr(pprof.StartCPUProfile(cpuWriter))
		defer pprof.StopCPUProfile()
	}

	server, err := newServer(bind, path)
	if err != nil {
		log.WithError(err).Error("error creating server")
		os.Exit(2)
	}

	if err := server.Run(); err != nil {
		log.Fatal(err)
	}

	if enableProfiling {
		runtime.GC()
		checkErr(pprof.WriteHeapProfile(heapWriter))
	}
}
