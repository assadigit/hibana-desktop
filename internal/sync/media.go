package sync

// media.go — THE S25 MEDIA DRAIN (spec §15A row S25 + §9.3 + SYNC.md §7's
// scenario 9): the offline upload queue's own round. Deliberately a
// SEPARATE pass from Drain (never interleaved with the JSON outbox):
// both run inside the round serializer (roundMu — decision 77), so the
// two queues can never ship concurrently, and the media round runs AFTER
// the JSON drain inside SyncRound (the screenshot POST touches a project
// row whose create may itself be queued — FIFO across the two tables is
// approximated by draining the JSON outbox first, then the media queue;
// a banner PUT is idempotent whole-state so the order carries no risk).
//
// THE ROUND'S OWN RULES (the outbox drain's grammar, restated for the
// media lane — one vocabulary, two tables):
//   - 2xx → the row + its bytes file go (the server's own record is the
//     truth; the next pull re-serves the row);
//   - transport failure → attempts++ + hold + STOP the round (an offline
//     stretch never kills queued bytes — never a dead-letter);
//   - 401 → the relogin hook once, then retry the same upload once;
//   - 404 → drop (the folder/project is gone server-side — "dropped:
//     gone server-side", exactly the JSON lane's verdict);
//   - 409/422-class 4xx on a screenshot create → drop + surface (the
//     body was validated against the server's own grammar at enqueue;
//     a conflict here is a race the server lost to another client);
//   - 429 → hold for the next 60s window (the upload rate bucket is the
//     same 30/60s the web uploader lives under);
//   - 5xx → attempts++ + hold; the 5-attempt ceiling dead-letters the
//     row (kept for the sheet's Retry — RetryMediaQueue revives it).
//
// THE INSTANT THUMBNAIL SWAP (spec §9.3's "replace with the server
// record after drain"): completion ALSO writes the queue's own bytes into
// the media cache under the key the serve lane reads (shot:<id> for a
// screenshot — the POST's response carries the id; banner:<folderID> for
// the banner) so the very next render serves the KNOWN bytes offline and
// the pull's whole-set replace lands the server's own row beside them.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"hibana/desktop/internal/store"
)

// MediaDrainResult is one media round's verdict (DrainResult's shape).
type MediaDrainResult struct {
	Done    int      // uploads that landed (2xx)
	Held    int      // rows held for retry (transport/429/5xx)
	Dropped []string // named drops (404/400-class) — the sheet's list
	Dead    []string // dead-lettered rows (the 5-attempt 5xx ceiling)
	RateHit bool     // the 429 verdict — the loop waits the next 60s window
	Stopped bool     // the round stopped on a hold (FIFO — nothing behind it jumps)
	LastErr error
}

// DrainMedia ships every queued upload against the real server (one round:
// FIFO, stop on the first hold). The round SERIALIZER is held by the whole
// round (the S18 law): SyncRound calls this between its own Drain and
// PullAll — but those two acquire roundMu THEMSELVES (SyncRound does not
// hold it across its choreography), so DrainMedia takes it too — one lock
// per round-source, no interleaving with a syncLoop drain ever.
func (e *Engine) DrainMedia(ctx context.Context) (MediaDrainResult, error) {
	e.roundMu.Lock() // the S18 round serializer (Engine's own doc): one round at a time
	defer e.roundMu.Unlock()
	var res MediaDrainResult
	for {
		entry, ok, err := e.store.NextMediaQueue(ctx)
		if err != nil {
			return res, err
		}
		if !ok {
			return res, nil // queue empty — round complete
		}

		path := mediaPathFor(entry)
		if path == "" {
			// Unroutable — a programming error in the enqueue path;
			// dead-letter loudly (kept + named) so the queue never wedges.
			_, _ = e.store.MarkMediaQueueAttempt(ctx, entry.Seq, "unroutable media kind")
			_ = e.store.SetMediaQueueState(ctx, entry.Seq, store.MediaQueueStateDead)
			res.Dead = append(res.Dead, fmt.Sprintf("media %s %s: unroutable", entry.Kind, entry.TargetID))
			continue
		}

		// The body's dataBase64 is the FILE's bytes re-encoded — read the
		// bytes, rebuild the exact JSON the enqueue validated.
		raw, rerr := e.store.ReadMediaQueueFile(entry)
		if rerr != nil {
			// The file is gone (a wiped data dir) — the row's word is a
			// lie; drop it loudly rather than wedge the queue forever.
			_, _ = e.store.MarkMediaQueueAttempt(ctx, entry.Seq, "queue file missing: "+rerr.Error())
			_ = e.store.DropMediaQueue(ctx, entry.Seq)
			res.Dropped = append(res.Dropped, fmt.Sprintf("media %s %s: queue file missing", entry.Kind, entry.TargetID))
			continue
		}
		body, berr := mediaBodyWithBytes(entry.Body, raw)
		if berr != nil {
			_, _ = e.store.MarkMediaQueueAttempt(ctx, entry.Seq, "body rebuild: "+berr.Error())
			_ = e.store.DropMediaQueue(ctx, entry.Seq)
			res.Dropped = append(res.Dropped, fmt.Sprintf("media %s %s: body rebuild failed", entry.Kind, entry.TargetID))
			continue
		}

		_ = e.store.SetMediaQueueState(ctx, entry.Seq, store.MediaQueueStateInflight)
		resp, err := e.client.Request(ctx, entryOpFor(entry), path, body)

		// 2xx → done: the row + its bytes go; the cache gets the KNOWN
		// bytes so the next render serves them offline.
		if err == nil && resp.Status >= 200 && resp.Status < 300 {
			e.cacheDrainedUpload(ctx, entry, raw)
			_ = e.store.DropMediaQueue(ctx, entry.Seq)
			res.Done++
			continue
		}

		// Transport-level failure: UNKNOWN outcome — hold + stop.
		if err != nil && !isStatus(err) {
			_, _ = e.store.MarkMediaQueueAttempt(ctx, entry.Seq, "transport: "+err.Error())
			_ = e.store.SetMediaQueueState(ctx, entry.Seq, store.MediaQueueStatePending)
			res.Held++
			res.Stopped = true
			res.LastErr = err
			return res, nil
		}
		se := asStatus(err)
		if se == nil && err == nil {
			_, _ = e.store.MarkMediaQueueAttempt(ctx, entry.Seq, fmt.Sprintf("unexpected status %d", resp.Status))
			res.Held++
			continue
		}

		switch se.Status {
		case http.StatusUnauthorized:
			if e.relogin != nil {
				if rerr := e.relogin(ctx); rerr == nil {
					resp2, err2 := e.client.Request(ctx, entryOpFor(entry), path, body)
					if err2 == nil && resp2.Status >= 200 && resp2.Status < 300 {
						e.cacheDrainedUpload(ctx, entry, raw)
						_ = e.store.DropMediaQueue(ctx, entry.Seq)
						res.Done++
						continue
					}
					if err2 != nil && !isStatus(err2) {
						_, _ = e.store.MarkMediaQueueAttempt(ctx, entry.Seq, "transport(retry): "+err2.Error())
						_ = e.store.SetMediaQueueState(ctx, entry.Seq, store.MediaQueueStatePending)
						res.Held++
						res.Stopped = true
						res.LastErr = err2
						return res, nil
					}
					se = asStatus(err2)
				}
			}
			_, _ = e.store.MarkMediaQueueAttempt(ctx, entry.Seq, "unauthorized: session expired")
			_ = e.store.SetMediaQueueState(ctx, entry.Seq, store.MediaQueueStatePending)
			res.Held++
			res.Stopped = true
			res.LastErr = se
			return res, nil

		case http.StatusNotFound:
			// The folder/project is gone server-side — drop + re-pull owns
			// the truth (the JSON lane's own verdict).
			_, _ = e.store.MarkMediaQueueAttempt(ctx, entry.Seq, "dropped: gone server-side")
			_ = e.store.DropMediaQueue(ctx, entry.Seq)
			res.Dropped = append(res.Dropped, fmt.Sprintf("media %s %s: gone server-side (404)", entry.Kind, entry.TargetID))

		case http.StatusTooManyRequests:
			// The upload bucket's fixed 60s window — hold + stop.
			_, _ = e.store.MarkMediaQueueAttempt(ctx, entry.Seq, "rate-limited: waiting for the next window")
			_ = e.store.SetMediaQueueState(ctx, entry.Seq, store.MediaQueueStatePending)
			res.Held++
			res.RateHit = true
			res.Stopped = true
			res.LastErr = se
			return res, nil

		default:
			if se.Status >= 500 {
				attempts, aerr := e.store.MarkMediaQueueAttempt(ctx, entry.Seq,
					fmt.Sprintf("server error %d: %s", se.Status, se.Code))
				if aerr == nil && attempts >= 5 {
					_ = e.store.SetMediaQueueState(ctx, entry.Seq, store.MediaQueueStateDead)
					res.Dead = append(res.Dead, fmt.Sprintf("media %s %s: dead-lettered after %d attempts (server error %d)", entry.Kind, entry.TargetID, attempts, se.Status))
					res.LastErr = fmt.Errorf("sync: media dead-lettered %s %s after %d attempts", entry.Kind, entry.TargetID, attempts)
					continue
				}
				res.Held++
				res.Stopped = true
				res.LastErr = se
				return res, nil
			}
			// A 400-class the enqueue's validation could not foresee
			// (mime_mismatch against a server that changed its sniff table,
			// file_too_large against a server that tightened its cap):
			// drop + surface — retrying the same bytes is futile.
			_, _ = e.store.MarkMediaQueueAttempt(ctx, entry.Seq, fmt.Sprintf("dropped: status %d %s", se.Status, se.Code))
			_ = e.store.DropMediaQueue(ctx, entry.Seq)
			res.Dropped = append(res.Dropped, fmt.Sprintf("media %s %s: status %d %s", entry.Kind, entry.TargetID, se.Status, se.Code))
		}
	}
}

// mediaPathFor maps a queue row to its server route (the pathFor twin).
func mediaPathFor(e *store.MediaQueueEntry) string {
	switch e.Kind {
	case "screenshot":
		return "/api/projects/" + e.TargetID + "/screenshots"
	case "banner":
		return "/api/projects/sparks/folders/" + e.TargetID + "/banner"
	case "logo":
		return "/api/projects/" + e.TargetID + "/logo"
	case "avatar":
		return "/api/settings/avatar" // M25b: the D-06 trio's PUT (user-scoped; the target id is the mirror's user)
	}
	return ""
}

// entryOpFor is the row's HTTP verb (POST the screenshot create; PUT the
// banner swap — and the avatar's PUT, the logo/banner family's queued shape).
func entryOpFor(e *store.MediaQueueEntry) string {
	if e.Kind == "banner" || e.Kind == "logo" || e.Kind == "avatar" {
		return http.MethodPut
	}
	return http.MethodPost
}

// mediaBodyWithBytes re-encodes the stored body with the FILE's bytes as
// dataBase64 (the stored body already validated the grammar — this only
// swaps the payload field, preserving every other key byte-for-byte).
func mediaBodyWithBytes(storedBody string, raw []byte) ([]byte, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(storedBody), &m); err != nil {
		return nil, fmt.Errorf("stored body decode: %w", err)
	}
	b64 := base64Encode(raw)
	m["dataBase64"] = json.RawMessage(`"` + b64 + `"`)
	out, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("stored body re-encode: %w", err)
	}
	return out, nil
}

// cacheDrainedUpload lands the KNOWN bytes in the media cache so the next
// offline render serves them (the instant-thumbnail's after-life):
//   - a screenshot → the key "shot:<id>" (the id the body carried — the
//     replay belt's own id) + the thumb key when the body carried one;
//   - a banner → the key "banner:<folderID>".
// Best-effort: a cache write failure never fails the drain.
func (e *Engine) cacheDrainedUpload(ctx context.Context, entry *store.MediaQueueEntry, raw []byte) {
	var m map[string]any
	if err := json.Unmarshal([]byte(entry.Body), &m); err != nil {
		return
	}
	mimeType, _ := m["mimeType"].(string)
	switch entry.Kind {
	case "screenshot":
		id, _ := m["id"].(string)
		if id == "" {
			return
		}
		if err := e.store.PutMediaFile(ctx, "shot:"+id, mimeType, raw); err == nil {
			if thumb, ok := m["thumbBase64"].(string); ok && thumb != "" {
				if tb, terr := decodeBase64ForEngine(thumb); terr == nil {
					_ = e.store.PutMediaFile(ctx, "shot:"+id+":thumb", "image/webp", tb)
				}
			}
		}
	case "banner":
		_ = e.store.PutMediaFile(ctx, "banner:"+entry.TargetID, mimeType, raw)
	case "avatar":
		// M25b: the bare key "avatar" (one user per mirror) + the seat
		// dissolves — the server minted its own path; the next me and
		// overview re-cache carries it (the composed slices answer the
		// cached truth verbatim again).
		_ = e.store.PutMediaFile(ctx, "avatar", mimeType, raw)
		_ = e.store.ClearAvatarSeat(ctx)
	}
}

// base64Encode is the engine's own re-encode arm (stdlib std alphabet —
// atob/btoa round-trips the same bytes).
func base64Encode(b []byte) string {
	return base64.StdEncoding.EncodeToString(b)
}

// decodeBase64ForEngine decodes a stored base64 payload (the thumb's bytes).
func decodeBase64ForEngine(s string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(s)
}

// NextMediaDrainDelay is the media queue's own arm of the §8.3 ladder — the
// M4 twin of NextDrainDelay (G13's completion): a media round that ends with
// held rows or a rate hit tells the loop when the next media drain is
// warranted, from the HEAD row's own attempts, so an offline queued upload
// retries on the 1s→60s ladder instead of waiting out the whole pull
// cadence. Dead-only → 0: nothing a retry would help (the store's
// RetryMediaQueue revives on a future surface; the sheet's Retry list stays
// the JSON outbox's own — a seq collision between the two tables must never
// route a revive to the wrong row).
func (e *Engine) NextMediaDrainDelay(ctx context.Context, res MediaDrainResult) time.Duration {
	switch {
	case res.RateHit:
		return rateWindowWait()
	case res.Held > 0:
		if head, ok, err := e.store.NextMediaQueue(ctx); err == nil && ok {
			return BackoffDelay(head.Attempts)
		}
		return BackoffDelay(1)
	default:
		return 0
	}
}
