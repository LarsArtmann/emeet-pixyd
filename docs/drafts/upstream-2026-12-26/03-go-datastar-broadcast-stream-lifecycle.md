# go-datastar/broadcast: write deadline never cleared, no initial send

`Broadcaster.ServeHTTP` neither lifts the ResponseWriter write deadline nor
sends any event to a newly connected client, unless a replay store is
configured and the client sends a Last-Event-ID. Two consequences for
consumers: a server-level `http.Server.WriteTimeout` cuts every idle broadcast
stream at the deadline because nothing clears it per connection, and a UI that
connects to a quiet broadcaster renders nothing until the next broadcast or
the 15 second heartbeat comment.

## Version examined

`github.com/larsartmann/go-datastar/broadcast` v0.7.0 (module cache copy)

## Evidence

`ServeHTTP` at v0.7.0:

    broadcaster.go:199    func (b *Broadcaster) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    broadcaster.go:200        stream := sse.NewStream(w, r)
    broadcaster.go:203        events := b.Subscribe()
    broadcaster.go:206        if b.store != nil {
    broadcaster.go:207            if lastID := stream.LastEventID(); !lastID.IsZero() {
    broadcaster.go:214        if !b.heartbeatDisabled {
    broadcaster.go:215            go stream.Heartbeat(r.Context(), b.effectiveHeartbeatInterval())
    broadcaster.go:218        for {
    broadcaster.go:222            case evt, ok := <-events:
    broadcaster.go:227                if err := stream.Send(evt); err != nil {

The body contains no `SetWriteDeadline` call, and a search for
`SetWriteDeadline` and `WriteDeadline` over all `*.go` files of the broadcast
module returns no match. The transport underneath does not compensate either:
go-sse v0.7.0, where `sse.NewStream` comes from (`broadcaster.go:200`), has no
`WriteDeadline` handling anywhere in the module (module-wide search, zero
matches). The only writes outside the event loop are heartbeat comments, every
15 seconds by default:

    broadcaster.go:14     const defaultHeartbeatInterval = 15 * time.Second

Nothing is sent on connect: the replay block (`broadcaster.go:206-212`) runs
only when a store is set, `NewBroadcaster` (`broadcaster.go:57`) without a
replay option leaves `store` nil, and between `Subscribe`
(`broadcaster.go:203`) and the event loop (`broadcaster.go:218`) there is no
send.

## Suggestion

After `sse.NewStream` returns, clear the per-connection deadline with
`http.NewResponseController(w).SetWriteDeadline(time.Time{})` (and the read
deadline likewise), so a server-level `WriteTimeout` stops cutting live
streams. Document the connect behavior in `doc.go`, and consider an option for
an initial event or an OnConnect hook, since consumers without a replay store
currently serve a silent stream to every new client.

## Reproduction or test sketch

Case 1: an `httptest` server (or a real one) with
`WriteTimeout: 50 * time.Millisecond` serving a `Broadcaster` without a store.
Connect with an SSE client and stay idle: the stream dies at the deadline
instead of surviving until the next broadcast. Case 2: connect and assert that
no data event arrives before the first `Broadcast` call; only the 15 second
heartbeat comment appears. Both fit `broadcaster_test.go`, which already ships
`connectSubscriber` and `startReader` helpers.

State: READY TO FILE
