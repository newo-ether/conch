package handler

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/newo-ether/conch/crypto"
)

func TestDelegatedTransfer(t *testing.T) {
	apiKey := []byte("transfer-encryption-fixture")
	pair, err := crypto.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	store := newTestTransfers(t)
	secured := AuthMiddleware(apiKey, crypto.NewNonceTracker())(&FileTransferHandler{
		APIKey: apiKey, KeyPair: pair, Transfers: store,
	})
	server := httptest.NewServer(secured)
	defer server.Close()
	ctx := context.Background()
	seal := func(action string, payload transferRequest) *peerRead {
		t.Helper()
		client, err := crypto.GenerateKeyPair()
		if err != nil {
			t.Fatal(err)
		}
		session, err := crypto.DeriveSharedSecret(client.PrivateKey, pair.PublicKey)
		if err != nil {
			t.Fatal(err)
		}
		plain, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		body, err := crypto.Encrypt(session, plain)
		if err != nil {
			t.Fatal(err)
		}
		nonce, err := crypto.GenerateNonce()
		if err != nil {
			t.Fatal(err)
		}
		ts := strconv.FormatInt(time.Now().Unix(), 10)

		return &peerRead{Origin: server.URL, Body: body, Session: base64.StdEncoding.EncodeToString(session), Timestamp: ts, Nonce: nonce, ClientKey: client.PublicKeyBase64(),
			Signature: crypto.Sign(apiKey, ts, "POST", "/file/transfer/"+action, crypto.SHA256Hex([]byte(body)), nonce, client.PublicKeyBase64())}
	}
	dest := newTestTransfers(t)
	probe := transferRequest{Peer: seal("capabilities", transferRequest{})}
	if result, err := dest.peerCopy(ctx, "probe", probe); err != nil || !result.Direct {
		t.Fatalf("probe: %v", err)
	}
	if _, err := dest.peerCopy(ctx, "probe", probe); err == nil {
		t.Fatal("replay accepted")
	}
	bad := seal("capabilities", transferRequest{})
	bad.Session = base64.StdEncoding.EncodeToString(make([]byte, 32))
	if _, err := bad.fetch(ctx, true); err == nil {
		t.Fatal("unverified response")
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if _, err := seal("capabilities", transferRequest{}).fetch(canceled, true); err == nil {
		t.Fatal("canceled probe succeeded")
	}
	trap := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, server.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer trap.Close()
	redirect := seal("capabilities", transferRequest{})
	redirect.Origin = trap.URL
	if _, err := redirect.fetch(ctx, true); err == nil {
		t.Fatal("redirect accepted")
	}
	data := bytes.Repeat([]byte{0, 1, 255}, 100000)
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	if err := os.WriteFile(source, data, 0600); err != nil {
		t.Fatal(err)
	}
	req := transferRequest{ID: strings.Repeat("b", 32), Size: int64(len(data)), Path: filepath.Join(dir, "target"), SHA256: crypto.SHA256Hex(data)}
	transferApply(t, dest, "begin", req)
	for offset := int64(0); offset < req.Size; offset += TransferChunkBytes {
		pull := transferRequest{ID: req.ID, Size: req.Size, Offset: offset, Peer: seal("read", transferRequest{Path: source, Size: req.Size, Offset: offset})}
		if _, err := dest.peerCopy(ctx, "pull", pull); err != nil {
			t.Fatal(err)
		}
		if _, err := dest.peerCopy(ctx, "pull", pull); err == nil {
			t.Fatal("duplicate accepted")
		}
	}
	transferApply(t, dest, "commit", req)
	got, err := os.ReadFile(req.Path)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatal("incorrect destination")
	}
}
