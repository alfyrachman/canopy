package lib

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/anypb"
)

func TestEventsTracker_Add(t *testing.T) {
	tracker := &EventsTracker{}
	event := &Event{EventType: "test"}

	err := tracker.Add(event)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tracker.Events) != 1 {
		t.Errorf("expected 1 event, got %d", len(tracker.Events))
	}
}

func TestEventsTracker_Add_Nil(t *testing.T) {
	var tracker *EventsTracker

	err := tracker.Add(&Event{})
	if err == nil {
		t.Error("expected error for nil tracker")
	}
}

func TestEventsTracker_Refer(t *testing.T) {
	tracker := &EventsTracker{}
	ref := "test-reference"

	tracker.Refer(ref)

	if tracker.Reference != ref {
		t.Errorf("expected reference %s, got %s", ref, tracker.Reference)
	}
}

func TestEventsTracker_GetReference(t *testing.T) {
	tracker := &EventsTracker{Reference: "test-ref"}

	ref := tracker.GetReference()
	if ref != "test-ref" {
		t.Errorf("expected 'test-ref', got %s", ref)
	}
}

func TestEventsTracker_Reset(t *testing.T) {
	tracker := &EventsTracker{
		Reference: "test",
		Events:    Events{&Event{EventType: "test"}},
	}

	events := tracker.Reset()

	if len(events) != 1 {
		t.Errorf("expected 1 event, got %d", len(events))
	}
	if tracker.Reference != "" {
		t.Errorf("expected empty reference after reset, got %s", tracker.Reference)
	}
	if len(tracker.Events) != 0 {
		t.Errorf("expected empty events after reset, got %d", len(tracker.Events))
	}
}

func TestEvents_Len(t *testing.T) {
	events := Events{&Event{}, &Event{}}

	if events.Len() != 2 {
		t.Errorf("expected length 2, got %d", events.Len())
	}
}

func TestEvent_MarshalJSON(t *testing.T) {
	event := &Event{
		EventType: "test",
		Height:    100,
	}

	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty JSON data")
	}
}

func TestEvent_UnmarshalJSON(t *testing.T) {
	jsonData := `{"eventType":"test","height":100}`

	var event Event
	err := json.Unmarshal([]byte(jsonData), &event)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if event.EventType != "test" {
		t.Errorf("expected eventType 'test', got %s", event.EventType)
	}
	if event.Height != 100 {
		t.Errorf("expected height 100, got %d", event.Height)
	}
}

func TestEventOrderBookSwap_MarshalJSON(t *testing.T) {
	swap := &EventOrderBookSwap{
		SoldAmount:   1000,
		BoughtAmount: 2000,
	}

	data, err := json.Marshal(swap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty JSON data")
	}
}

func TestEventOrderBookSwap_UnmarshalJSON(t *testing.T) {
	jsonData := `{"soldAmount":1000,"boughtAmount":2000}`

	var swap EventOrderBookSwap
	err := json.Unmarshal([]byte(jsonData), &swap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if swap.SoldAmount != 1000 {
		t.Errorf("expected soldAmount 1000, got %d", swap.SoldAmount)
	}
	if swap.BoughtAmount != 2000 {
		t.Errorf("expected boughtAmount 2000, got %d", swap.BoughtAmount)
	}
}

func TestEventJSONRoundTrip(t *testing.T) {
	orderID := []byte("order-id")
	tests := []struct {
		name   string
		detail string
		msg    isEvent_Msg
		typ    EventType
	}{
		{
			name:   "reward",
			detail: "the reward payload survives the round trip",
			msg:    &Event_Reward{Reward: &EventReward{Amount: 100}},
			typ:    EventTypeReward,
		},
		{
			name:   "slash",
			detail: "the slash payload survives the round trip",
			msg:    &Event_Slash{Slash: &EventSlash{Amount: 5}},
			typ:    EventTypeSlash,
		},
		{
			name:   "auto pause",
			detail: "an empty payload survives the round trip",
			msg:    &Event_AutoPause{AutoPause: &EventAutoPause{}},
			typ:    EventTypeAutoPause,
		},
		{
			name:   "auto begin unstaking",
			detail: "an empty payload survives the round trip",
			msg:    &Event_AutoBeginUnstaking{AutoBeginUnstaking: &EventAutoBeginUnstaking{}},
			typ:    EventTypeAutoBeginUnstaking,
		},
		{
			name:   "finish unstaking",
			detail: "an empty payload survives the round trip",
			msg:    &Event_FinishUnstaking{FinishUnstaking: &EventFinishUnstaking{}},
			typ:    EventTypeFinishUnstaking,
		},
		{
			name:   "dex swap",
			detail: "the dex swap payload survives the round trip",
			msg:    &Event_DexSwap{DexSwap: &EventDexSwap{SoldAmount: 1, BoughtAmount: 2, LocalOrigin: true, Success: true, OrderId: orderID}},
			typ:    EventTypeDexSwap,
		},
		{
			name:   "dex liquidity deposit",
			detail: "the liquidity deposit payload survives the round trip",
			msg:    &Event_DexLiquidityDeposit{DexLiquidityDeposit: &EventDexLiquidityDeposit{Amount: 1, LocalOrigin: true, OrderId: orderID, Points: 2}},
			typ:    EventTypeDexLiquidityDeposit,
		},
		{
			name:   "dex liquidity withdrawal",
			detail: "the liquidity withdrawal payload survives the round trip",
			msg:    &Event_DexLiquidityWithdrawal{DexLiquidityWithdrawal: &EventDexLiquidityWithdrawal{LocalAmount: 1, RemoteAmount: 2, OrderId: orderID, PointsBurned: 3}},
			typ:    EventTypeDexLiquidityWithdraw,
		},
		{
			name:   "order book swap",
			detail: "the order book swap payload survives the round trip",
			msg:    &Event_OrderBookSwap{OrderBookSwap: &EventOrderBookSwap{SoldAmount: 1, BoughtAmount: 2, OrderId: orderID, Data: []byte("data")}},
			typ:    EventTypeOrderBookSwap,
		},
		{
			name:   "order book lock",
			detail: "the order book lock payload survives the round trip",
			msg:    &Event_OrderBookLock{OrderBookLock: &EventOrderBookLock{OrderId: orderID, BuyerReceiveAddress: []byte("receive"), BuyerSendAddress: []byte("send"), BuyerChainDeadline: 10}},
			typ:    EventTypeOrderBookLock,
		},
		{
			name:   "order book reset",
			detail: "the order book reset payload survives the round trip",
			msg:    &Event_OrderBookReset{OrderBookReset: &EventOrderBookReset{OrderId: orderID}},
			typ:    EventTypeOrderBookReset,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			expected := &Event{
				EventType:   string(test.typ),
				Msg:         test.msg,
				Height:      1,
				Reference:   EventStageBeginBlock,
				ChainId:     2,
				BlockHeight: 3,
				BlockHash:   []byte("block-hash"),
				Address:     []byte("address"),
			}
			// marshal the event to json
			jsonBytes, err := json.Marshal(expected)
			require.NoError(t, err)
			// unmarshal the json back into an event
			got := new(Event)
			require.NoError(t, json.Unmarshal(jsonBytes, got))
			require.EqualExportedValues(t, expected, got)
		})
	}
}

func TestEventJSONCustomMsg(t *testing.T) {
	// a custom (plugin) payload that isn't resolvable falls back to the raw type url and bytes
	expected := &Event{
		EventType: "custom",
		Msg: &Event_Custom{Custom: &EventCustom{Msg: &anypb.Any{
			TypeUrl: "type.googleapis.com/does.Not.Exist",
			Value:   []byte("raw-value"),
		}}},
	}
	jsonBytes, err := json.Marshal(expected)
	require.NoError(t, err)
	require.Contains(t, string(jsonBytes), "msgTypeUrl")
	got := new(Event)
	require.NoError(t, json.Unmarshal(jsonBytes, got))
	require.EqualExportedValues(t, expected, got)
}

func TestEventJSONResolvableCustomMsg(t *testing.T) {
	// a custom payload with a resolvable type url is marshalled as the payload's own json
	a, err := NewAny(&Signature{PublicKey: []byte("public-key"), Signature: []byte("signature")})
	require.Nil(t, err)
	event := &Event{EventType: "custom", Msg: &Event_Custom{Custom: &EventCustom{Msg: a}}}
	jsonBytes, e := json.Marshal(event)
	require.NoError(t, e)
	// the raw type url fallback isn't used
	require.NotContains(t, string(jsonBytes), "msgTypeUrl")
	require.Contains(t, string(jsonBytes), "publicKey")
}

func TestEventJSONCustomMsgFromProtoJSON(t *testing.T) {
	// a 'msg' holding a proto 'any' json object is read back into a custom event
	a, err := NewAny(&Signature{PublicKey: []byte("public-key"), Signature: []byte("signature")})
	require.Nil(t, err)
	anyJSON, e := MarshalAnyProtoJSON(a)
	require.NoError(t, e)
	got := new(Event)
	require.NoError(t, got.UnmarshalJSON([]byte(fmt.Sprintf(`{"eventType":"custom","msg":%s}`, anyJSON))))
	custom, ok := got.Msg.(*Event_Custom)
	require.True(t, ok)
	require.Equal(t, a.TypeUrl, custom.Custom.Msg.TypeUrl)
	require.Equal(t, a.Value, custom.Custom.Msg.Value)
	// a 'msg' that is neither a known event payload nor a proto 'any' is rejected
	require.Error(t, new(Event).UnmarshalJSON([]byte(`{"eventType":"custom","msg":{"foo":"bar"}}`)))
}

func TestEventJSONNil(t *testing.T) {
	// nil receivers marshal to json null
	for _, marshaller := range []json.Marshaler{
		(*Event)(nil),
		(*EventOrderBookSwap)(nil),
		(*EventOrderBookLock)(nil),
		(*EventOrderBookReset)(nil),
	} {
		got, err := marshaller.MarshalJSON()
		require.NoError(t, err)
		require.Equal(t, "null", string(got))
	}
}

func TestEventJSONMalformed(t *testing.T) {
	// malformed json is rejected by each custom unmarshaler
	malformed := []byte(`not-json`)
	require.Error(t, new(Event).UnmarshalJSON(malformed))
	require.Error(t, new(EventOrderBookSwap).UnmarshalJSON(malformed))
	require.Error(t, new(EventOrderBookLock).UnmarshalJSON(malformed))
	require.Error(t, new(EventOrderBookReset).UnmarshalJSON(malformed))
	require.Error(t, new(EventDexSwap).UnmarshalJSON(malformed))
	require.Error(t, new(EventDexLiquidityDeposit).UnmarshalJSON(malformed))
	require.Error(t, new(EventDexLiquidityWithdrawal).UnmarshalJSON(malformed))
	// a payload that doesn't match the event type is rejected
	require.Error(t, new(Event).UnmarshalJSON([]byte(`{"eventType":"reward","msg":{"amount":"not-a-number"}}`)))
}

func TestEventsNew(t *testing.T) {
	// New() returns an empty pageable of the same type
	events := &Events{{EventType: "test"}}
	require.Equal(t, &Events{}, events.New())
}
