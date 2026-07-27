package lib

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/anypb"
)

const (
	testPluginMessageName = "testplugin.SendMessage"
	testPluginTypeURL     = "type.googleapis.com/" + testPluginMessageName
	testPluginCommonName  = "send"
	testPluginEventName   = "testplugin.SendEvent"
	testPluginEventURL    = "type.googleapis.com/" + testPluginEventName
)

// newTestPluginConfig() returns a plugin config holding a synthetic file descriptor with
// a transaction message (with a single 'amount' field) and an event message
func newTestPluginConfig(t *testing.T) *PluginConfig {
	t.Helper()
	fileDescriptor := &descriptorpb.FileDescriptorProto{
		Name:    proto.String("testplugin.proto"),
		Package: proto.String("testplugin"),
		Syntax:  proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{
				Name: proto.String("SendMessage"),
				Field: []*descriptorpb.FieldDescriptorProto{{
					Name:     proto.String("amount"),
					JsonName: proto.String("amount"),
					Number:   proto.Int32(1),
					Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
					Type:     descriptorpb.FieldDescriptorProto_TYPE_UINT64.Enum(),
				}},
			},
			{Name: proto.String("SendEvent")},
		},
	}
	bz, err := proto.Marshal(fileDescriptor)
	require.NoError(t, err)
	return &PluginConfig{
		Name:                  "test-plugin",
		SupportedTransactions: []string{testPluginCommonName},
		FileDescriptorProtos:  [][]byte{bz},
		TransactionTypeUrls:   []string{testPluginTypeURL},
		EventTypeUrls:         []string{testPluginEventURL},
	}
}

// registerTestPlugin() registers the test plugin with the global registry and restores it after the test
func registerTestPlugin(t *testing.T) {
	t.Helper()
	previous := globalPluginSchemaRegistry
	t.Cleanup(func() { globalPluginSchemaRegistry = previous })
	globalPluginSchemaRegistry = NewPluginSchemaRegistry()
	require.Nil(t, globalPluginSchemaRegistry.Register(newTestPluginConfig(t)))
}

func TestPluginSchemaRegistryRegister(t *testing.T) {
	registry := NewPluginSchemaRegistry()
	// a nil or empty config is a no-op
	require.Nil(t, registry.Register(nil))
	require.Nil(t, registry.Register(&PluginConfig{}))
	require.Nil(t, registry.FindMessageDescriptorForTypeURL(testPluginTypeURL))
	// register the test plugin
	require.Nil(t, registry.Register(newTestPluginConfig(t)))
	// the transaction message is findable by type url, fully qualified name and common name
	desc := registry.FindMessageDescriptorForTypeURL(testPluginTypeURL)
	require.NotNil(t, desc)
	require.Equal(t, testPluginMessageName, string(desc.FullName()))
	require.Equal(t, desc, registry.FindMessageDescriptorForTypeURL(testPluginMessageName))
	require.Equal(t, desc, registry.FindMessageDescriptorForMessageType(testPluginCommonName))
	// the event message is findable by type url
	require.NotNil(t, registry.FindMessageDescriptorForTypeURL(testPluginEventURL))
	// unknown lookups (and empty inputs) return nil
	require.Nil(t, registry.FindMessageDescriptorForTypeURL(""))
	require.Nil(t, registry.FindMessageDescriptorForMessageType(""))
	require.Nil(t, registry.FindMessageDescriptorForMessageType("unknown"))
	require.Nil(t, registry.FindMessageDescriptorForTypeURL("type.googleapis.com/unknown.Message"))
}

func TestPluginSchemaRegistryRegisterInvalid(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(config *PluginConfig)
	}{
		{
			name:   "malformed file descriptor",
			mutate: func(config *PluginConfig) { config.FileDescriptorProtos = [][]byte{{0xFF, 0xFF}} },
		},
		{
			name:   "empty message name in type url",
			mutate: func(config *PluginConfig) { config.TransactionTypeUrls = []string{"type.googleapis.com/"} },
		},
		{
			name:   "transaction message not in the file descriptor",
			mutate: func(config *PluginConfig) { config.TransactionTypeUrls = []string{"type.googleapis.com/not.Found"} },
		},
		{
			name:   "event message not in the file descriptor",
			mutate: func(config *PluginConfig) { config.EventTypeUrls = []string{"type.googleapis.com/not.Found"} },
		},
		{
			name:   "supported transactions count mismatch",
			mutate: func(config *PluginConfig) { config.SupportedTransactions = []string{"send", "extra"} },
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registry, config := NewPluginSchemaRegistry(), newTestPluginConfig(t)
			test.mutate(config)
			err := registry.Register(config)
			require.NotNil(t, err)
			require.Equal(t, ErrInvalidPluginSchema(err).Code(), err.Code())
			// a failed registration leaves the registry untouched
			require.Nil(t, registry.FindMessageDescriptorForTypeURL(testPluginTypeURL))
		})
	}
}

func TestMarshalAnyProtoJSON(t *testing.T) {
	// a nil any yields nil json
	got, err := MarshalAnyProtoJSON(nil)
	require.NoError(t, err)
	require.Nil(t, got)
	// a well known any is marshalled to json
	a, e := NewAny(&Signature{PublicKey: []byte("public-key"), Signature: []byte("signature")})
	require.Nil(t, e)
	got, err = MarshalAnyProtoJSON(a)
	require.NoError(t, err)
	require.Contains(t, string(got), "@type")
	// the json round trips back into an any
	fromJSON, e := AnyFromProtoJSON(got)
	require.Nil(t, e)
	require.Equal(t, a.TypeUrl, fromJSON.TypeUrl)
	require.Equal(t, a.Value, fromJSON.Value)
}

func TestAnyFromProtoJSONInvalid(t *testing.T) {
	// an empty payload is rejected
	_, err := AnyFromProtoJSON(nil)
	require.NotNil(t, err)
	require.Equal(t, ErrJSONUnmarshal(err).Code(), err.Code())
	// a payload without an '@type' is rejected
	_, err = AnyFromProtoJSON(json.RawMessage(`{"foo":"bar"}`))
	require.NotNil(t, err)
}

func TestAnyFromJSONForMessageType(t *testing.T) {
	registerTestPlugin(t)
	// by common message name
	got, err := AnyFromJSONForMessageType(testPluginCommonName, json.RawMessage(`{"amount":"5"}`))
	require.Nil(t, err)
	require.Equal(t, testPluginTypeURL, got.TypeUrl)
	require.NotEmpty(t, got.Value)
	// by type url
	byTypeURL, err := AnyFromJSONForMessageType(testPluginTypeURL, json.RawMessage(`{"amount":"5"}`))
	require.Nil(t, err)
	require.Equal(t, got.TypeUrl, byTypeURL.TypeUrl)
	require.Equal(t, got.Value, byTypeURL.Value)
}

func TestAnyFromJSONForMessageTypeInvalid(t *testing.T) {
	registerTestPlugin(t)
	// an empty message type is unknown
	_, err := AnyFromJSONForMessageType("", json.RawMessage(`{}`))
	require.NotNil(t, err)
	require.Equal(t, ErrUnknownMessageName("").Code(), err.Code())
	// an unregistered message type is unknown
	_, err = AnyFromJSONForMessageType("unknown", json.RawMessage(`{}`))
	require.NotNil(t, err)
	require.Equal(t, ErrUnknownMessageName("unknown").Code(), err.Code())
	// json that doesn't conform to the schema is rejected
	_, err = AnyFromJSONForMessageType(testPluginCommonName, json.RawMessage(`{"unknown":1}`))
	require.NotNil(t, err)
	require.Equal(t, ErrJSONUnmarshal(err).Code(), err.Code())
}

func TestMarshalAnypbJSONWithPluginSchema(t *testing.T) {
	registerTestPlugin(t)
	// a plugin message is marshalled using the registered schema
	a, err := AnyFromJSONForMessageType(testPluginCommonName, json.RawMessage(`{"amount":"5"}`))
	require.Nil(t, err)
	got, e := MarshalAnypbJSON(a)
	require.NoError(t, e)
	require.JSONEq(t, `{"amount":"5"}`, string(got))
}

func TestMarshalAnypbJSON(t *testing.T) {
	// a nil any yields nil json
	got, err := MarshalAnypbJSON(nil)
	require.NoError(t, err)
	require.Nil(t, got)
	// an unresolvable any is rejected
	_, err = MarshalAnypbJSON(&anypb.Any{TypeUrl: "type.googleapis.com/does.Not.Exist"})
	require.ErrorContains(t, err, "unable to marshal any payload type")
}
