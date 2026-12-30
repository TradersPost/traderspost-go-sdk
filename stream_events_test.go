package traderspost

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/coder/websocket"
)

const (
	tradeFrame = `{"type":"trade","ts":"2026-01-02T15:04:05.482Z","subscriptions":["s1"],"stream":"trades","event":"submitted",` +
		`"event_id":"01948a2e-7c31-7d5a-9b64-2f1e8c0a9d37","account_id":"0b9f3c1e-2a54-4c6d-8f10-7a3e5d9c4b21",` +
		`"occurred_at":"2026-01-02T15:04:05Z","data":{"id":"8c2f1f4e-6a1d-4b7a-9a43-0f6b9d2c7e15",` +
		`"subscription_id":"5d1a7c93-0b8e-4a26-b7f4-6e3c9d02a148","strategy_id":"2e7b4a90-1c35-4f82-9d6a-b08c5e13f7a2","status":"submitted"}}`
	signalFrame = `{"type":"signal","ts":"2026-01-02T15:04:05.482Z","subscriptions":["s1"],"stream":"signals","event":"created",` +
		`"event_id":"01948a2e-7c31-7d5a-9b64-2f1e8c0a9d38","account_id":"0b9f3c1e-2a54-4c6d-8f10-7a3e5d9c4b21",` +
		`"occurred_at":"2026-01-02T15:04:05Z","data":{"id":"a","webhook_id":"b"}}`
	newKindFrame = `{"ts":"2026-01-02T15:04:05.482Z","type":"strategy","subscriptions":["s1"],"stream":"strategies","event":"paused",` +
		`"event_id":"e3","account_id":"acc","occurred_at":"2026-01-02T15:04:05Z","data":{"id":"a","something_new":true}}`
)

func TestAppEventFramesDecodeIntoOneTypedMessageWhateverTheirKind(t *testing.T) {
	cases := []struct {
		frame, kind, stream, event, key string
	}{
		{tradeFrame, "trade", "trades", "submitted", "strategy_id"},
		{signalFrame, "signal", "signals", "created", "webhook_id"},
		{newKindFrame, "strategy", "strategies", "paused", "something_new"},
	}
	for _, c := range cases {
		m, ok := decodeStreamMessage([]byte(c.frame)).(*AppEventMessage)
		if !ok {
			t.Fatalf("%s is not an app event", c.kind)
		}
		if m.StreamType() != c.kind || m.Stream != StreamChannel(c.stream) || m.Event != c.event || m.EventID == "" || m.AccountID == "" ||
			m.OccurredAt.IsZero() || m.Ts.IsZero() || !slices.Equal(m.Subscriptions, []string{"s1"}) || m.Data[c.key] == nil || string(m.Raw()) != c.frame {
			t.Errorf("%s: decoded as %+v", c.kind, m)
		}
	}
}

func TestAFrameWithoutTheShapeOfAnAppEventStaysUnknown(t *testing.T) {
	var fields map[string]any
	if err := json.Unmarshal([]byte(newKindFrame), &fields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"event_id", "stream", "event", "account_id", "occurred_at", "data"} {
		broken := map[string]any{}
		for name, value := range fields {
			if name != key {
				broken[name] = value
			}
		}
		frame, _ := json.Marshal(broken)
		if _, ok := decodeStreamMessage(frame).(*UnknownMessage); !ok {
			t.Errorf("a frame without %s is not unknown", key)
		}
	}
}

func TestTheAppEventSubscriptionNamesItsChannelsAndNoAccounts(t *testing.T) {
	cases := []struct {
		subscription StreamSubscription
		channels     []StreamChannel
	}{
		{AppEventSubscription(), []StreamChannel{StreamChannelSignals, StreamChannelTrades}},
		{AppEventSubscription(StreamChannelTrades, "strategies"), []StreamChannel{StreamChannelTrades, "strategies"}},
	}
	for _, c := range cases {
		want := map[string]any{"op": "subscribe", "id": "s1", "channels": c.channels}
		if got := c.subscription.command("s1"); !reflect.DeepEqual(got, want) {
			t.Errorf("command is %v, want %v", got, want)
		}
	}
}

type eventSessions struct{ session *StreamingSession }

func (e eventSessions) Open(context.Context, *CreateStreamingSessionInput, ...CallOption) (*StreamingSession, error) {
	return e.session, nil
}

func TestAnEventsStreamConnectsWithTheEventsEndpointAndYieldsTheEvent(t *testing.T) {
	var dialed, bearer string
	sessions := eventSessions{&StreamingSession{Subprotocol: "traderspost.v1", Endpoints: StreamingEndpoints{
		Market: &StreamingEndpoint{Url: "wss://gateway.test/stream/market", Ticket: "m1"},
		Events: &StreamingEndpoint{Url: "wss://gateway.test/stream/events", Ticket: "e1"},
	}}}
	dialer := WithStreamDialer(func(_ context.Context, url string, options *websocket.DialOptions) (StreamConn, *http.Response, error) {
		dialed, bearer = url, options.HTTPHeader.Get("Authorization")
		var event map[string]any
		_ = json.Unmarshal([]byte(tradeFrame), &event)
		return &scriptedConn{frames: []map[string]any{helloFrame(), event}}, nil, nil
	})
	stream := NewStream(sessions, EventsStream, append(newQuiet(), dialer, WithStreamSubscription(AppEventSubscription()))...)

	seen, err := collect(t, stream, isType("trade"))

	if err != nil || dialed != "wss://gateway.test/stream/events" || bearer != "Bearer e1" {
		t.Fatalf("dialed %q with %q, error %v", dialed, bearer, err)
	}
	if m, ok := seen[len(seen)-1].(*AppEventMessage); !ok || m.Data["status"] != "submitted" {
		t.Fatalf("got %#v", seen[len(seen)-1])
	}
}
