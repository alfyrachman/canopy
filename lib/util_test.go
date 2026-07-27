package lib

import (
	"encoding/json"
	"fmt"
	"math/big"
	"path/filepath"

	"github.com/canopy-network/canopy/lib/crypto"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/types/known/anypb"
	"testing"
	"time"
)

// NOTE: pages are covered in the FSM module

func TestMarshalUnmarshal(t *testing.T) {
	// create a proto structure to test with
	expected := &Signature{
		PublicKey: newTestPublicKeyBytes(t),
		Signature: newTestPublicKeyBytes(t),
	}
	// convert to bytes
	gotBytes, err := Marshal(expected)
	require.NoError(t, err)
	// create a structure to unmarshal to
	got := new(Signature)
	// populate structure with bytes
	require.NoError(t, Unmarshal(gotBytes, got))
	// compare got vs expected
	require.EqualExportedValues(t, expected, got)
}

func TestJSONMarshalUnmarshal(t *testing.T) {
	// create a proto structure to test with
	expected := &Signature{
		PublicKey: newTestPublicKeyBytes(t),
		Signature: newTestPublicKeyBytes(t),
	}
	// convert to bytes
	gotBytes, err := MarshalJSON(expected)
	require.NoError(t, err)
	// create a structure to unmarshal to
	got := new(Signature)
	// populate structure with bytes
	require.NoError(t, UnmarshalJSON(gotBytes, got))
	// compare got vs expected
	require.EqualExportedValues(t, expected, got)
}

func TestJSONMarshalUnmarshalIndent(t *testing.T) {
	// create a proto structure to test with
	expected := &Signature{
		PublicKey: newTestPublicKeyBytes(t),
		Signature: newTestPublicKeyBytes(t),
	}
	// convert to bytes
	gotBytes, err := MarshalJSONIndent(expected)
	require.NoError(t, err)
	// create a structure to unmarshal to
	got := new(Signature)
	// populate structure with bytes
	require.NoError(t, UnmarshalJSON(gotBytes, got))
	// compare got vs expected
	require.EqualExportedValues(t, expected, got)
}

func TestAnyPb(t *testing.T) {
	// create a proto structure to test with
	expected := &Signature{
		PublicKey: newTestPublicKeyBytes(t),
		Signature: newTestPublicKeyBytes(t),
	}
	// convert to anypb
	a, err := NewAny(expected)
	require.NoError(t, err)
	// convert back to structure from anypb
	got, err := FromAny(a)
	require.NoError(t, err)
	// compare got vs expected
	require.EqualExportedValues(t, expected, got)
}

func TestBytesToStringConversion(t *testing.T) {
	expected := newTestPublicKeyBytes(t)
	// convert hex string to bytes
	converted := BytesToString(expected)
	// convert string to bytes
	got, err := StringToBytes(converted)
	require.NoError(t, err)
	// compare got vs expected
	require.Equal(t, expected, got)
}

func TestBytesToTruncatedString(t *testing.T) {
	expected := newTestPublicKeyBytes(t)[:10]
	// convert hex string to bytes
	converted := BytesToTruncatedString(newTestPublicKeyBytes(t))
	// convert string to bytes
	got, err := StringToBytes(converted)
	require.NoError(t, err)
	// compare got vs expected
	require.Equal(t, expected, got)
}

func TestMerkleTree(t *testing.T) {
	tests := []struct {
		name         string
		detail       string
		items        [][]byte
		expectedRoot []byte
		expectedTree [][]byte
	}{
		{
			name:         "empty input",
			detail:       "there are no items",
			items:        nil,
			expectedRoot: []byte{},
			expectedTree: [][]byte{},
		},
		{
			name:         "one item",
			detail:       "there's one entry in the tree",
			items:        [][]byte{[]byte("a")},
			expectedRoot: crypto.Hash([]byte("a")),
			expectedTree: [][]byte{
				crypto.Hash([]byte("a")),
			},
		},
		{
			name:   "multi-item",
			detail: "there are multiple items added",
			items: [][]byte{
				[]byte("a"),
				[]byte("b"),
				[]byte("c"),
				[]byte("d"),
			},
			expectedTree: [][]byte{
				crypto.Hash([]byte("a")),
				crypto.Hash([]byte("b")),
				crypto.Hash([]byte("c")),
				crypto.Hash([]byte("d")),
				crypto.Hash(append(crypto.Hash([]byte("a")), crypto.Hash([]byte("b"))...)),
				crypto.Hash(append(crypto.Hash([]byte("c")), crypto.Hash([]byte("d"))...)),
				crypto.Hash(append(
					crypto.Hash(append(crypto.Hash([]byte("a")), crypto.Hash([]byte("b"))...)),
					crypto.Hash(append(crypto.Hash([]byte("c")), crypto.Hash([]byte("d"))...))...,
				)),
			},
			expectedRoot: crypto.Hash(
				append(
					crypto.Hash(append(crypto.Hash([]byte("a")), crypto.Hash([]byte("b"))...)),
					crypto.Hash(append(crypto.Hash([]byte("c")), crypto.Hash([]byte("d"))...))...,
				),
			),
		},
		{
			name:   "'non power of two' multi-item",
			detail: "there are multiple items, but not enough for a perfect po2 tree",
			items: [][]byte{
				[]byte("a"),
				[]byte("b"),
				[]byte("c"),
			},
			expectedTree: [][]byte{
				crypto.Hash([]byte("a")),
				crypto.Hash([]byte("b")),
				crypto.Hash([]byte("c")),
				nil,
				crypto.Hash(append(crypto.Hash([]byte("a")), crypto.Hash([]byte("b"))...)),
				crypto.Hash(append(crypto.Hash([]byte("c")), crypto.Hash([]byte("c"))...)),
				crypto.Hash(append(
					crypto.Hash(append(crypto.Hash([]byte("a")), crypto.Hash([]byte("b"))...)),
					crypto.Hash(append(crypto.Hash([]byte("c")), crypto.Hash([]byte("c"))...))...,
				)),
			},
			expectedRoot: crypto.Hash(
				append(
					crypto.Hash(append(crypto.Hash([]byte("a")), crypto.Hash([]byte("b"))...)),
					crypto.Hash(append(crypto.Hash([]byte("c")), crypto.Hash([]byte("c"))...))...,
				),
			),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root, tree, err := MerkleTree(test.items)
			require.NoError(t, err)
			require.Equal(t, test.expectedRoot, root)
			require.Equal(t, test.expectedTree, tree)
		})
	}
}

func TestUint64PercentageDiv(t *testing.T) {
	tests := []struct {
		name     string
		detail   string
		dividend uint64
		divisor  uint64
		expected uint64
	}{
		{
			name:     "100 / 0",
			detail:   "divide by 0",
			dividend: 100,
			divisor:  0,
			expected: 0,
		},
		{
			name:     "0 / 100",
			detail:   "0 divided by 100",
			dividend: 0,
			divisor:  100,
			expected: 0,
		},
		{
			name:     "100/100",
			detail:   "100 divided by 100",
			dividend: 100,
			divisor:  100,
			expected: 100,
		},
		{
			name:     "101%",
			detail:   "can't go above 100%",
			dividend: 500,
			divisor:  100,
			expected: 100,
		},
		{
			name:     "66%",
			detail:   "2 divided by 3",
			dividend: 2,
			divisor:  3,
			expected: 66,
		},
		{
			name:     "33%",
			detail:   "1 divided by 3",
			dividend: 1,
			divisor:  3,
			expected: 33,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.expected, Uint64PercentageDiv(test.dividend, test.divisor))
		})
	}
}

func TestUint64Percentage(t *testing.T) {
	tests := []struct {
		name     string
		detail   string
		amount   uint64
		percent  uint64
		expected uint64
	}{
		{
			name:     "0%",
			detail:   "0% percent of 100",
			amount:   100,
			percent:  0,
			expected: 0,
		},
		{
			name:     "100%",
			detail:   "100% percent of 100",
			amount:   100,
			percent:  100,
			expected: 100,
		},
		{
			name:     "101%",
			detail:   "can't go above 100%",
			amount:   100,
			percent:  100,
			expected: 100,
		},
		{
			name:     "33%",
			detail:   "33% of 100",
			amount:   100,
			percent:  33,
			expected: 33,
		},
		{
			name:     "66%",
			detail:   "66% of 100",
			amount:   100,
			percent:  66,
			expected: 66,
		},
		{
			name:     "99%",
			detail:   "99% of 1",
			amount:   1,
			percent:  99,
			expected: 0,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.expected, Uint64Percentage(test.amount, test.percent))
		})
	}
}

func TestUint64ReducePercentage(t *testing.T) {
	tests := []struct {
		name     string
		detail   string
		amount   uint64
		percent  uint64
		expected uint64
	}{
		{
			name:     "0%",
			detail:   "0% percent of 100",
			amount:   100,
			percent:  0,
			expected: 100,
		},
		{
			name:     "100%",
			detail:   "100% percent of 100",
			amount:   100,
			percent:  100,
			expected: 0,
		},
		{
			name:     "101%",
			detail:   "can't go above 100%",
			amount:   100,
			percent:  100,
			expected: 0,
		},
		{
			name:     "33%",
			detail:   "33% of 100",
			amount:   100,
			percent:  33,
			expected: 67,
		},
		{
			name:     "66%",
			detail:   "66% of 100",
			amount:   100,
			percent:  66,
			expected: 34,
		},
		{
			name:     "99%",
			detail:   "99% of 1",
			amount:   1,
			percent:  99,
			expected: 0,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.expected, Uint64ReducePercentage(test.amount, test.percent))
		})
	}
}

func TestValidURLInput(t *testing.T) {
	tests := []struct {
		name     string
		expected bool
	}{
		{"localhost", true},                     // valid hostname
		{"example.com", true},                   // valid hostname
		{"192.168.1.1", true},                   // valid IPv4
		{"[2001:db8::1]", true},                 // valid IPv6
		{"127.0.0.1", true},                     // valid IPv4
		{"[::1]", true},                         // valid IPv6
		{"tcp://localhost", true},               // valid hostname with tcp://
		{"tcp://example.com", true},             // valid hostname with tcp://
		{"tcp://192.168.1.1", true},             // valid IPv4 with tcp://
		{"tcp://[2001:db8::1]", true},           // valid IPv6 with tcp://
		{"subdomain.example.com", true},         // valid subdomain
		{"", false},                             // empty input
		{"tcp://", false},                       // missing hostname/IP
		{"192.168.1.1:443", true},               // valid (port allowed)
		{"tcp://localhost:8080", true},          // valid (port allowed)
		{"localhost:8080", true},                // valid (port allowed)
		{"tcp://192.168.1.1:80", true},          // valid (port allowed)
		{"example.com:1234", true},              // valid (port allowed)
		{"localhost/extra", false},              // invalid (sub-path not allowed)
		{"example.com/path/to/resource", false}, // invalid (sub-path not allowed)
		{"192.168.1.1/resource", false},         // invalid (sub-path not allowed)
		{"[::1]/path", false},                   // invalid (sub-path not allowed)
		{"example.com#", false},                 // invalid (fragment not allowed)
		{"example.com?", false},                 // invalid (query string not allowed)
		{"example.com/path#fragment", false},    // invalid (path and fragment not allowed)
		{"sub_domain.example.com", false},       // invalid (underscore not allowed in hostname)
		{"example..com", false},                 // invalid (double dot in hostname)
		{"example.com/", false},                 // invalid (trailing slash not allowed)
		{"192.168.1.1/", false},                 // invalid (trailing slash not allowed)
		{"[2001:db8::1]/", false},               // invalid (trailing slash not allowed)
		{"exa mple.com", false},                 // invalid (space in hostname)
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.expected, ValidNetURLInput(test.name))
		})
	}
}

func TestLengthedPrefix(t *testing.T) {
	tests := []struct {
		name     string
		segments [][]byte
	}{
		{
			name:     "empty key",
			segments: nil,
		},
		{
			name: "one segment",
			segments: [][]byte{
				[]byte("a"),
			},
		},
		{
			name: "two fixed length segments",
			segments: [][]byte{
				[]byte("ab"),
				[]byte("cd"),
			},
		},
		{
			name: "three variable length segments",
			segments: [][]byte{
				[]byte("abcdef"),
				[]byte("ghijk"),
				[]byte("l"),
			},
		},
		{
			name: "zero length injected",
			segments: [][]byte{
				[]byte("abcdef"),
				[]byte(""),
				[]byte("l"),
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := DecodeLengthPrefixed(JoinLenPrefix(test.segments...))
			require.Equal(t, test.segments, got)
		})
	}
}

func TestResetTimer(t *testing.T) {
	timer := NewTimer()
	duration := 100 * time.Millisecond

	ResetTimer(timer, duration)

	// wait for the timer to fire
	select {
	case <-timer.C:
	case <-time.After(150 * time.Millisecond):
		t.Error("timer did not fire after ResetTimer")
	}
}

func TestStopTimer(t *testing.T) {
	timer := time.NewTimer(1 * time.Second)
	StopTimer(timer)

	// ensure the timer channel is drained
	select {
	case <-timer.C:
		// timer channel was drained successfully
	default:
	}
}

func TestUnmarshalRejectsUnknownBlockFields(t *testing.T) {
	block := &Block{BlockHeader: &BlockHeader{NetworkId: 1}}
	bz, err := Marshal(block)
	require.NoError(t, err)

	withUnknown := appendUnknownField(bz)
	err = Unmarshal(withUnknown, &Block{})
	require.Error(t, err)

	require.NoError(t, Unmarshal(bz, &Block{}))
}

func TestUnmarshalRejectsUnknownTransactionFields(t *testing.T) {
	tx := &Transaction{
		MessageType:   "noop",
		Msg:           &anypb.Any{},
		Signature:     &Signature{},
		Time:          1,
		CreatedHeight: 1,
		NetworkId:     1,
		ChainId:       1,
	}
	bz, err := Marshal(tx)
	require.NoError(t, err)

	withUnknown := appendUnknownField(bz)
	err = Unmarshal(withUnknown, &Transaction{})
	require.Error(t, err)

	require.NoError(t, Unmarshal(bz, &Transaction{}))
}

func appendUnknownField(b []byte) []byte {
	unknown := protowire.AppendTag(nil, 9999, protowire.VarintType)
	unknown = protowire.AppendVarint(unknown, 1)
	return append(b, unknown...)
}

func TestUnmarshalRejectsOversizedLists(t *testing.T) {
	block := &Block{BlockHeader: &BlockHeader{NetworkId: 1}}
	for i := 0; i < protoMaxListLen+1; i++ {
		block.Transactions = append(block.Transactions, []byte{1})
	}
	bz, err := Marshal(block)
	require.NoError(t, err)
	require.Error(t, Unmarshal(bz, &Block{}))
}

func TestUnmarshalPreflightRejectsHugeFieldLengths(t *testing.T) {
	block := &Block{BlockHeader: &BlockHeader{NetworkId: 1}}
	bz, err := Marshal(block)
	require.NoError(t, err)

	extra := protowire.AppendTag(nil, 2, protowire.BytesType)
	extra = protowire.AppendVarint(extra, protoMaxFieldBytes+1)
	bz = append(bz, extra...)

	require.Error(t, Unmarshal(bz, &Block{}))
}

func TestAddUint64(t *testing.T) {
	sum, overflow := AddUint64(2, 3)
	require.Equal(t, uint64(5), sum)
	require.False(t, overflow)

	sum, overflow = AddUint64(^uint64(0), 1)
	require.Equal(t, uint64(0), sum)
	require.True(t, overflow)
}

func TestSkipToIndex(t *testing.T) {
	tests := []struct {
		name            string
		detail          string
		params          PageParams
		expectedIndex   int
		expectedPerPage int
	}{
		{
			name:            "zero value params",
			detail:          "an unset page number and per page use the defaults",
			params:          PageParams{},
			expectedIndex:   0,
			expectedPerPage: 10,
		},
		{
			name:            "second page",
			detail:          "the start index skips the previous page",
			params:          PageParams{PageNumber: 2, PerPage: 5},
			expectedIndex:   5,
			expectedPerPage: 5,
		},
		{
			name:            "per page above the max",
			detail:          "the per page is capped at the max",
			params:          PageParams{PageNumber: 2, PerPage: 10000},
			expectedIndex:   5000,
			expectedPerPage: 5000,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			params := test.params
			require.Equal(t, test.expectedIndex, params.skipToIndex())
			require.Equal(t, test.expectedPerPage, params.PerPage)
		})
	}
}

func TestPageLoadArray(t *testing.T) {
	// create a slice of 12 tx results to page over
	slice := make([]*TxResult, 0, 12)
	for i := 0; i < 12; i++ {
		slice = append(slice, &TxResult{MessageType: fmt.Sprintf("%d", i)})
	}
	// load the second page of 5
	results := new(TxResults)
	page := NewPage(PageParams{PageNumber: 2, PerPage: 5}, TxResultsPageName)
	require.Nil(t, page.LoadArray(slice, results, func(item any) ErrorI {
		*results = append(*results, item.(*TxResult))
		return nil
	}))
	// the page holds the 5 items after the first page and knows about the rest
	require.Equal(t, 5, page.Count)
	require.Equal(t, 12, page.TotalCount)
	require.Equal(t, 3, page.TotalPages)
	require.Len(t, *results, 5)
	require.Equal(t, "5", (*results)[0].MessageType)
	require.Equal(t, "9", (*results)[4].MessageType)
	// a non-slice input is an invalid argument
	require.NotNil(t, new(Page).LoadArray("not-a-slice", results, func(any) ErrorI { return nil }))
	// a callback error is propagated
	require.NotNil(t, NewPage(PageParams{}, TxResultsPageName).LoadArray(slice, results, func(any) ErrorI {
		return ErrInvalidArgument()
	}))
}

func TestPageJSON(t *testing.T) {
	// create a page holding a registered pageable type
	results := &TxResults{{MessageType: "send"}}
	expected := NewPage(PageParams{PageNumber: 1, PerPage: 10}, TxResultsPageName)
	require.Nil(t, expected.LoadArray([]*TxResult{{MessageType: "send"}}, results, func(item any) ErrorI { return nil }))
	// marshal the page to json
	jsonBytes, err := MarshalJSON(expected)
	require.Nil(t, err)
	// unmarshal the json back into a page
	got := new(Page)
	require.Nil(t, UnmarshalJSON(jsonBytes, got))
	require.Equal(t, expected.Type, got.Type)
	require.Equal(t, expected.TotalCount, got.TotalCount)
	require.EqualExportedValues(t, results, got.Results)
	// an unregistered page type is rejected
	require.Error(t, new(Page).UnmarshalJSON([]byte(`{"type":"unknown","results":[]}`)))
	// malformed json is rejected
	require.Error(t, new(Page).UnmarshalJSON([]byte(`not-json`)))
}

func TestMustMarshalJSON(t *testing.T) {
	// a marshalable object returns the json bytes
	require.JSONEq(t, `{"a":1}`, string(MustMarshalJSON(map[string]int{"a": 1})))
	// an un-marshalable object returns nil instead of panicking
	require.Nil(t, MustMarshalJSON(make(chan int)))
}

func TestMarshalJSONIndentString(t *testing.T) {
	got, err := MarshalJSONIndentString(map[string]int{"a": 1})
	require.Nil(t, err)
	require.Equal(t, "{\n  \"a\": 1\n}", got)
}

func TestJSONFile(t *testing.T) {
	dir := t.TempDir()
	expected := map[string]string{"key": "value"}
	// save the object to a file
	require.Nil(t, SaveJSONToFile(expected, dir, "test.json"))
	// read the object back from the file
	got := make(map[string]string)
	require.Nil(t, NewJSONFromFile(&got, dir, "test.json"))
	require.Equal(t, expected, got)
	// a missing file is a read error
	err := NewJSONFromFile(&got, dir, "does-not-exist.json")
	require.NotNil(t, err)
	require.Equal(t, ErrReadFile(err).Code(), err.Code())
	// a non-existent directory is a write error
	err = SaveJSONToFile(expected, filepath.Join(dir, "does-not-exist"), "test.json")
	require.NotNil(t, err)
	require.Equal(t, ErrWriteFile(err).Code(), err.Code())
}

func TestPublicKeyFromBytes(t *testing.T) {
	// a valid public key is converted
	expected := newTestPublicKeyBytes(t)
	got, err := PublicKeyFromBytes(expected)
	require.Nil(t, err)
	require.Equal(t, expected, got.Bytes())
	// an invalid public key is rejected
	_, err = PublicKeyFromBytes([]byte("not-a-public-key"))
	require.NotNil(t, err)
	require.Equal(t, ErrPubKeyFromBytes(err).Code(), err.Code())
}

func TestBigLess(t *testing.T) {
	require.True(t, BigLess(big.NewInt(1), big.NewInt(2)))
	require.False(t, BigLess(big.NewInt(2), big.NewInt(2)))
	require.False(t, BigLess(big.NewInt(3), big.NewInt(2)))
}

func TestUint64ToBigFloat(t *testing.T) {
	got := Uint64ToBigFloat(100)
	value, _ := got.Uint64()
	require.Equal(t, uint64(100), value)
}

func TestHexBytes(t *testing.T) {
	expected := HexBytes("canopy")
	// a hex string converts to hex bytes
	got, err := NewHexBytesFromString(expected.String())
	require.Nil(t, err)
	require.Equal(t, expected, got)
	// a non hex string is rejected
	_, err = NewHexBytesFromString("not-hex")
	require.NotNil(t, err)
	require.Equal(t, ErrJSONUnmarshal(err).Code(), err.Code())
	// hex bytes round trip through json as a hex string
	jsonBytes, e := json.Marshal(expected)
	require.NoError(t, e)
	require.JSONEq(t, fmt.Sprintf("%q", expected.String()), string(jsonBytes))
	gotJSON := new(HexBytes)
	require.NoError(t, json.Unmarshal(jsonBytes, gotJSON))
	require.Equal(t, expected, *gotJSON)
	// non string json is rejected
	require.Error(t, json.Unmarshal([]byte(`1`), gotJSON))
	// a non hex json string is rejected
	require.Error(t, json.Unmarshal([]byte(`"not-hex"`), gotJSON))
}

func TestBytesToTruncatedStringShortInput(t *testing.T) {
	// a slice at or below 10 bytes is fully hex encoded
	require.Equal(t, "63616e6f7079", BytesToTruncatedString([]byte("canopy")))
}

func TestCatchPanic(t *testing.T) {
	// a panic in the deferred function's caller is recovered
	require.NotPanics(t, func() {
		defer CatchPanic(NewNullLogger())
		panic("recover me")
	})
}

func TestRetry(t *testing.T) {
	// the retry allows maxLoops+1 attempts
	retry := NewRetry(1, 2)
	for i := 0; i < 3; i++ {
		require.True(t, retry.WaitAndDoRetry())
	}
	require.False(t, retry.WaitAndDoRetry())
	// the wait time doubles after the first attempt
	require.Equal(t, uint64(4), retry.waitTimeMS)
}

func TestTruncateSlice(t *testing.T) {
	// a nil slice stays nil
	require.Nil(t, TruncateSlice[int](nil, 5))
	// a slice below the max is untouched
	require.Equal(t, []int{1, 2}, TruncateSlice([]int{1, 2}, 5))
	// a slice above the max is truncated
	require.Equal(t, []int{1, 2}, TruncateSlice([]int{1, 2, 3, 4}, 2))
}

func TestDeDuplicator(t *testing.T) {
	deDuplicator := NewDeDuplicator[string]()
	// the first occurrence isn't a duplicate
	require.False(t, deDuplicator.Found("a"))
	// the second occurrence is
	require.True(t, deDuplicator.Found("a"))
	require.Len(t, deDuplicator.Map(), 1)
	// a deleted key isn't a duplicate anymore
	deDuplicator.Delete("a")
	require.False(t, deDuplicator.Found("a"))
}

func TestAppend(t *testing.T) {
	a, b := []byte("foo"), []byte("bar")
	got := Append(a, b)
	require.Equal(t, []byte("foobar"), got)
	// the inputs aren't aliased by the output
	got[0] = 'x'
	require.Equal(t, []byte("foo"), a)
}

func TestAppendWithBuffer(t *testing.T) {
	a, b := []byte("foo"), []byte("bar")
	// a buffer that's too small is grown
	buffer := make([]byte, 0)
	require.Equal(t, []byte("foobar"), AppendWithBuffer(&buffer, a, b))
	// a buffer with enough capacity is re-used
	buffer = make([]byte, 0, 32)
	got := AppendWithBuffer(&buffer, a, b)
	require.Equal(t, []byte("foobar"), got)
	require.Equal(t, 32, cap(buffer))
	// a shorter append re-slices the buffer
	require.Equal(t, []byte("foo"), AppendWithBuffer(&buffer, a, nil))
}

func TestEqualByteSlices(t *testing.T) {
	a := [][]byte{[]byte("a"), []byte("b")}
	require.True(t, EqualByteSlices(a, [][]byte{[]byte("a"), []byte("b")}))
	// a different length isn't equal
	require.False(t, EqualByteSlices(a, [][]byte{[]byte("a")}))
	// a different item isn't equal
	require.False(t, EqualByteSlices(a, [][]byte{[]byte("a"), []byte("c")}))
}

func TestContainsByteSlice(t *testing.T) {
	list := [][]byte{[]byte("a"), []byte("b")}
	require.True(t, ContainsByteSlice(list, []byte("b")))
	require.False(t, ContainsByteSlice(list, []byte("c")))
	require.False(t, ContainsByteSlice(nil, []byte("a")))
}

func TestSqrtProductUint64(t *testing.T) {
	require.Equal(t, uint64(6), SqrtProductUint64(4, 9))
	// the result is truncated
	require.Equal(t, uint64(3), SqrtProductUint64(3, 4))
	// the intermediate product may exceed a uint64
	require.Equal(t, ^uint64(0)-1, SqrtProductUint64(^uint64(0)-1, ^uint64(0)-1))
	require.Zero(t, SqrtProductUint64(0, 10))
}

func TestSafeMulDiv(t *testing.T) {
	require.Equal(t, uint64(50), SafeMulDiv(100, 50, 100))
	// a zero divisor returns zero instead of panicking
	require.Zero(t, SafeMulDiv(100, 50, 0))
	// the intermediate product may exceed a uint64
	require.Equal(t, ^uint64(0), SafeMulDiv(^uint64(0), 10, 10))
}

func TestIntSqrt(t *testing.T) {
	require.Zero(t, IntSqrt(0))
	require.Equal(t, uint64(1), IntSqrt(1))
	require.Equal(t, uint64(3), IntSqrt(9))
	// the result is truncated
	require.Equal(t, uint64(3), IntSqrt(15))
}

func TestMemHash(t *testing.T) {
	// the same input hashes to the same value within a process
	require.Equal(t, MemHash([]byte("canopy")), MemHash([]byte("canopy")))
	// a different input hashes to a different value
	require.NotEqual(t, MemHash([]byte("canopy")), MemHash([]byte("canopy2")))
}

func TestRandSlice(t *testing.T) {
	got := RandSlice(32)
	require.Len(t, got, 32)
	// two calls don't produce the same bytes
	require.NotEqual(t, got, RandSlice(32))
	require.Empty(t, RandSlice(0))
}

func TestPrintStackTrace(t *testing.T) {
	got := PrintStackTrace(false)
	require.NotEmpty(t, got)
	require.Contains(t, got[0], "TestPrintStackTrace")
}

func TestTimeTrack(t *testing.T) {
	logger := NewNullLogger()
	// a call below the max duration isn't logged
	TimeTrack(logger, time.Now(), time.Hour)
	// a call above the max duration is logged
	TimeTrack(logger, time.Now().Add(-time.Hour), time.Millisecond)
}
