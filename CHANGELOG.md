# Changelog

What changed in this SDK, newest first.

## Unreleased

### 2026-12-31 (API description 875ea2289e25)

**Breaking changes**

- Every stream event has the same envelope: `context` says whose an event is (a broker account, a market data source or your TradersPost account), and `channel` replaces `stream`. `event` and `occurred_at` are on every event, null when they do not apply. `data` holds named objects, such as an order and its fill. One status message replaces the account and source ones. An event of a type the SDK does not know now arrives with its envelope readable.  A stream of an older version cannot read the new events: update before you connect again.

**New**

- Read the results of the Analytics page: The new `analytics` resource reads every metric, the cumulative P&L, the calendar, breakdowns by symbol, strategy, connection account or asset class, and the trades with their orders, fills and P&L. A token needs the new `read:analytics` scope.
- The logo of a broker: A broker and a connection account have the address of the broker's logo, an SVG image, so an app can show it without image files of its own. It is null when there is none.
- Read when a market is open: List the trading days of a market in a range of dates, with their pre-market, regular and after-hours times and early closes, and read the market clock: whether the market is open now, and when it next opens and closes. For futures and forex both follow the regular weekly hours, without holidays.
- List stock dividends: List the cash dividends of a stock, or of every stock, in a range of ex-dividend dates. Each has its amount, its dates, its type and the factor to multiply an older price by.
- List stock splits: List the splits, reverse splits and stock dividends of a stock, or of every stock, in a range of execution dates. Each has its ratio, its type and the factor to multiply an older price by.

**Fixed**

- Read ProjectX balances, and reuse the key of a refused close: The broker account of a ProjectX or Topstep account now has its balance as the equity, instead of an error. A close the broker refused for certain no longer says that its outcome is unknown, and its idempotency key can be used again. Canceling the orders of a symbol no longer reports a failure for an exit the broker had already canceled.

### 2026-12-30 (API description e043cf826781)

**Breaking changes**

- The stream account states are the ones the gateway sends: `StreamAccountState` now has `StreamStateConnecting`, `StreamStateOpen`, `StreamStateReconnecting` and `StreamStateClosed`. `StreamStateActive`, `StreamStateDown` and `StreamStateUnavailable` are gone: the gateway never sent them, so a healthy account matched none of the constants; compare with `StreamStateOpen`.
- Positions, quotes and tickers carry the values needed for live P&L: Positions now include the point value, min move, cost basis, previous close, intraday P&L, value currency and instrument ids; quotes include the point value, min move, minimum quantity step and forex account conversion; tickers include the point value and min move. A position's unrealized P&L and market value are now null, instead of zero, when the broker does not report them, so check for null before you use them. Streamed positions and quotes carry the same new values.
- A position's average entry price can be null: `average_entry_price` is null when the broker does not say what a position was bought at, as for a crypto wallet balance, instead of `"0"`. A future's `cost_basis` includes its point value, and a short's cost and market value are negative with every broker.
- The quantity of a short position is negative over REST too: A position read over REST now has a negative `quantity` when its `side` is `short`, as the stream already sent it, whichever broker holds it. A program that negated the quantity of a short itself should take its absolute value first.
- Stream quotes name their source as REST does: The `source` of a streamed quote is now `binance`, `bybit`, `crypto-com`, `kraken` or `ts`, where it was `Binance`, `Bybit`, `Crypto.com`, `Kraken` or `tradestation`. Update anything that matches the old names.

**New**

- The API has an app event stream: A token with the new `stream:events` scope gets `endpoints.events` in a streaming session, a WebSocket that sends app events, such as when a signal arrives or a trade is done.
- Broker accounts include previous equity, open P&L and opened date: The broker account has `previous_equity` (`equity` minus it is the day's P&L of the account), `unrealized_pl` (the open P&L) and `opened_at` (when the account was opened at the broker). Each is null when the broker does not send it with the account.
- Broker capabilities list every public setting of a broker: The capabilities of a broker now say what it reports about accounts, positions and orders, which limits it puts on an order, what it does in bulk, what it streams and how it is connected. When it reports neither cash nor buying power, skip the broker account call: the API refuses it for that broker. Send an asset class to get the minimum order value and the default symbol.
- Read historical candlesticks: List the bars of a symbol from the broker of a connection account, or from the market data TradersPost holds itself. Choose a timeframe from one minute to one month, and pass `older_end` back as `end` to read further back. The capabilities of a broker say which asset classes it has bars of, to read and to stream.
- Stream candlesticks as they form: A stream carries bars beside quotes, orders and positions. Subscribe to `bars` with symbols and a timeframe, and each message is the whole bar, with `closed` false while it is forming and true when it is over. Read the bars before it with the bars resource, from the same account or source.
- Sign a person out: revoke a token: The OAuth helpers can now end a token at the server. Revoke the refresh token when a person signs out: it ends the whole grant, with its access tokens and open streams. Revoking an access token ends only that one. A token that has already ended is no error, so the call is safe to repeat.
- Streams tell you when Analytics results change: The `events` endpoint has a new `analytics` channel, which says that the saved Analytics results of your account changed. Name it when you subscribe to app events: the default stays `signals` and `trades`. The event carries no figures, so read the results again when it comes.
- The SDK streams carry app events: A stream on the `events` endpoint tells you when a signal is received and when a trade is submitted, fails, is rejected, ignored or replaced. It needs a token with the new `stream:events` scope, which an OAuth sign-in does not ask for unless you do.
- Creating a subscription warns when its trades will wait for approval: A subscription created without auto submit turns signals into trades that wait for a person to approve them. The created subscription and its dry run now carry a list of warnings that says so.

**Fixed**

- The API is described as pre-stable: The API description has a 0.x version, and the README now says the API is pre-stable: until 1.0.0 a new API version can break a client.
- Streaming orders of a TradersPost Paper account says why it is refused: Naming a TradersPost Paper account in a subscription to orders or positions is refused with the code `validation_failed` and a message saying that the account has neither stream, instead of `not_found` or `insufficient_scope`. Read its orders and positions with the REST methods.

### 2026-12-24 (API description 0cbb87a8ad0e)

**Breaking changes**

- A base URL with credentials, a query or a fragment is refused: The client, and the OAuth helpers for a query or a fragment, raise a configuration error instead of using such an address. Use an `http` or `https` address with a host; the token is the only credential sent.
- A 409 with no readable code leaves a write of unknown outcome: Such an answer may mean that the first call with this key is still running or was applied. Read the state, or repeat the call with the same idempotency key, never a new one.
- An empty list in a stream subscription is no longer read as all: An empty list of sources, asset classes or events was left out, which the server reads as every one (PHP: sources only). It is now sent for the server to refuse, or refused at once in Java: leave the list out (`nil`, `None`) to mean all.
- A success answer that holds no object is an error, on a read too: An empty, `null` or otherwise unusable 2xx body raises the SDK's error instead of being returned as an empty result. For a write the outcome is unknown.
- A per-call header the SDK owns, such as Host, is refused: Naming `Host` in the headers of a call (in Go, `X-Idempotency-Key` in `WithHeaders`) raises the invalid-argument error and sends nothing. For an idempotency key use the SDK's own option.
- A write the API calls unknown or kept is unknown on any status, 429 too: A write whose answer says `outcome_unknown: true` or carries `Idempotency-Key-Kept: true` is now of unknown outcome and not retryable on any status, a 429 included. Read the state, or repeat the call with the same idempotency key.
- The SDK no longer follows a redirect: An order, its idempotency key, the token and a stream ticket are never sent to another address: a 3xx is an error, on a REST call or a stream handshake. Turn redirects off in an HTTP client you pass yourself.
- A webhook rotation answered without the new URL raises secret_not_replayed: A repeated idempotency key leaves the new URL out of the answer, which could come back as a blank address or a decoding error. Read the URL with the get-webhook call and do not rotate again; in Swift, a `switch` over every `TradersPostError.Kind` needs `.secretNotReplayed`.
- Serialized sign-in values no longer hold the secrets: JSON of a token set, registered app or authorization request (Go: exchange and refresh params, also when printed) leaves out tokens, client secret and code verifier, and PHP hides them from `get_object_vars` too. Store these values yourself by reading each property.
- A token or header outside printable ASCII is refused before anything is sent: A token or user agent suffix with such a character is refused when the client is built, and an idempotency key or per-call header when the call is made, so a header is never dropped or cut and no error quotes the token.

**Fixed**

- A stream account id in upper case is accepted: The server compares ids exactly and answered `not_found`. The SDK now sends them in lower case.
- A stream waits as long as the server asks before it reconnects: The back-off no longer restarts at once when a server accepts and drops connections, and a `Retry-After` on a refused handshake or a short `goodbye` wait no longer shortens it.
- A call made inside a callback no longer takes the outer call's options: A call made from a response callback or a token provider could use the idempotency key, headers or timeout of the call it ran inside.
- Closing a stream no longer hangs on a slow server or token provider: Closing drops the socket or cancels the session request that is under way instead of waiting for it.
- A connection that never opens is not an unknown outcome: A write that timed out before its connection was open is reported as not sent, with the client the SDK builds. In Swift this is so on Apple platforms only.
- A write whose answer is cut off is of unknown outcome: When the connection breaks before an answer is whole, the error says so and keeps the idempotency key. Read the state, or repeat the call with that key, never a new one.
- An id that is empty, "." or ".." is refused before anything is sent: Such an id would have made the call reach another route. The call now raises the invalid-argument error and sends nothing.
- An empty symbols or asset classes filter is refused before it is sent: It raises the invalid-argument error instead of being answered with a 422. Leave the filter out to mean all.
- Errors no longer carry an answer that holds a secret: An error about a success answer with a webhook URL, stream tickets or OAuth tokens has no body, and no message quotes the text of a successful answer. A refused gateway, proxy or redirect address is not repeated where it may hold a password.
- A session end that is past or unreadable schedules no renewal: The stream connects and reads, where it could ask for one new session after another or fail to connect.
- A 5xx with an unreadable compressed body leaves a write of unknown outcome: A write answered with a `5xx` whose body is under an encoding the client cannot read now reports `OutcomeUnknown` and is not retryable, also with `Retry-After`. The unread body may have said that the outcome is unknown.
- A whole token answer is kept when the connection breaks after it: A token exchange or refresh whose answer arrived whole now returns the tokens even when the connection fails before the response ends. Before, it returned an error and the new refresh token was lost.
- An idle close reconnects while something is subscribed: A stream closed with 4410 ended even though it still had a subscription, so its updates stopped. It now reconnects, and ends only when nothing is subscribed.
- A null you set to clear a setting is sent: An explicit null was dropped in some cases, such as a nullable enum in C# or a change read from JSON in Go and Java.
- Field errors of a refusal are no longer lost: The field errors of a problem are kept where the SDK could not read all of it, and C# keeps the errors of a refused signal payload on `Problem.Errors`.
- A quotes subscription without symbols is refused at once: The server refuses it, with or without `sources`. The SDK now says so when the subscription is made or added.
- A stream stops asking for an account whose access was removed: After `access.changed`, or a `hello` that no longer lists an account, the account is taken out of the subscriptions that are sent again. Subscribe it again if it comes back.
- Many subscriptions are no longer refused for arriving too fast: A stream sends 15 commands at once, then one every 125 ms, the pace the server accepts. A hundred subscriptions take about 11 seconds to start, and again after a reconnect.
- A stream survives a session answer or message it cannot read: A session call answered 408, cut off or unreadable is asked again or fails with the SDK's own error. A session answer, and in Ruby, TypeScript, C# and Java a message, over 1 MiB is no longer read into memory.
- A ping interval or silence limit of zero is refused: A zero or negative value could make a stream drop its connection over and over.
- Printing a model no longer shows a webhook URL or a stream ticket: Debug and string output masks both. The properties, and in most languages their JSON, still hold the values, so do not log those.

### 2026-12-22 (API description 0cbb87a8ad0e)

**Breaking changes**

- Go: a stream whose only subscription is refused ends with an error: When the gateway refuses a subscribe and no other subscription is accepted or waiting, `Messages` yields the error message and then ends with a `*StreamSubscriptionRefusedError`. Beside a live subscription the refusal stays a message.

**New**

- Go: the OAuth helpers take a CA bundle: `OAuthConfig.CABundle` is the path of a PEM file of certificate authorities to trust besides the system's, as `WithCABundle` of the client.
- Go: a token provider for access tokens that change while the client lives: `WithTokenProvider` takes the place of `WithToken`: the client asks your function before every request and every streaming session. A provider that fails or returns nothing fails the call with `ErrConfiguration` before anything is sent. A stream that never connected ends with the error; a connected one asks again.
- Sign in with OAuth: the helpers for every step: Every SDK now has the OAuth authorization code flow with PKCE that the API supports: build the authorization request, read the redirect (state and issuer checked), trade the code for tokens, renew them, read the server's settings and register an app. Public apps and apps with a secret both work, scopes are typed, a refusal is an `OAuthError` with its code, status and wait, and every address must be `https`. The helpers need no token or client, and the SDK does not store or renew tokens for you.
- Positions have a current price; option positions and orders name their contract: A position now has `current_price`, null when the broker gives none. An option position has `underlying_symbol`, `strike_price`, `option_type` and `expiration_date`, and an option order and its legs add `underlying_symbol` and `strike_price`. All are null for anything that is not an option, and streamed orders and positions carry them too.

**Fixed**

- Go: a token is expired from the instant it expires: `TokenSet.Expired` now counts the instant of expiry as expired, so a token that the server says has no time left is reported expired on Windows too.
- Go: printing a group of the client no longer shows the token: `fmt.Printf("%+v", client.Orders)` showed the token the client was made with; the groups of the client no longer hold it.
- Go: a write the API calls unknown is an unknown outcome on any status: `OutcomeUnknown()` is true when the answer to a write says `outcome_unknown: true`, also on a 4xx such as 422 `order_modify_failed`, and `Retryable()` is then false. A preview (dry run) is never of unknown outcome.
- A reused subscription ID can be unsubscribed again: After Unsubscribe, a new subscription with the same ID can be withdrawn on the same connection too.
- Go: a write is never sent twice by the HTTP library: Go's HTTP library sends a request with an Idempotency-Key again when a reused connection closes before the answer, so one call could send an order or a cancel twice. One call is now one request. A TLS failure after the request was sent is also reported as an unknown outcome, no longer as safe to retry.
- A 409 idempotency_in_progress on a write is an unknown outcome: That answer does not say whether the first call was applied, so the error now reports outcome unknown and carries the key. Do not place the order again under a new key: with Retry-After, wait and repeat with the same key, otherwise read the state first.
- A null member of an order is left out of the request: A member set to null (`stopPrice: null`, `stop_price=None`, `SetStopPriceNull()`) was sent as null, so repeating an order with its idempotency key could be refused as a different request. Null members of order and position requests are no longer sent.
- A huge or negative Retry-After is read safely: A `Retry-After` is read as at most ten years, so a hostile number can no longer overflow a duration or fail the call, and a negative value is no advice at all. The error still carries the wait for you to read.
- A stream waits at most an hour because a server asked: A stream that is refused with a `Retry-After` waits the time the server asked for, but never more than one hour, so a wrong or hostile value cannot park the stream for years. The other SDKs already did this.
- The token provider examples never send a spent refresh token again: They forget the refresh token before they send it and keep the new tokens in memory before they store them, so a failed refresh or store never revokes the sign-in.
- An unreadable answer to a write leaves its outcome unknown: A success answer to a write that cannot be read (an HTML page, cut off JSON) now says the outcome is unknown and keeps the idempotency key: read the state, or repeat the call with that key.

### 2026-12-21 (API description e01f41e68979)

**Breaking changes**

- A path on the gateway URL is kept in front of the stream path: A gateway at `https://proxy.example/tp` is reached at `/tp/stream/market`, as the path of the base URL already was for REST calls; it was refused before.
- The Go module is github.com/TradersPost/traderspost-go-sdk: The Go SDK now lives in `github.com/TradersPost/traderspost-go-sdk` (it was `github.com/TradersPost/traderspost-go`), and that is its module path. Run `go get github.com/TradersPost/traderspost-go-sdk` and change the import paths in your code; the package name `traderspost` and the API are unchanged.
- Protected headers and keys on reads or previews are refused: `WithHeaders` naming Authorization, Content-Type, Accept or Idempotency-Key, and an idempotency key on a read or a preview, fail with `ErrInvalidArgument` and send nothing. A preview no longer carries a random key.
- A per-call User-Agent header is refused: `WithHeaders` naming User-Agent now fails with `ErrInvalidArgument` and sends nothing; add your application to it with `WithUserAgentSuffix` on the client.

**New**

- The Go examples are the five every SDK has: The dry-run, another-environment, stream-orders and stream-quotes programs join the quick start; `go vet` and `go build` compile all five and the README shows them. `examples/stream` is now `examples/stream-quotes`.
- Install the SDK from its package registry: The README and the documentation now install the SDK from its registry (`pip install traderspost`, `npm install @traderspost/sdk`, `composer require traderspost/sdk`, `gem install traderspost`, `cargo add traderspost`, a Maven dependency on `io.traderspost:traderspost-sdk`, `dotnet add package TradersPost`, and `go get` for Go), instead of from a checkout of the repository.

**Fixed**

- The Go SDK keeps more connections open for concurrent calls: Without an HTTP client of your own, the SDK now keeps up to 100 idle connections per host instead of the standard library's 2, so concurrent calls reuse connections instead of opening a new one each time. A client you pass in is used as it is.
- Stream messages are read in one pass: A quote, an order or a position is parsed once instead of twice, and a snapshot decodes its items together; about a third less time per message and a fifth less for a large snapshot.
- The description says a preview takes no Idempotency-Key: The description of the `dry_run` parameter and of the `Idempotency-Key` header now say that a preview changes nothing and reserves no key, so there is no key to send with it. The behaviour of the API and the SDK methods is unchanged.

### 2026-12-21 (API description 9b82f676c0e3)

**New**

- The hello and subscribed messages list their sources: HelloMessage carries the market data sources the socket offers and SubscribedMessage the ones a subscription named, so a program can see which feeds it has.
- TradersPost Paper accounts stream quotes: A TradersPost Paper account now streams quotes like any other account: it is listed in the session's accounts with the quotes channel, and its quotes arrive tagged with its id. With the market scope a session opens even when no account carries orders or positions, with only the market endpoint. Orders and positions still need a broker account that streams.

**Fixed**

- A missing trading endpoint is explained: Asking for orders or positions when the session has no trading endpoint now says why: the token lacks the trading scope or no account carries orders and positions. It used to blame only the scope.
- The READMEs match the code: The README of each SDK is corrected where it described something the code no longer does: supported versions, error classes, streaming helpers and links to the documentation.

