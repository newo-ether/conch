package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/newo-ether/conch/crypto"
)

// The phone seals one read with the source's API key. Only that request's
// ephemeral response key is delegated, inside the destination's v2 envelope.
type peerRead struct {
	Origin    string `json:"origin"`
	Body      string `json:"body"`
	Session   string `json:"session"`
	Signature string `json:"signature"`
	Timestamp string `json:"timestamp"`
	Nonce     string `json:"nonce"`
	ClientKey string `json:"client_key"`
}

var peerTransport = &http.Transport{
	DisableCompression: true, MaxIdleConns: 16, IdleConnTimeout: time.Minute,
	MaxResponseHeaderBytes: 16 << 10, TLSHandshakeTimeout: 5 * time.Second,
}

func (p *peerRead) fetch(ctx context.Context, probe bool) (transferResult, error) {
	var out transferResult
	invalid := errors.New("direct transfer peer verification failed")
	if p == nil || len(p.Origin) > 2048 || len(p.Body) > 64<<10 {
		return out, invalid
	}
	u, err := url.Parse(p.Origin)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil ||
		u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || (u.Path != "" && u.Path != "/") {
		return out, invalid
	}
	key, err := base64.StdEncoding.DecodeString(p.Session)
	if err != nil || len(key) != 32 {
		return out, invalid
	}
	u.Path = "/file/transfer/read"
	timeout := 20 * time.Second
	if probe {
		u.Path = "/file/transfer/capabilities"
		timeout = 3 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), strings.NewReader(p.Body))
	if err != nil {
		return out, invalid
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-Encryption", "v2")
	req.Header.Set("X-Signature", p.Signature)
	req.Header.Set("X-Client-Public-Key", p.ClientKey)
	req.Header.Set("X-Timestamp", p.Timestamp)
	req.Header.Set("X-Nonce", p.Nonce)
	// A single round trip: no redirects, proxy credentials, cookies, or automatic downgrade.
	resp, err := peerTransport.RoundTrip(req)
	if err != nil {
		return out, invalid
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out, invalid
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20+1))
	if err != nil || len(body) > 1<<20 || !crypto.VerifyResponseSignature(key, resp.StatusCode, body, resp.Header.Get(crypto.ResponseSignatureHeader)) {
		return out, invalid
	}
	plain, err := crypto.Decrypt(key, string(body))
	if err != nil || json.Unmarshal(plain, &out) != nil || !out.OK {
		return transferResult{}, invalid
	}
	return out, nil
}

func (s *FileTransfers) peerCopy(ctx context.Context, action string, r transferRequest) (transferResult, error) {
	var empty transferResult
	if s == nil {
		return empty, errors.New("file transfer storage unavailable")
	}
	if action == "probe" {
		meta, err := r.Peer.fetch(ctx, true)
		if err != nil || meta.ChunkBytes != TransferChunkBytes || meta.MaxBytes < TransferMaxBytes {
			return empty, errors.New("direct transfer unavailable")
		}
		return transferResult{OK: true, Direct: true}, nil
	}
	before, err := s.apply(ctx, "status", transferRequest{ID: r.ID})
	if err != nil || before.State != "writing" || before.Offset != r.Offset || before.Size != r.Size || r.Size <= r.Offset {
		return empty, errors.New("direct transfer state mismatch")
	}
	record, err := r.Peer.fetch(ctx, false)
	if err != nil || record.Size != r.Size || record.Offset != r.Offset {
		return empty, errors.New("direct transfer read failed")
	}
	data, err := base64.StdEncoding.DecodeString(record.Data)
	if err != nil || int64(len(data)) != min(int64(TransferChunkBytes), r.Size-r.Offset) {
		return empty, errors.New("invalid direct transfer length")
	}
	return s.apply(ctx, "chunk", transferRequest{ID: r.ID, Offset: r.Offset, Data: record.Data})
}
