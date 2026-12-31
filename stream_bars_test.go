package traderspost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func barFrame(timeframe, at, closePrice string, closed bool) map[string]any {
	return map[string]any{"type": "bar", "ts": "2026-01-02T15:04:06Z", "subscriptions": []string{"sub_1"}, "context": map[string]any{"source": "massive"}, "channel": "bars", "event": nil, "occurred_at": nil,
		"data": map[string]any{"bar": map[string]any{"symbol": "AAPL", "timeframe": timeframe, "session": "regular", "time": "2026-01-02T" + at + ":00Z",
			"open": "189.10", "high": "189.40", "low": "189.00", "close": closePrice, "volume": nil, "closed": closed}}}
}

func barOf(t *testing.T, frame map[string]any) *BarMessage {
	t.Helper()
	encoded, _ := json.Marshal(frame)
	bar, ok := decodeStreamMessage(encoded).(*BarMessage)
	if !ok {
		t.Fatalf("not read as a bar: %s", encoded)
	}
	return bar
}

func TestBarsAreSubscribedToWithTheirTimeframeAndSessionAgainAfterAReconnect(t *testing.T) {
	ops := make(chan map[string]any, 16)
	g := newGateway(t, func(n int, conn *websocket.Conn, ctx context.Context) {
		hello(ctx, conn, time.Hour)
		if n == 1 {
			go readOps(ctx, conn, ops)
			ops <- <-ops
			conn.Close(websocket.StatusGoingAway, "restart")
			return
		}
		readOps(ctx, conn, ops)
	})
	subscription := BarSubscription(BarTimeframe1m, "AAPL")
	subscription.Session = BarSessionChoiceExtended
	stream := NewStream(&fakeSessions{url: wsURL(g)}, MarketStream, append(newQuiet(), noJitter, WithStreamSubscription(subscription))...)
	hellos := 0
	if _, err := collect(t, stream, func(m StreamMessage) bool {
		if m.StreamType() == "hello" {
			hellos++
		}
		return m.StreamType() == "subscribed" && hellos == 2
	}); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"op": "subscribe", "id": "s1", "channels": []any{"bars"}, "symbols": []any{"AAPL"}, "timeframe": "1m", "session": "extended"}
	for range 2 {
		if command := <-ops; !reflect.DeepEqual(command, want) {
			t.Fatalf("got %v, want %v", command, want)
		}
	}
}

func TestOnlyABarsSubscriptionSendsATimeframe(t *testing.T) {
	subscription := QuoteSubscription("AAPL")
	subscription.Timeframe, subscription.Session = BarTimeframe1m, BarSessionChoiceRegular
	if command := subscription.command("s1"); command["timeframe"] != nil || command["session"] != nil {
		t.Fatalf("unexpected command %v", command)
	}
	subscription.Channels = append(subscription.Channels, StreamChannelBars)
	if command := subscription.command("s1"); command["timeframe"] != BarTimeframe1m || command["session"] != BarSessionChoiceRegular {
		t.Fatalf("unexpected command %v", command)
	}
}

func TestABarsSubscriptionNeedsSymbolsAndATimeframe(t *testing.T) {
	sessions := &fakeSessions{url: "ws://127.0.0.1:1"}
	for want, subscription := range map[string]StreamSubscription{"symbols": BarSubscription(BarTimeframe1m), "timeframe": BarSubscription("", "AAPL")} {
		stream := NewStream(sessions, MarketStream, append(newQuiet(), WithStreamSubscription(subscription))...)
		_, err := collect(t, stream, func(StreamMessage) bool { return false })
		if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), "a bars subscription needs") || !strings.Contains(err.Error(), want) {
			t.Fatalf("want the missing %s refused, got %v", want, err)
		}
		if id := NewStream(sessions, MarketStream).Subscribe(subscription); id != "" {
			t.Fatalf("want nothing added without %s, got %q", want, id)
		}
	}
	if sessions.opens.Load() != 0 {
		t.Fatal("no session may be asked for")
	}
}

func TestABarIsTheRestBarWithItsSeries(t *testing.T) {
	frame := barFrame("7m", "15:04", "189.20", false)
	bar := barOf(t, frame)
	want := StreamBar{Bar: Bar{Time: time.Date(2026, 1, 2, 15, 4, 0, 0, time.UTC), Open: "189.10", High: "189.40", Low: "189.00", Close: "189.20"},
		Symbol: "AAPL", Timeframe: "7m", Session: "regular"}
	if !reflect.DeepEqual(bar.Data.Bar, want) || bar.Context != (StreamContext{Source: "massive"}) || bar.Channel != StreamChannelBars || bar.Event != nil || bar.OccurredAt != nil || bar.Ts.IsZero() {
		t.Fatalf("got %+v, want %+v", bar, want)
	}

	encoded, err := json.Marshal(bar.Data)
	var written map[string]any
	if err != nil || json.Unmarshal(encoded, &written) != nil || !reflect.DeepEqual(written, frame["data"]) {
		t.Fatalf("written as %s (%v)", encoded, err)
	}

	notABar, _ := json.Marshal(map[string]any{"type": "bar", "ts": "2026-01-02T15:04:06Z", "data": map[string]any{"bar": map[string]any{"symbol": "AAPL"}}})
	if _, ok := decodeStreamMessage(notABar).(*UnknownMessage); !ok {
		t.Fatal("a payload that is no bar must be unknown")
	}
}

func TestAFullQueueDropsOnlyAFormingBarWithANewerState(t *testing.T) {
	full, cancel := context.WithCancel(context.Background())
	cancel() // a push that would wait for room answers false
	filled := func(frames ...map[string]any) *streamQueue {
		queue := newStreamQueue(len(frames))
		for _, frame := range frames {
			queue.push(full, barOf(t, frame))
		}
		return queue
	}
	held := func(queue *streamQueue) (closes []string) {
		for _, item := range queue.items {
			closes = append(closes, item.(*BarMessage).Data.Bar.Close)
		}
		return closes
	}
	otherSubscription := barFrame("1m", "15:04", "new", false)
	otherSubscription["subscriptions"] = []string{"sub_2"}
	otherSource := barFrame("1m", "15:04", "new", false)
	otherSource["context"] = map[string]any{"source": "traderspost"}

	for name, test := range map[string]struct {
		queue *streamQueue
		next  map[string]any
		want  []string // nil when the push must wait
	}{
		"replaced by the new message": {filled(barFrame("1m", "15:04", "1", false), barFrame("1m", "15:05", "2", false)), barFrame("1m", "15:04", "3", true), []string{"2", "3"}},
		"replaced by a queued state":  {filled(barFrame("1m", "15:04", "1", false), barFrame("1m", "15:04", "2", false)), barFrame("1m", "15:05", "3", false), []string{"2", "3"}},
		"a closed bar stays":          {filled(barFrame("1m", "15:04", "1", true)), barFrame("1m", "15:04", "2", true), nil},
		"another time":                {filled(barFrame("1m", "15:04", "1", false)), barFrame("1m", "15:05", "2", false), nil},
		"another timeframe":           {filled(barFrame("1m", "15:04", "1", false)), barFrame("5m", "15:04", "2", false), nil},
		"another subscription":        {filled(barFrame("1m", "15:04", "1", false)), otherSubscription, nil},
		"another source":              {filled(barFrame("1m", "15:04", "1", false)), otherSource, nil},
	} {
		before := held(test.queue)
		pushed := test.queue.push(full, barOf(t, test.next))
		want := test.want
		if want == nil {
			want = before
		}
		if got := held(test.queue); pushed != (test.want != nil) || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: pushed %v, holds %v, want %v", name, pushed, got, fmt.Sprint(want))
		}
	}
}
