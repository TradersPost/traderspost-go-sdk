package traderspost

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	envelopeStart = `{"type":"%","ts":"2026-01-02T15:04:06Z","subscriptions":["s1","s2"],`
	brokerContext = `"context":{"connection_account_id":"acc-1","mode":"live","broker_slug":"topstep","platform_broker_slug":"projectx"}`
	statusData    = `"data":{"status":{"state":"reconnecting","reason":"upstream","since":"2026-01-02T15:04:05Z"}}}`
)

var brokerOfTests = StreamContext{ConnectionAccountID: "acc-1", Mode: TradingModeLive, BrokerSlug: "topstep", PlatformBrokerSlug: "projectx"}

func frameOf(kind, rest string) []byte {
	return []byte(strings.Replace(envelopeStart, "%", kind, 1) + rest)
}

// envelopeOf is the envelope of a message by the names of its fields, a pointer as what it points to and nil for none.
func envelopeOf(message StreamMessage) map[string]any {
	envelope := map[string]any{}
	value := reflect.ValueOf(message).Elem()
	for _, name := range []string{"Ts", "Subscriptions", "Context", "Channel", "Event", "OccurredAt"} {
		field := value.FieldByName(name)
		if field.Kind() != reflect.Pointer {
			envelope[name] = field.Interface()
		} else if !field.IsNil() {
			envelope[name] = field.Elem().Interface()
		} else {
			envelope[name] = nil
		}
	}
	return envelope
}

func TestTheEnvelopeIsReadOfEveryKindOfEvent(t *testing.T) {
	ts, at := time.Date(2026, 1, 2, 15, 4, 6, 0, time.UTC), time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)
	const bar = `{"bar":{"symbol":"AAPL","time":"2026-01-02T15:04:00Z"}}`
	for _, c := range []struct {
		kind, channel, event, data string
		message                    StreamMessage
	}{
		{"quote", "quotes", "", `{"quote":{"symbol":"AAPL"}}`, &QuoteMessage{}},
		{"bar", "bars", "", bar, &BarMessage{}},
		{"order", "orders", "created", `{"order":{"symbol":"AAPL"},"fill":null}`, &OrderMessage{}},
		{"position", "positions", "", `{"position":{"symbol":"AAPL"}}`, &PositionMessage{}},
		{"snapshot", "orders", "", `{"orders":[]}`, &SnapshotMessage{}},
		{"status", "orders", "", `{"status":{"state":"open","reason":null,"since":"2026-01-02T15:04:05Z"}}`, &StatusMessage{}},
		{"signal", "signals", "created", `{"signal":{"id":"a","webhook_id":"b"}}`, &AppEventMessage{}},
		{"from.the.future", "news", "", `{"news":{"id":"n1"}}`, &UnknownMessage{}},
	} {
		for occurred, want := range map[string]any{`null`: nil, `"2026-01-02T15:04:05Z"`: at} {
			event, wantEvent := `null`, any(nil)
			if c.event != "" {
				event, wantEvent = `"`+c.event+`"`, c.event
			}
			tail := `,"channel":"` + c.channel + `","event":` + event + `,"occurred_at":` + occurred + `,"data":` + c.data
			if c.kind == "signal" {
				tail = strings.Replace(tail, `,"data"`, `,"event_id":"e1","data"`, 1)
			}
			context, wantContext := brokerContext, brokerOfTests
			if c.kind == "signal" {
				context, wantContext = `"context":{"account_id":"user-1"}`, StreamContext{AccountID: "user-1"}
			}
			message := decodeStreamMessage(frameOf(c.kind, context+tail+`}`))
			if reflect.TypeOf(message) != reflect.TypeOf(c.message) || message.StreamType() != c.kind {
				t.Errorf("%s was read as %T", c.kind, message)
				continue
			}
			got := envelopeOf(message)
			if event, ok := got["Event"].(OrderEvent); ok {
				got["Event"] = string(event)
			}
			expected := map[string]any{"Ts": ts, "Subscriptions": []string{"s1", "s2"}, "Context": wantContext, "Channel": StreamChannel(c.channel), "Event": wantEvent, "OccurredAt": want}
			if !reflect.DeepEqual(got, expected) {
				t.Errorf("%s: read as %v, want %v", c.kind, got, expected)
			}
		}
	}
}

func TestAStatusSaysWhoseHealthItIsInItsContext(t *testing.T) {
	for _, c := range []struct {
		context, channel string
		want             StreamContext
	}{
		{brokerContext, "orders", brokerOfTests},
		{`"context":{"source":"massive"}`, "quotes", StreamContext{Source: "massive"}},
		{`"context":{"account_id":"user-1"}`, "signals", StreamContext{AccountID: "user-1"}},
	} {
		message, ok := decodeStreamMessage(frameOf("status", c.context+`,"channel":"`+c.channel+`","event":null,"occurred_at":"2026-01-02T15:04:05Z",`+statusData)).(*StatusMessage)
		if !ok {
			t.Fatalf("%s: not a status", c.context)
		}
		status := message.Data.Status
		if message.Context != c.want || message.Channel != StreamChannel(c.channel) || status.State != StreamStateReconnecting || status.Reason == nil || *status.Reason != "upstream" ||
			message.OccurredAt == nil || !message.OccurredAt.Equal(status.Since) {
			t.Errorf("%s: read as %+v", c.context, message)
		}
	}
	open := decodeStreamMessage(frameOf("status", brokerContext+`,"channel":"orders","data":{"status":{"state":"open","reason":null,"since":"2026-01-02T15:04:05Z"}}}`)).(*StatusMessage)
	if open.Data.Status.State != StreamStateOpen || open.Data.Status.Reason != nil {
		t.Errorf("an open status has no reason: %+v", open)
	}
}

func TestAMessageOfAnUnknownTypeKeepsWhatCanBeRead(t *testing.T) {
	event := decodeStreamMessage(frameOf("news", brokerContext+`,"channel":"news","event":"published","occurred_at":null,"data":{"news":{"id":"n1"}}}`)).(*UnknownMessage)
	if string(event.Data) != `{"news":{"id":"n1"}}` || *event.Event != "published" || *event.Channel != "news" {
		t.Errorf("read as %+v", event)
	}
	partly := decodeStreamMessage([]byte(`{"type":"news","ts":7,"subscriptions":["s1"],"context":"x","channel":"news","event":{},"data":null}`)).(*UnknownMessage)
	if !partly.Ts.IsZero() || partly.Context != nil || partly.Event != nil || partly.Data != nil || *partly.Channel != "news" || !reflect.DeepEqual(partly.Subscriptions, []string{"s1"}) {
		t.Errorf("read as %+v", partly)
	}
	other := decodeStreamMessage([]byte(`{"type":"notice","text":"hi"}`)).(*UnknownMessage)
	if other.Subscriptions != nil || other.Context != nil || other.Channel != nil || other.Event != nil || other.OccurredAt != nil || other.Data != nil {
		t.Errorf("a message that is no event has no envelope: %+v", other)
	}
}

func TestUnknownValuesAndFieldsNeverMakeAKnownEventUnknown(t *testing.T) {
	const context = `"added":{"a":1},"context":{"connection_account_id":"acc-1","mode":"live","broker_slug":"b","platform_broker_slug":"b","added":[1]}`

	order, ok := decodeStreamMessage(frameOf("order", context+`,"channel":"new_channel","event":"new_event","occurred_at":null,"seq":1,`+
		`"data":{"added":1,"order":{"id":"o1","symbol":"AAPL","status":"new_status","added":{}},"fill":{"quantity":"1","price":"2","added":1}}}`)).(*OrderMessage)
	if !ok || order.Event != "new_event" || order.Channel != "new_channel" || order.Data.Order.Status != "new_status" || order.Data.Fill.Price != "2" || order.Context.ConnectionAccountID != "acc-1" {
		t.Errorf("order: %+v", order)
	}
	status, ok := decodeStreamMessage(frameOf("status", context+`,"channel":"new_channel","event":"new_event","occurred_at":null,`+
		`"data":{"added":1,"status":{"state":"new_state","reason":"new_reason","since":"2026-01-02T15:04:05Z","added":1}}}`)).(*StatusMessage)
	if !ok || status.Data.Status.State != "new_state" || *status.Data.Status.Reason != "new_reason" || *status.Event != "new_event" || status.Channel != "new_channel" {
		t.Errorf("status: %+v", status)
	}
	snapshot, ok := decodeStreamMessage(frameOf("snapshot", context+`,"channel":"new_channel","event":null,"occurred_at":null,"seq":1,"reason":"new_reason","data":{"added":[1]}}`)).(*SnapshotMessage)
	if !ok || snapshot.Reason != "new_reason" || snapshot.Channel != "new_channel" {
		t.Errorf("snapshot: %+v", snapshot)
	}
	trade, ok := decodeStreamMessage(frameOf("trade", `"context":{"account_id":"u"},"channel":"trades","event":"new_event","event_id":"e1","occurred_at":null,`+
		`"data":{"added":1,"trade":{"id":"t1","status":"new_status","added":1}}}`)).(*AppEventMessage)
	if !ok || trade.Event != "new_event" || trade.Data.Trade.Status != "new_status" {
		t.Errorf("trade: %+v", trade)
	}
}

func TestAnAccessChangeIsAboutTheWholeConnection(t *testing.T) {
	message, ok := decodeStreamMessage([]byte(`{"type":"access.changed","ts":"2026-01-02T15:04:06Z","subscriptions":[],"context":null,"channel":null,"event":null,"occurred_at":null,` +
		`"data":{"access":{"added":[],"removed":[{"connection_account_id":"acc-1","mode":"live","reason":"access_removed"}],"grant_version":7}}}`)).(*AccessChangedMessage)
	if !ok || message.Subscriptions == nil || len(message.Subscriptions) != 0 || message.Context != nil || message.Channel != nil || message.Event != nil || message.OccurredAt != nil ||
		len(message.Data.Access.Added) != 0 || len(message.Data.Access.Removed) != 1 || message.Data.Access.GrantVersion != 7 {
		t.Fatalf("read as %+v", message)
	}
}
