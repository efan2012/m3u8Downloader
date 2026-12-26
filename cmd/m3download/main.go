package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/efan2012/m3u8Downloader/internal/m3u8"
)

func readLine(r *bufio.Reader, prompt string) (string, error) {
	if prompt != "" {
		fmt.Print(prompt)
	}

	line, err := r.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", err
	}

	return strings.TrimSpace(line), nil
}

func main() {
	m3u8URL := ""

	noUseAd := flag.Bool("ad", false, "don't use ad filter segments")
	typeFilterStr := flag.String("tf", "", "filter segments by type (whitelist), e.g. ts,png")
	downloadDir := flag.String("d", "music", "download directory")
	threadCount := flag.Int("t", 0, "number of threads to download segments (default: number of CPU cores + 2)")

	if len(os.Args) >= 2 {
		flag.Parse()
		m3u8URL = flag.Arg(0)
	} else {
		var err error
		m3u8URL, err = readLine(bufio.NewReader(os.Stdin), "M3U8 URL: ")
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading URL:", err)

			os.Exit(1)
		}
	}

	if m3u8URL == "" {
		fmt.Fprintln(os.Stderr, "Usage: go run ./cmd/demo [m3u8_url]")
		os.Exit(1)
	}

	am3u8, err := m3u8.FromURL(m3u8URL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error parsing m3u8:", err)
		os.Exit(1)
	}

	var filters []m3u8.Filter = make([]m3u8.Filter, 0)
	if !*noUseAd {
		ad := &m3u8.AdFilter{}
		filters = append(filters, ad)
	}

	if *typeFilterStr != "" {
		typeFilter := &m3u8.TypeFilter{
			Type: make(map[string]bool),
		}
		for _, t := range strings.Split(*typeFilterStr, ",") {
			t = strings.TrimSpace(t)
			if t == "" {
				continue
			}
			typeFilter.Type[t] = true
		}
		filters = append(filters, typeFilter)
	}

	fmt.Println("before filter, segments count: ", len(am3u8.Segments))

	for _, filter := range filters {
		filter.Filter(am3u8)
	}

	fmt.Println("after filter, segments count: ", len(am3u8.Segments))

	// create download dir
	os.Mkdir(*downloadDir, 0755)
	os.Chdir(*downloadDir)

	hostPrefix := m3u8.GetHostPrefix(m3u8URL)
	fmt.Println("host is ", hostPrefix)

	startTime := time.Now()

	m3u8.MergeTs(am3u8, *threadCount)

	fmt.Println("time passed ", time.Since(startTime).Seconds(), " seconds")
}
