package m3u8

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const USER_AGENT = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:162.0) Gecko/20100101 Firefox/162.0"

type Segment struct {
	flow   int
	Length float64
	URI    string
}

type M3u8 struct {
	Segments []Segment

	hostnamePrefix string
	hostPrefix     string
	mainFlow       int
}

func Parse(r io.ReadCloser) (am3u8 *M3u8, err error) {

	scanner := bufio.NewScanner(r)

	segments := make([]Segment, 0, 10)

	flow := 0
	discontinue := false
	var segLength float64
	flowTimes := make(map[int]float64)

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		switch {
		case len(line) == 0:
			continue
		case strings.HasPrefix(line, "#EXTINF"):
			segLength, err = ParseSegLength(line)
			if err != nil {
				return nil, err
			}
		case strings.HasPrefix(line, "#EXT-X-DISCONTINUITY"):
			discontinue = true
		case strings.HasPrefix(line, "#"):
			continue
		default:
			if discontinue {
				flow = (flow + 1) % 2
				discontinue = false
			}
			flowTimes[flow] += segLength
			segments = append(segments, Segment{flow: flow, Length: segLength, URI: line})
		}

	}

	mainFlow := 0
	if flowTimes[1] > flowTimes[0] {
		mainFlow = 1
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading m3u8 file:", err)
		os.Exit(1)
	}
	am3u8 = &M3u8{
		Segments: segments,
		mainFlow: mainFlow,
	}
	return am3u8, nil
}

func ParseSegLength(line string) (float64, error) {
	colonIndex := -1
	commaIndex := -1

	for i, c := range line {
		if c == ':' && colonIndex == -1 {
			colonIndex = i
		} else if c == ',' && commaIndex == -1 {
			commaIndex = i
		}
		if colonIndex != -1 && commaIndex != -1 {
			break
		}
	}
	if colonIndex == -1 || commaIndex == -1 || colonIndex >= commaIndex {
		return 0, errors.New("invalid EXTINF line")
	}
	return strconv.ParseFloat(line[colonIndex+1:commaIndex], 64)
}

func FromURL(m3u8URL string) (*M3u8, error) {
	resp, err := FirefoxGet(m3u8URL)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()
	am3u8, err := Parse(resp.Body)
	if err != nil {
		return nil, err
	}
	am3u8.hostnamePrefix = GetHostNamePrefix(m3u8URL)
	am3u8.hostPrefix = GetHostPrefix(m3u8URL)
	return am3u8, nil
}

func GetHostNamePrefix(url string) string {
	count := 0
	for i := 0; i < len(url); i++ {
		if url[i] == '/' {
			count++
		}
		if count == 3 {
			return url[:i]
		}
	}
	return url
}

func GetHostPrefix(url string) string {
	si := 0
	url_len := len(url)
	for i := url_len - 1; i >= 0; i-- {
		if url[i] == '/' {
			si = i
			break
		}
	}
	if si == 0 {
		return url
	}
	return url[:si+1]
}

func GetFileName(url string) string {
	si := -1
	ei := len(url)
	url_len := len(url)
	for i := url_len - 1; i >= 0; i-- {
		if url[i] == '?' {
			ei = i
		}
		if url[i] == '/' {
			si = i
			break
		}
	}

	return url[si+1 : ei]
}

func GetFileType(filename string) string {
	doti := len(filename) - 1
	for i := len(filename) - 1; i >= 0; i-- {
		if filename[i] == '.' {
			doti = i
			break
		}
	}
	return filename[doti+1:]
}

func FileExist(f string) bool {
	_, err := os.Stat(f)
	if err != nil {
		return false
	}
	return true
}

func Download(url string) error {

	filename := GetFileName(url)
	if FileExist(filename) {
		return nil
	}

	resp, err := FirefoxGet(url)

	if resp.StatusCode != http.StatusOK {
		return errors.New("http status not ok")
	}
	defer resp.Body.Close()

	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, resp.Body)
	if err != nil {
		return err
	}
	return nil
}

func FirefoxGet(url string) (*http.Response, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{}

	req.Header.Set("User-Agent", USER_AGENT)
	resp, err := client.Do(req)

	if err != nil {
		return nil, err
	}
	return resp, err
}

func MergeTs(am3u8 *M3u8, threadCount int) {

	urls := make([]string, 0, 10)
	for _, s := range am3u8.Segments {
		urls = append(urls, s.URI)
	}

	var n sync.WaitGroup
	urls_len := len(urls)

	if threadCount <= 0 {
		threadCount = runtime.NumCPU() + 2
	}
	fmt.Println("Number of threads: ", threadCount)

	avg_len := urls_len / threadCount
	startIndex := 0

	countCh := make(chan int, 4)
	doneCh := make(chan struct{})
	print2main := make(chan struct{})

	for i := 0; i < threadCount; i++ {
		endIndex := startIndex + avg_len
		if i < urls_len%threadCount {
			endIndex += 1
		}
		n.Add(1)
		go func(startIndex, endIndex int) {
			defer n.Done()
			redown := []string{}
			for j := startIndex; j < endIndex; j++ {
				var durl string
				if strings.HasPrefix(urls[j], "/") {
					durl = am3u8.hostnamePrefix + urls[j]
				} else if strings.HasPrefix(urls[j], "http") {
					durl = urls[j]
				} else {
					durl = am3u8.hostPrefix + urls[j]
				}
				if err := Download(durl); err != nil {
					redown = append(redown, urls[j])
				} else {
					countCh <- 1
				}

			}
			for _, u := range redown {
				if err := Download(am3u8.hostPrefix + u); err != nil {
					fmt.Printf("Failed to download: %s\n", u)
				} else {
					countCh <- 1
				}
			}

		}(startIndex, endIndex)
		startIndex = endIndex
	}

	tick := time.Tick(1 * time.Second)
	go func() {
		downloaded := 0

	loop:
		for {

			select {
			case <-countCh:
				downloaded++
				if downloaded >= urls_len {
					<-doneCh
					break loop
				}
			case <-doneCh:
				for range countCh {
					downloaded++
				}
				break loop
			case <-tick:
				fmt.Printf("\rDownloading %d/%d", downloaded, urls_len)
			}

		}
		fmt.Printf("\rDownloading %d/%d\n", downloaded, urls_len)
		print2main <- struct{}{}
	}()

	n.Wait()
	doneCh <- struct{}{}
	close(countCh)
	<-print2main

	sb := strings.Builder{}

	sb.WriteString("concat:")

	fmt.Println("urls count ", len(urls))
	for i, u := range urls {

		sb.WriteString(GetFileName(u))

		if i != len(urls)-1 {
			sb.WriteByte('|')
		}
	}

	cmd := exec.Command("ffmpeg", "-y", "-i", sb.String(), "-c", "copy", "output.mp4")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir, _ = os.Getwd()

	fmt.Println("Download directory:", cmd.Dir)
	if err := cmd.Start(); err != nil {
		fmt.Println(err.Error())
	}
	if err := cmd.Wait(); err != nil {
		fmt.Println(err.Error())
	}
}
