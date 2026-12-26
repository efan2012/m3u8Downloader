# **m3u8Downloader**

download mp4 video stream pointed by m3u8 url with AD filter function.

## requirement: 

ffmpeg installed, and in OS PATH


## build

```
go build ./cmd/m3download
```

## usage

```
Usage of m3download.exe:
  -ad
        don't use ad filter segments
  -d string
        download directory (default "music")
  -t int
        number of threads to download segments (default: number of CPU cores + 2)
  -tf string
        filter segments by type (whitelist), e.g. ts,png
```

## example 

```
// quote url with '  

// windows
// download url with AD filter and type filter filtering ts enabled
m3download.exe -tf ts 'http://example.com/index.m3u8'

// runs with go
// download url with AD filter enabled
go run ./cmd/m3download/ 'http://example.com/index.m3u8'
```
