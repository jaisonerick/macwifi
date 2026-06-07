package main

import "testing"

func TestParseInformationElements(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		wantIDs map[byte]int
	}{
		{name: "empty", wantIDs: map[byte]int{}},
		{name: "truncated header", data: []byte{48}, wantIDs: map[byte]int{}},
		{name: "truncated payload", data: []byte{48, 2, 1}, wantIDs: map[byte]int{}},
		{name: "complete elements", data: []byte{
			3, 1, 6,
			48, 2, 1, 0,
			221, 4, 0x00, 0x50, 0xF2, 0x01,
		}, wantIDs: map[byte]int{3: 1, 48: 1, 221: 1}},
		{name: "complete before truncated tail", data: []byte{
			48, 1, 0,
			61, 4, 1,
		}, wantIDs: map[byte]int{48: 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseInformationElements(tt.data)
			if len(got) != len(tt.wantIDs) {
				t.Fatalf("len(parseInformationElements()) = %d, want %d", len(got), len(tt.wantIDs))
			}
			for id, want := range tt.wantIDs {
				if len(got[id]) != want {
					t.Fatalf("len(ies[%d]) = %d, want %d", id, len(got[id]), want)
				}
			}
		})
	}
}

func TestParseInformationElementsIndexesPayloadsByID(t *testing.T) {
	data := []byte{
		61, 2, 6, 1,
		48, 2, 1, 0,
		61, 2, 6, 3,
	}

	got := parseInformationElements(data)
	if len(got[61]) != 2 {
		t.Fatalf("len(ies[61]) = %d, want 2", len(got[61]))
	}
	if len(got[48]) != 1 {
		t.Fatalf("len(ies[48]) = %d, want 1", len(got[48]))
	}
	if &got[61][0][0] != &data[2] {
		t.Fatal("ies[61][0] does not reference the original data payload")
	}
	if got[61][1][1] != 3 {
		t.Fatalf("ies[61][1][1] = %d, want 3", got[61][1][1])
	}
}

func TestRSNSummary(t *testing.T) {
	ies := parseInformationElements([]byte{
		48, 20,
		1, 0, // version
		0x00, 0x0f, 0xac, 4, // group CCMP
		1, 0, 0x00, 0x0f, 0xac, 4, // pairwise CCMP
		1, 0, 0x00, 0x0f, 0xac, 2, // AKM PSK
		0xc0, 0x00, // MFP capable + required
	})

	got := rsnSummary(ies)
	want := "PSK/CCMP/CCMP"
	if got != want {
		t.Fatalf("rsnSummary() = %q, want %q", got, want)
	}
}

func TestRSNSummaryHandlesMissingAndMalformedData(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{name: "missing", want: "-"},
		{name: "truncated", data: []byte{48, 2, 1, 0}, want: "-"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rsnSummary(parseInformationElements(tt.data))
			if got != tt.want {
				t.Fatalf("rsnSummary() = %q, want %q", got, tt.want)
			}
		})
	}
}
