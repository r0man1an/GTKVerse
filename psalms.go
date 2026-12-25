package main

import (
	"fmt"
	"strconv"
	"strings"
)

type tradition int

const (
	protestant tradition = iota
	catholic
	orthodox
)

var bibleTraditions = map[string]tradition{
	"3034": protestant, // Berean Standard Bible
	"206":  protestant, // World English Bible
	"42":   catholic,   // Catholic Public Domain Version
	"823":  catholic,   // Vulgata latina
	"45":   orthodox,   // Church Slavonic
}

func convertPassage(bibleID, passage string) ([]string, error) {
	if bibleTraditions[bibleID] == protestant || !strings.HasPrefix(passage, "PSA.") {
		return []string{passage}, nil
	}

	var spans []psalmSpan
	for _, part := range strings.Split(passage, "+") {
		converted, err := convertPsalm(part)
		if err != nil {
			return nil, err
		}
		for _, s := range converted {
			if n := len(spans); n > 0 && spans[n-1].psalm == s.psalm && spans[n-1].first > 0 && s.first > 0 &&
				s.first >= spans[n-1].first && s.first <= spans[n-1].last+1 {
				spans[n-1].last = max(spans[n-1].last, s.last)
				continue
			}
			spans = append(spans, s)
		}
	}

	ids := make([]string, len(spans))
	for i, s := range spans {
		ids[i] = s.String()
	}
	return ids, nil
}

type psalmSpan struct{ psalm, first, last int }

func (s psalmSpan) String() string {
	switch {
	case s.first == 0:
		return fmt.Sprintf("PSA.%d", s.psalm)
	case s.first == s.last:
		return fmt.Sprintf("PSA.%d.%d", s.psalm, s.first)
	}
	return fmt.Sprintf("PSA.%d.%d-%d", s.psalm, s.first, s.last)
}

func parsePsalm(ref string) (psalmSpan, error) {
	bad := fmt.Errorf("cannot read psalm reference %q", ref)

	start, end, isRange := strings.Cut(ref, "-")
	f := strings.Split(start, ".")
	if len(f) < 2 || len(f) > 3 || f[0] != "PSA" {
		return psalmSpan{}, bad
	}
	psalm, err := strconv.Atoi(f[1])
	if err != nil || psalm < 1 || psalm > 150 {
		return psalmSpan{}, bad
	}
	if len(f) == 2 {
		if isRange {
			return psalmSpan{}, bad
		}
		return psalmSpan{psalm: psalm}, nil
	}
	first, err := strconv.Atoi(f[2])
	if err != nil || first < 1 {
		return psalmSpan{}, bad
	}
	last := first
	if isRange {
		end = strings.TrimPrefix(end, fmt.Sprintf("PSA.%d.", psalm))
		if last, err = strconv.Atoi(end); err != nil || last < first {
			return psalmSpan{}, bad
		}
	}
	return psalmSpan{psalm, first, last}, nil
}

func convertPsalm(ref string) ([]psalmSpan, error) {
	s, err := parsePsalm(ref)
	if err != nil {
		return nil, err
	}

	if s.first == 0 {
		switch s.psalm {
		case 9:
			return []psalmSpan{{9, 1, 21}}, nil
		case 10:
			return []psalmSpan{{9, 22, 39}}, nil
		case 114:
			return []psalmSpan{{113, 1, 8}}, nil
		case 115:
			return []psalmSpan{{113, 9, 26}}, nil
		case 116:
			return []psalmSpan{{psalm: 114}, {psalm: 115}}, nil
		case 147:
			return []psalmSpan{{psalm: 146}, {psalm: 147}}, nil
		}
		psalm, _, _ := convertVerse(s.psalm, 1)
		return []psalmSpan{{psalm: psalm}}, nil
	}

	var out []psalmSpan
	for v := s.first; v <= s.last; v++ {
		psalm, first, last := convertVerse(s.psalm, v)
		if n := len(out); n > 0 && out[n-1].psalm == psalm {
			out[n-1].first = min(out[n-1].first, first)
			out[n-1].last = max(out[n-1].last, last)
			continue
		}
		out = append(out, psalmSpan{psalm, first, last})
	}
	return out, nil
}

func convertVerse(psalm, verse int) (toPsalm, first, last int) {
	toPsalm, first = psalm, verse
	switch {
	case psalm <= 9 || psalm >= 148:
	case psalm == 10:
		toPsalm, first = 9, verse+21
	case psalm <= 113:
		toPsalm = psalm - 1
	case psalm == 114:
		toPsalm = 113
	case psalm == 115:
		toPsalm, first = 113, verse+8
	case psalm == 116 && verse <= 9:
		toPsalm = 114
	case psalm == 116:
		toPsalm, first = 115, verse-9
	case psalm == 147 && verse >= 12:
		toPsalm, first = 147, verse-11
	default:
		toPsalm = psalm - 1
	}

	if r, ok := psalmSplits[[2]int{psalm, verse}]; ok {
		return toPsalm, r[0], r[1]
	}
	first += psalmShift[psalm]
	return toPsalm, first, first
}

// Psalms whose title counts as one or two verses
var psalmShift = func() map[int]int {
	m := map[int]int{}
	for _, p := range []int{
		3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 18, 19, 20, 21, 22, 30,
		31, 34, 36, 38, 39, 40, 41, 42, 44, 45, 46, 47, 48, 49, 53, 55,
		56, 57, 58, 59, 61, 62, 63, 64, 65, 67, 68, 69, 70, 75, 76, 77,
		80, 81, 83, 84, 85, 88, 89, 92, 102, 108, 140, 142,
	} {
		m[p] = 1
	}
	for _, p := range []int{
		51, 52, 54, 60,
	} {
		m[p] = 2
	}
	return m
}()

// Verses divided at another point
var psalmSplits = map[[2]int][2]int{
	{2, 12}: {12, 13},
	{3, 7}:  {7, 8},
	{4, 6}:  {6, 7}, {4, 7}: {7, 8}, {4, 8}: {9, 10},
	{5, 2}: {3, 4}, {5, 4}: {5, 6}, {5, 5}: {7, 7}, {5, 9}: {10, 11},
	{8, 6}:  {7, 8},
	{9, 13}: {14, 15}, {9, 14}: {15, 16},
	{10, 4}: {25, 26}, {10, 8}: {29, 30},
	{13, 1}: {1, 1}, {13, 2}: {2, 3}, {13, 6}: {6, 6},
	{14, 4}: {4, 5}, {14, 5}: {5, 6},
	{15, 2}:  {2, 3},
	{17, 7}:  {7, 8},
	{18, 43}: {44, 45}, {18, 44}: {45, 46},
	{19, 4}:  {5, 6},
	{20, 5}:  {6, 7},
	{22, 23}: {24, 25}, {22, 30}: {31, 32},
	{25, 2}: {2, 3}, {25, 3}: {3, 4},
	{27, 5}: {5, 6},
	{39, 3}: {4, 5},
	{40, 1}: {2, 3},
	{43, 4}: {4, 5}, {43, 5}: {5, 6},
	{44, 22}: {22, 22}, {44, 23}: {23, 23}, {44, 24}: {24, 24}, {44, 25}: {25, 25}, {44, 26}: {26, 26},
	{45, 13}: {14, 15},
	{49, 9}:  {10, 11},
	{53, 1}:  {1, 2}, {53, 4}: {5, 6},
	{56, 11}: {11, 11}, {56, 12}: {12, 12}, {56, 13}: {13, 13},
	{59, 3}: {4, 5}, {59, 10}: {11, 12},
	{60, 5}:  {6, 7},
	{64, 4}:  {5, 6},
	{70, 2}:  {3, 4},
	{72, 1}:  {2, 2},
	{73, 22}: {22, 23}, {73, 23}: {23, 24},
	{78, 55}: {54, 55}, {78, 71}: {70, 71},
	{84, 11}: {12, 13},
	{89, 36}: {37, 38},
	{90, 5}:  {5, 6},
	{91, 4}:  {4, 5}, {91, 5}: {5, 6},
	{95, 7}: {7, 8}, {95, 8}: {8, 9}, {95, 10}: {10, 11},
	{100, 1}: {1, 2},
	{101, 3}: {3, 4},
	{107, 3}: {2, 3},
	{109, 1}: {2, 2}, {109, 2}: {2, 3}, {109, 16}: {16, 17}, {109, 17}: {18, 18},
	{111, 6}: {6, 7}, {111, 7}: {7, 8},
	{112, 6}:  {6, 7},
	{115, 1}:  {9, 10},
	{116, 1}:  {1, 2},
	{118, 15}: {15, 16},
	{120, 6}:  {6, 7},
	{124, 4}:  {4, 5},
	{126, 6}:  {6, 7},
	{130, 5}:  {4, 5}, {130, 6}: {5, 6}, {130, 7}: {6, 7},
	{139, 2}: {2, 3}, {139, 3}: {3, 4},
	{146, 1}: {2, 2}, {146, 3}: {2, 3}, {146, 6}: {6, 7},
	{148, 13}: {12, 14},
	{150, 6}:  {5, 6},
}
