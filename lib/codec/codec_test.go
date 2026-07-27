package codec

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

var cdc = Protobuf{}

func TestProtobuf(t *testing.T) {
	v := &Test{I: 1}
	bz, err := cdc.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err = cdc.Unmarshal(bz, v); err != nil {
		t.Fatal(err)
	}
}

func TestToAndFromAny(t *testing.T) {
	expected := &Test{I: 42}
	// pack the message into an 'any'
	a, err := cdc.ToAny(expected)
	require.NoError(t, err)
	require.Equal(t, "type.googleapis.com/types.Test", a.TypeUrl)
	// unpack the 'any' back into a message
	got, err := cdc.FromAny(a)
	require.NoError(t, err)
	require.EqualExportedValues(t, expected, got)
}

func TestFromAnyUnknownType(t *testing.T) {
	// an 'any' with a type url that isn't in the global proto registry
	_, err := cdc.FromAny(&anypb.Any{TypeUrl: "type.googleapis.com/does.Not.Exist"})
	require.Error(t, err)
}

// testProtoBytes() returns proto bytes with a varint field 1, a length delimited (string) field 2
// and a length delimited (message) field 3
func testProtoBytes(t *testing.T) (bz []byte, stringFieldValue string, messageField *Test) {
	t.Helper()
	stringFieldValue, messageField = "canopy", &Test{I: 7}
	messageBytes, err := proto.Marshal(messageField)
	require.NoError(t, err)
	bz = protowire.AppendVarint(bz, protowire.EncodeTag(1, protowire.VarintType))
	bz = protowire.AppendVarint(bz, 99)
	bz = protowire.AppendVarint(bz, protowire.EncodeTag(2, protowire.BytesType))
	bz = protowire.AppendBytes(bz, []byte(stringFieldValue))
	bz = protowire.AppendVarint(bz, protowire.EncodeTag(3, protowire.BytesType))
	bz = protowire.AppendBytes(bz, messageBytes)
	return
}

func TestGetRawProtoField(t *testing.T) {
	protoBytes, stringField, messageField := testProtoBytes(t)
	// length delimited field: the raw value is returned without the length prefix
	got, err := GetRawProtoField(protoBytes, 2)
	require.NoError(t, err)
	require.Equal(t, stringField, string(got))
	// a nested message may be unmarshalled directly from the returned bytes
	got, err = GetRawProtoField(protoBytes, 3)
	require.NoError(t, err)
	gotMessage := new(Test)
	require.NoError(t, proto.Unmarshal(got, gotMessage))
	require.EqualExportedValues(t, messageField, gotMessage)
	// non length delimited field: the raw varint bytes are returned
	got, err = GetRawProtoField(protoBytes, 1)
	require.NoError(t, err)
	value, n := protowire.ConsumeVarint(got)
	require.Positive(t, n)
	require.Equal(t, uint64(99), value)
}

func TestGetRawProtoFieldErrors(t *testing.T) {
	protoBytes, _, _ := testProtoBytes(t)
	// the field number isn't in the message
	_, err := GetRawProtoField(protoBytes, 4)
	require.ErrorContains(t, err, "not found")
	// the tag is malformed
	_, err = GetRawProtoField([]byte{0xFF}, 1)
	require.ErrorContains(t, err, "invalid tag")
	// the length prefix of field 1 promises more bytes than the buffer holds
	truncated := protowire.AppendVarint(nil, protowire.EncodeTag(1, protowire.BytesType))
	truncated = append(protowire.AppendVarint(truncated, 10), 'a')
	_, err = GetRawProtoField(truncated, 1)
	require.ErrorContains(t, err, "exceeds buffer bounds")
}

func TestNullifyProtoField(t *testing.T) {
	protoBytes, stringField, _ := testProtoBytes(t)
	// remove the nested message field
	got, err := NullifyProtoField(protoBytes, 3)
	require.NoError(t, err)
	// the removed field is gone
	_, err = GetRawProtoField(got, 3)
	require.ErrorContains(t, err, "not found")
	// the remaining fields are untouched
	remaining, err := GetRawProtoField(got, 2)
	require.NoError(t, err)
	require.Equal(t, stringField, string(remaining))
	require.Less(t, len(got), len(protoBytes))
	// nullifying a field that doesn't exist is a no-op
	got, err = NullifyProtoField(protoBytes, 4)
	require.NoError(t, err)
	require.Equal(t, protoBytes, got)
	// a malformed tag is rejected
	_, err = NullifyProtoField([]byte{0xFF}, 1)
	require.ErrorContains(t, err, "invalid tag")
}

func TestNullifyProtoFieldIsUnmarshalable(t *testing.T) {
	// a message with two fields where the second is nullified
	// should unmarshal into the message with the second field zeroed
	expected := wrapperspb.String("keep-me")
	bz, err := proto.Marshal(expected)
	require.NoError(t, err)
	bz = protowire.AppendVarint(bz, protowire.EncodeTag(2, protowire.VarintType))
	bz = protowire.AppendVarint(bz, 1)
	nullified, err := NullifyProtoField(bz, 2)
	require.NoError(t, err)
	got := new(wrapperspb.StringValue)
	require.NoError(t, proto.Unmarshal(nullified, got))
	require.Equal(t, expected.Value, got.Value)
}
