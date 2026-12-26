package m3u8

import "fmt"

type Filter interface {
	Filter(am3u8 *M3u8)
}

type AdFilter struct {
}

func (filt *AdFilter) Filter(am3u8 *M3u8) {
	fmt.Println("filter ad segments, main flow is ", am3u8.mainFlow)
	segments := make([]Segment, 0, 10)
	for _, s := range am3u8.Segments {
		if s.flow == am3u8.mainFlow {
			segments = append(segments, s)
		}
	}
	am3u8.Segments = segments
}

type TypeFilter struct {
	Type map[string]bool
}

func (filt *TypeFilter) Filter(am3u8 *M3u8) {
	segments := make([]Segment, 0, 10)
	for _, s := range am3u8.Segments {
		filetype := GetFileType(GetFileName(s.URI))
		if filt.Type[filetype] {
			segments = append(segments, s)
		}
	}
	am3u8.Segments = segments
}
