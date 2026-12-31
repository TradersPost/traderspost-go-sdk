package traderspost

import (
	"bytes"
	"encoding/json"
	"strconv"
	"time"
)

// StreamMessage is what a Stream delivers: one of the *Message types below. Switch on the type:
//
//	switch m := message.(type) {
//	case *traderspost.QuoteMessage:
//		fmt.Println(m.Data.Quote.Symbol, m.Data.Quote.Last)
//	case *traderspost.UnknownMessage:
//		// a message type of a later version of the API: m.Data is what it is about, m.Raw() its whole JSON
//	}
type StreamMessage interface {
	// StreamType is the `type` of the message on the wire (`quote`, `order`, ...).
	StreamType() string
	// Raw is the JSON of the message exactly as the gateway sent it (nil for the messages the client makes itself).
	Raw() json.RawMessage
}

type streamBase struct {
	Type string    `json:"type"`
	Ts   time.Time `json:"ts"`
	raw  json.RawMessage
}

func (b *streamBase) StreamType() string   { return b.Type }
func (b *streamBase) Raw() json.RawMessage { return b.raw }
func (b *streamBase) setRaw(r []byte)      { b.raw = append(json.RawMessage(nil), r...) }

type rawSetter interface{ setRaw([]byte) }

// StreamState is the state of what a StatusMessage is about (`connecting`, `open`, `reconnecting` or `closed`): a value of a later version
// of the API is kept as it is.
type StreamState string

// The states this version knows.
const (
	StreamStateConnecting   StreamState = "connecting"
	StreamStateOpen         StreamState = "open"
	StreamStateReconnecting StreamState = "reconnecting"
	StreamStateClosed       StreamState = "closed"
)

// SnapshotReason is why a snapshot was sent (`subscribe`, `upstream_reconnected`, `client_requested`, `access_changed`): a value of a
// later version of the API is kept as it is.
type SnapshotReason string

// The reasons this version knows.
const (
	SnapshotSubscribe           SnapshotReason = "subscribe"
	SnapshotUpstreamReconnected SnapshotReason = "upstream_reconnected"
	SnapshotClientRequested     SnapshotReason = "client_requested"
	SnapshotAccessChanged       SnapshotReason = "access_changed"
)

// StreamContext says whose a message is, and only the fields of that one are set: a broker account (ConnectionAccountID, Mode, BrokerSlug
// and PlatformBrokerSlug), a TradersPost market data source (Source) or your TradersPost account (AccountID).
type StreamContext struct {
	ConnectionAccountID string      `json:"connection_account_id,omitempty"`
	Mode                TradingMode `json:"mode,omitempty"`
	BrokerSlug          string      `json:"broker_slug,omitempty"`
	PlatformBrokerSlug  string      `json:"platform_broker_slug,omitempty"`
	Source              string      `json:"source,omitempty"`
	AccountID           string      `json:"account_id,omitempty"`
}

// StreamAccount is one account of a hello, in the form the gateway lists it. Channels is what it carries: a TradersPost Paper account
// has `quotes` only, a broker account that streams has `orders` and `positions` too.
type StreamAccount struct {
	ConnectionAccountID string          `json:"connection_account_id"`
	Mode                TradingMode     `json:"mode"`
	BrokerSlug          string          `json:"broker_slug"`
	PlatformBrokerSlug  string          `json:"platform_broker_slug"`
	Channels            []StreamChannel `json:"channels"`
}

// StreamHelloSource is one market data source of a hello: its id (`massive`, `traderspost`) and the channels you may take from it
// (`quotes`, `bars`). It is a named feed, not an account: name its Source in StreamSubscription.Sources.
type StreamHelloSource struct {
	Source   string          `json:"source"`
	Channels []StreamChannel `json:"channels"`
}

// HelloMessage is the first message of every connection. The client subscribes after it.
type HelloMessage struct {
	streamBase
	SessionID           string          `json:"session_id"`
	ExpiresAt           time.Time       `json:"expires_at"`
	HeartbeatIntervalMs int             `json:"heartbeat_interval_ms"`
	Accounts            []StreamAccount `json:"accounts"`
	// Sources are TradersPost's own market data feeds of the market endpoint; empty on the trading endpoint. A token whose accounts
	// carry no orders and positions (a Paper account alone, or none) has the market endpoint only.
	Sources []StreamHelloSource `json:"sources"`
}

// SubscribedMessage answers a subscription: its SubscriptionID and what the gateway could not subscribe.
type SubscribedMessage struct {
	streamBase
	ID             string            `json:"id"`
	SubscriptionID string            `json:"subscription_id"`
	Channels       []StreamChannel   `json:"channels"`
	Accounts       []json.RawMessage `json:"accounts"`
	// Sources are the market data sources the subscription named, each with a `state` of `active` or `unavailable`.
	Sources         []json.RawMessage `json:"sources"`
	RejectedSymbols json.RawMessage   `json:"rejected_symbols"`
	MinIntervalMs   *int              `json:"min_interval_ms"`
}

// AckMessage is the answer to an `unsubscribe` or a `modify`.
type AckMessage struct {
	streamBase
	ID             string `json:"id"`
	SubscriptionID string `json:"subscription_id"`
}

// ReauthorizedMessage says the session was renewed (the client does it by itself).
type ReauthorizedMessage struct {
	streamBase
	ExpiresAt time.Time `json:"expires_at"`
}

// PongMessage answers the client's ping.
type PongMessage struct {
	streamBase
	ID string `json:"id"`
}

// QuoteData is what a quote message is about.
type QuoteData struct {
	Quote Quote `json:"quote"`
}

// QuoteMessage is the latest quote of a symbol. Decimals are strings. Event is nil: a quote names none. OccurredAt is when the source made
// the quote, nil when it does not say.
type QuoteMessage struct {
	streamBase
	Subscriptions []string      `json:"subscriptions"`
	Context       StreamContext `json:"context"`
	Channel       StreamChannel `json:"channel"`
	Event         *string       `json:"event"`
	OccurredAt    *time.Time    `json:"occurred_at"`
	Data          QuoteData     `json:"data"`
}

// StreamBar is a bar of the stream: the Bar that client.Bars.List answers, with the series it belongs to and whether it is over.
type StreamBar struct {
	Bar
	Symbol    string       `json:"symbol"`
	Timeframe BarTimeframe `json:"timeframe"`
	// Session is the hours the series covers: `regular` or `extended` for stocks, `continuous` for every other market.
	Session string `json:"session"`
	// Closed is false while the bar is forming.
	Closed bool `json:"closed"`
}

// MarshalJSON writes every field: without it, the method of Bar would write only its own.
func (b StreamBar) MarshalJSON() ([]byte, error) {
	type bar Bar
	return json.Marshal(struct {
		bar
		Symbol    string       `json:"symbol"`
		Timeframe BarTimeframe `json:"timeframe"`
		Session   string       `json:"session"`
		Closed    bool         `json:"closed"`
	}{bar(b.Bar), b.Symbol, b.Timeframe, b.Session, b.Closed})
}

// BarData is what a bar message is about.
type BarData struct {
	Bar StreamBar `json:"bar"`
}

// BarMessage is a candlestick bar, forming or closed. It is the whole bar: replace the one you hold with the same Data.Bar.Time. A closed bar
// can be sent again, corrected. Bars missed while disconnected are not sent again: read them with client.Bars after a ConnectedMessage
// whose Reconnected is true. Event is nil: a bar names none. OccurredAt is nil when the source gives no time.
type BarMessage struct {
	streamBase
	Subscriptions []string      `json:"subscriptions"`
	Context       StreamContext `json:"context"`
	Channel       StreamChannel `json:"channel"`
	Event         *string       `json:"event"`
	OccurredAt    *time.Time    `json:"occurred_at"`
	Data          BarData       `json:"data"`
}

// OrderEvent is what happened to an order (`created`, `updated`, `partially_filled`, `filled`, `canceled`, `rejected`, `expired`,
// `replaced`): a value of a later version of the API is kept as it is.
type OrderEvent string

// The events this version knows.
const (
	OrderEventCreated         OrderEvent = "created"
	OrderEventUpdated         OrderEvent = "updated"
	OrderEventPartiallyFilled OrderEvent = "partially_filled"
	OrderEventFilled          OrderEvent = "filled"
	OrderEventCanceled        OrderEvent = "canceled"
	OrderEventRejected        OrderEvent = "rejected"
	OrderEventExpired         OrderEvent = "expired"
	OrderEventReplaced        OrderEvent = "replaced"
)

// StreamFill is the fill that caused an order change.
type StreamFill struct {
	// ExecutionID is the broker's id of the execution, when it gives one.
	ExecutionID string `json:"execution_id,omitempty"`
	// Quantity is how much this fill filled.
	Quantity string `json:"quantity"`
	// Price is the price of this fill.
	Price string `json:"price"`
}

// OrderData is what an order message is about: the order after a change, with the fill that caused it.
type OrderData struct {
	// Order is the complete order.
	Order Order `json:"order"`
	// Fill is nil when the change filled nothing.
	Fill *StreamFill `json:"fill"`
}

// PositionChange is a change to one position, as the trading stream sends it: not a full Position. A position that was closed has Closed
// set and a zero Quantity. AverageEntryPrice is nil when the broker does not report it.
type PositionChange struct {
	Symbol            string       `json:"symbol"`
	AssetClass        string       `json:"asset_class,omitempty"`
	Side              PositionSide `json:"side"`
	Quantity          string       `json:"quantity"`
	Closed            bool         `json:"closed"`
	AverageEntryPrice *string      `json:"average_entry_price"`
}

// OrderMessage is the complete order after a change: Event says what happened, Data.Order is the order and Data.Fill the fill that caused a
// (partial) fill. OccurredAt is when the broker says it happened, nil when it does not say.
type OrderMessage struct {
	streamBase
	Subscriptions []string      `json:"subscriptions"`
	Context       StreamContext `json:"context"`
	Channel       StreamChannel `json:"channel"`
	Event         OrderEvent    `json:"event"`
	OccurredAt    *time.Time    `json:"occurred_at"`
	Seq           int64         `json:"seq"`
	Data          OrderData     `json:"data"`
}

// PositionData is what a position message is about.
type PositionData struct {
	Position PositionChange `json:"position"`
}

// PositionMessage is a change to one position (a PositionChange, not a full Position). Event is nil: a position names none. OccurredAt is
// nil when the broker gives no time.
type PositionMessage struct {
	streamBase
	Subscriptions []string      `json:"subscriptions"`
	Context       StreamContext `json:"context"`
	Channel       StreamChannel `json:"channel"`
	Event         *string       `json:"event"`
	OccurredAt    *time.Time    `json:"occurred_at"`
	Seq           int64         `json:"seq"`
	Data          PositionData  `json:"data"`
}

// SnapshotData is the items of a snapshot: Orders on the `orders` channel, Positions (full positions, with their profit and loss) on the
// `positions` channel. The other one is nil.
type SnapshotData struct {
	Orders    []Order    `json:"orders,omitempty"`
	Positions []Position `json:"positions,omitempty"`
}

// SnapshotMessage is the full state of the orders or positions channel of one account (the first message of each, and after a gap): replace
// what you hold with it. A large state is cut into Parts chunks that share one Seq. Event and OccurredAt are nil: a snapshot tells a
// state, not something that happened.
type SnapshotMessage struct {
	streamBase
	Subscriptions []string       `json:"subscriptions"`
	Context       StreamContext  `json:"context"`
	Channel       StreamChannel  `json:"channel"`
	Event         *string        `json:"event"`
	OccurredAt    *time.Time     `json:"occurred_at"`
	Seq           int64          `json:"seq"`
	AsOf          time.Time      `json:"as_of"`
	Reason        SnapshotReason `json:"reason"`
	Part          int            `json:"part"`
	Parts         int            `json:"parts"`
	Data          SnapshotData   `json:"data"`
}

// StreamStatus is the health of what the Context of a StatusMessage names. Reason is why it is not open (`auth_failed`, `upstream`, ...),
// nil while it is open and when none is known. Since is when it took this state.
type StreamStatus struct {
	State  StreamState `json:"state"`
	Reason *string     `json:"reason"`
	Since  time.Time   `json:"since"`
}

// StatusData is what a status message is about.
type StatusData struct {
	Status StreamStatus `json:"status"`
}

// StatusMessage says that what Channel comes from is down, reconnecting or back. Context says whose health it is: a broker account
// (ConnectionAccountID), a TradersPost market data feed (Source), or the app events of your TradersPost account (AccountID, on `signals`,
// `trades` or `analytics`): while those are not `open` none arrive, and they are not replayed. Event is nil: a status names none.
type StatusMessage struct {
	streamBase
	Subscriptions []string      `json:"subscriptions"`
	Context       StreamContext `json:"context"`
	Channel       StreamChannel `json:"channel"`
	Event         *string       `json:"event"`
	OccurredAt    *time.Time    `json:"occurred_at"`
	Data          StatusData    `json:"data"`
}

// StreamAccess is what changed in the accounts the credential may stream. Compare GrantVersion for equality only.
type StreamAccess struct {
	Added        []json.RawMessage `json:"added"`
	Removed      []json.RawMessage `json:"removed"`
	GrantVersion int64             `json:"grant_version"`
}

// AccessData is what an access.changed message is about.
type AccessData struct {
	Access StreamAccess `json:"access"`
}

// AccessChangedMessage says the accounts the credential may stream changed. It is about the whole connection: Subscriptions is empty, and
// Context, Channel, Event and OccurredAt are nil.
type AccessChangedMessage struct {
	streamBase
	Subscriptions []string       `json:"subscriptions"`
	Context       *StreamContext `json:"context"`
	Channel       *StreamChannel `json:"channel"`
	Event         *string        `json:"event"`
	OccurredAt    *time.Time     `json:"occurred_at"`
	Data          AccessData     `json:"data"`
}

// ErrorMessage answers a command the gateway refused; the stream stays open.
type ErrorMessage struct {
	streamBase
	ID      string            `json:"id"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Errors  []json.RawMessage `json:"errors"`
}

// GoodbyeMessage precedes a close by the gateway. The client waits ReconnectAfterMs (with jitter) before it connects again.
type GoodbyeMessage struct {
	streamBase
	Reason           string `json:"reason"`
	ReconnectAfterMs int    `json:"reconnect_after_ms"`
}

// StreamSignal is the signal of a `signal` event: read the rest of it from REST.
type StreamSignal struct {
	ID        string `json:"id"`
	WebhookID string `json:"webhook_id"`
}

// StreamTrade is the trade of a `trade` event: read the rest of it from REST.
type StreamTrade struct {
	ID             string      `json:"id"`
	SubscriptionID string      `json:"subscription_id"`
	StrategyID     string      `json:"strategy_id"`
	Status         TradeStatus `json:"status"`
}

// StreamAnalytics is the account whose saved Analytics results an `analytics` event is about.
type StreamAnalytics struct {
	ID string `json:"id"`
}

// AppEventData is what an app event is about: the one of its type is set, the others are nil. All are nil for a type this version does
// not know: read its object from Raw.
type AppEventData struct {
	Signal    *StreamSignal    `json:"signal,omitempty"`
	Trade     *StreamTrade     `json:"trade,omitempty"`
	Analytics *StreamAnalytics `json:"analytics,omitempty"`
	raw       json.RawMessage
}

// Raw is the JSON of the data exactly as the gateway sent it.
func (d AppEventData) Raw() json.RawMessage { return d.raw }

// UnmarshalJSON reads the members this version knows and keeps the JSON for the others.
func (d *AppEventData) UnmarshalJSON(raw []byte) error {
	type data AppEventData
	var read data
	if err := json.Unmarshal(raw, &read); err != nil {
		return err
	}
	*d = AppEventData(read)
	if !bytes.Equal(raw, []byte("null")) {
		d.raw = bytes.Clone(raw)
	}
	return nil
}

// AppEventMessage is an app event of the TradersPost account, from the events endpoint: a `signal` on `signals` (Event `created`), a
// `trade` on `trades` (`submitted`, `failed`, `rejected`, `ignored`, `replaced`), an `analytics` on `analytics` (`updated`) or a kind added
// later, which arrives the same way (StreamType and Channel name it, Data.Raw holds its object). It belongs to a TradersPost account
// (Context.AccountID), not to a broker connection. OccurredAt is nil when the event gives no time. Missed events are not replayed: read
// them from REST after you connect. EventID is unique, so drop a repeat by it.
type AppEventMessage struct {
	streamBase
	Subscriptions []string      `json:"subscriptions"`
	Context       StreamContext `json:"context"`
	Channel       StreamChannel `json:"channel"`
	Event         string        `json:"event"`
	EventID       string        `json:"event_id"`
	OccurredAt    *time.Time    `json:"occurred_at"`
	Data          AppEventData  `json:"data"`
}

// decodeAppEvent reads a frame of a type no other message has as an app event when it has the shape of one, so that a new kind needs no
// new version of the SDK. It answers nil for any other frame.
func decodeAppEvent(frame []byte) StreamMessage {
	message := &AppEventMessage{}
	if json.Unmarshal(frame, message) != nil || message.EventID == "" || message.Channel == "" || message.Event == "" ||
		message.Context.AccountID == "" || message.Data.raw == nil {
		return nil
	}
	message.setRaw(frame)
	return message
}

// UnknownMessage is a message of a type this version does not know (or one it could not decode): it never ends a stream. When it is an
// event, it has the envelope of every event: StreamType names its kind and Data is the JSON of what it is about. A member the message does
// not have, or that could not be read, is nil (Ts is zero).
type UnknownMessage struct {
	streamBase
	Subscriptions []string        `json:"subscriptions"`
	Context       *StreamContext  `json:"context"`
	Channel       *StreamChannel  `json:"channel"`
	Event         *string         `json:"event"`
	OccurredAt    *time.Time      `json:"occurred_at"`
	Data          json.RawMessage `json:"data"`
}

// readUnknown reads what it can of a frame, each member by itself, so that one it cannot read does not lose the others.
func readUnknown(typ string, frame []byte) *UnknownMessage {
	message := &UnknownMessage{streamBase: streamBase{Type: typ}}
	message.setRaw(frame)
	var members map[string]json.RawMessage
	if json.Unmarshal(frame, &members) != nil {
		return message
	}
	readMember(members["ts"], &message.Ts)
	readMember(members["subscriptions"], &message.Subscriptions)
	readMember(members["context"], &message.Context)
	readMember(members["channel"], &message.Channel)
	readMember(members["event"], &message.Event)
	readMember(members["occurred_at"], &message.OccurredAt)
	if data := members["data"]; !bytes.Equal(data, []byte("null")) {
		message.Data = data
	}
	return message
}

// readMember sets into to the value of raw, and leaves it as it is when raw is not one.
func readMember[T any](raw json.RawMessage, into *T) {
	var value T
	if json.Unmarshal(raw, &value) == nil {
		*into = value
	}
}

// StreamReason says why a connection of a Stream ended, or why the Stream did. A value of a later version of the SDK is kept as it is.
type StreamReason string

// The reasons this version knows.
const (
	// The connection could not be made or was lost: the network failed, the handshake was refused (HTTPStatus of StreamEndError), the
	// gateway sent nothing for too long, or said no hello. The stream reconnects.
	StreamReasonConnectionFailed StreamReason = "connection_failed"
	StreamReasonConnectionLost   StreamReason = "connection_lost"
	StreamReasonHandshakeRefused StreamReason = "handshake_refused"
	StreamReasonNoHello          StreamReason = "no_hello"
	StreamReasonSilent           StreamReason = "silent"
	// The session could not be opened (the error is the *Error of the call). Fatal for an authentication, permission, validation or
	// not-found error; the others are retried.
	StreamReasonSessionFailed StreamReason = "session_failed"
	// Closes by the gateway, by close code: 1000 or 1001 (server_closed), 4401 (session_ended), 4408 (ticket_used), 4429 (rate_limited),
	// 4500 (server_error), 4503 (restart: a deploy, the goodbye says when to return), 4509 (slow_consumer). The stream reconnects.
	StreamReasonServerClosed StreamReason = "server_closed"
	StreamReasonSessionEnded StreamReason = "session_ended"
	StreamReasonTicketUsed   StreamReason = "ticket_used"
	StreamReasonRateLimited  StreamReason = "rate_limited"
	StreamReasonServerError  StreamReason = "server_error"
	StreamReasonRestart      StreamReason = "restart"
	StreamReasonSlowConsumer StreamReason = "slow_consumer"
	// Reasons the stream ends for: 4403 or HTTP 401/403 (access_removed), 4400 (protocol_error), 4410 (idle), 4409 (replaced, unless
	// StreamReconnectWhenReplaced), a token without the scope of the endpoint (no_scope), an unusable gateway address (invalid_gateway_url).
	StreamReasonAccessRemoved  StreamReason = "access_removed"
	StreamReasonProtocolError  StreamReason = "protocol_error"
	StreamReasonIdle           StreamReason = "idle"
	StreamReasonReplaced       StreamReason = "replaced"
	StreamReasonNoScope        StreamReason = "no_scope"
	StreamReasonInvalidGateway StreamReason = "invalid_gateway_url"
	StreamReasonInvalidTimings StreamReason = "invalid_timings"
	// A subscription of WithStreamSubscription asks for quotes or bars and names no symbol, or for bars and names no timeframe.
	StreamReasonInvalidSubscription StreamReason = "invalid_subscription"
	// The gateway refused the only subscription there was (ErrStreamSubscriptionRefused).
	StreamReasonSubscriptionRefused StreamReason = "subscription_refused"
	// The caller ended the stream: Close (closed) or the end of the context (cancelled).
	StreamReasonClosed    StreamReason = "closed"
	StreamReasonCancelled StreamReason = "cancelled"
)

// StreamEndError is the typed cause of a connection that ended: what the stream could say about it without the text of the WebSocket
// library. Its message names the reason and the close code or HTTP status; Unwrap is the library's error, for a log.
type StreamEndError struct {
	// Reason is why the connection ended.
	Reason StreamReason
	// Code is the WebSocket close code the gateway sent, 0 when there was none.
	Code int
	// HTTPStatus is the status of a refused handshake, 0 when the handshake was not answered.
	HTTPStatus int

	cause error
}

func (e *StreamEndError) Error() string {
	text := "traderspost: the stream connection ended: " + string(e.Reason)
	switch {
	case e.Code != 0:
		text += " (close code " + strconv.Itoa(e.Code) + ")"
	case e.HTTPStatus != 0:
		text += " (HTTP " + strconv.Itoa(e.HTTPStatus) + ")"
	}
	return text
}

// Unwrap is the error of the WebSocket library, nil when there was none.
func (e *StreamEndError) Unwrap() error { return e.cause }

// The messages below are made by the client, not the gateway: the state of the Stream. Their Raw is nil.

// ConnectingMessage says the stream is about to open a connection: Attempt is 1 for the first and counts up while connections fail.
type ConnectingMessage struct {
	Attempt int
}

// StreamType is "connecting".
func (*ConnectingMessage) StreamType() string { return "connecting" }

// Raw is nil: the client made this message.
func (*ConnectingMessage) Raw() json.RawMessage { return nil }

// ConnectedMessage follows the HelloMessage of a connection: the socket is up and the subscriptions are being sent. Reconnected is false
// for the first connection of the stream and true after that, which is the cue to replace what you hold with the next snapshots.
type ConnectedMessage struct {
	Endpoint    StreamEndpoint
	SessionID   string
	Reconnected bool
}

// StreamType is "connected".
func (*ConnectedMessage) StreamType() string { return "connected" }

// Raw is nil: the client made this message.
func (*ConnectedMessage) Raw() json.RawMessage { return nil }

// ReconnectingMessage says a connection ended and the client connects again after Wait, as attempt Attempt (1 for the first). Reason says
// why and Code is the close code of the gateway (0 for none). Err is a *StreamEndError (or the *Error of a failed session call; after a 401 handshake it matches ErrAuthentication).
// Resubscription is automatic.
type ReconnectingMessage struct {
	Attempt int
	Wait    time.Duration
	Reason  StreamReason
	Code    int
	Err     error
}

// StreamType is "reconnecting".
func (*ReconnectingMessage) StreamType() string { return "reconnecting" }

// Raw is nil: the client made this message.
func (*ReconnectingMessage) Raw() json.RawMessage { return nil }

// EndedMessage is the last message of a stream: it ended for Reason and will not reconnect. Err is the error Messages yields after it
// (nil for Close). To run again, make a new Stream with NewStream: an ended Stream cannot be started again.
type EndedMessage struct {
	Reason StreamReason
	Err    error
}

// StreamType is "ended".
func (*EndedMessage) StreamType() string { return "ended" }

// Raw is nil: the client made this message.
func (*EndedMessage) Raw() json.RawMessage { return nil }

// decodeStreamMessage reads one frame. A frame it cannot read, or of a type it does not know, is an *UnknownMessage.
//
// The gateway writes the type first, so the type is read from the start of the frame and the frame is parsed once, into its message. A
// frame that does not start with its type (or that fails to parse as that message) takes the slow path, which parses the head first;
// both give the same message.
func decodeStreamMessage(frame []byte) StreamMessage {
	if typ := typeAtStart(frame); typ != "" {
		if message := decodeAs(typ, frame); message != nil {
			return message
		}
	}
	var head struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(frame, &head); err != nil {
		return readUnknown("undecodable", frame)
	}
	if message := decodeAs(head.Type, frame); message != nil {
		return message
	}
	return readUnknown(head.Type, frame)
}

var typePrefix = []byte(`{"type":"`)

// typeAtStart is the type of a frame that starts {"type":"x" (no escape in x), "" for any other frame.
func typeAtStart(frame []byte) string {
	if !bytes.HasPrefix(frame, typePrefix) {
		return ""
	}
	rest := frame[len(typePrefix):]
	end := bytes.IndexByte(rest, '"')
	if end < 0 || bytes.IndexByte(rest[:end], '\\') >= 0 {
		return ""
	}
	return string(rest[:end])
}

// decodeAs reads a frame as the message of its type (an app event for any other type that has that shape), nil when the frame is none.
func decodeAs(typ string, frame []byte) StreamMessage {
	var message StreamMessage
	switch typ {
	case "hello":
		message = &HelloMessage{}
	case "subscribed":
		message = &SubscribedMessage{}
	case "unsubscribed", "modified":
		message = &AckMessage{}
	case "reauthorized":
		message = &ReauthorizedMessage{}
	case "pong":
		message = &PongMessage{}
	case "quote":
		message = &QuoteMessage{}
	case "bar":
		message = &BarMessage{}
	case "order":
		message = &OrderMessage{}
	case "position":
		message = &PositionMessage{}
	case "snapshot":
		message = &SnapshotMessage{}
	case "status":
		message = &StatusMessage{}
	case "access.changed":
		message = &AccessChangedMessage{}
	case "error":
		message = &ErrorMessage{}
	case "goodbye":
		message = &GoodbyeMessage{}
	default:
		return decodeAppEvent(frame)
	}
	read := frame
	if typ == "hello" || typ == "reauthorized" {
		read = withoutUnreadableExpiry(frame)
	}
	if err := json.Unmarshal(read, message); err != nil {
		return nil
	}
	if bar, ok := message.(*BarMessage); ok && (bar.Data.Bar.Symbol == "" || bar.Data.Bar.Time.IsZero()) {
		return nil
	}
	message.(rawSetter).setRaw(frame)
	return message
}

// withoutUnreadableExpiry leaves out an expires_at that is not a time, so the rest of the message is still read.
func withoutUnreadableExpiry(frame []byte) []byte {
	var fields map[string]json.RawMessage
	var at time.Time
	if json.Unmarshal(frame, &fields) != nil || fields["expires_at"] == nil || json.Unmarshal(fields["expires_at"], &at) == nil {
		return frame
	}
	delete(fields, "expires_at")
	read, err := json.Marshal(fields)
	if err != nil {
		return frame
	}
	return read
}
