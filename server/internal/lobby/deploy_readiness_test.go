package lobby_test

import (
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/store"
)

func TestAuthEphemeralSecretDetection(t *testing.T) {
	t.Setenv("DTS2D_AUTH_SECRET", "")
	ephemeralAuth := lobby.NewAuthService(nil, nil)
	if !ephemeralAuth.IsEphemeralSecret() {
		t.Fatalf("expected IsEphemeralSecret() == true when DTS2D_AUTH_SECRET is unset")
	}

	explicitAuth := lobby.NewAuthService(nil, []byte("explicit-secret"))
	if explicitAuth.IsEphemeralSecret() {
		t.Fatalf("expected IsEphemeralSecret() == false when explicit secret provided")
	}

	t.Setenv("DTS2D_AUTH_SECRET", "env-provided-persistent-secret")
	envAuth := lobby.NewAuthService(nil, nil)
	if envAuth.IsEphemeralSecret() {
		t.Fatalf("expected IsEphemeralSecret() == false when DTS2D_AUTH_SECRET env is set")
	}
}

func TestLoadWSConfigFromEnv(t *testing.T) {
	t.Setenv("DTS2D_WS_COMPRESSION", "")
	t.Setenv("DTS2D_WS_ORIGINS", "")
	t.Setenv("DTS2D_WS_WRITE_TIMEOUT_MS", "")
	def := lobby.LoadWSConfigFromEnv()
	if def.CompressionMode != websocket.CompressionContextTakeover || def.CompressionName != "context" {
		t.Fatalf("unexpected default compression: %+v", def)
	}
	if !def.InsecureSkipVerify || len(def.OriginPatterns) != 0 {
		t.Fatalf("unexpected default origins policy: %+v", def)
	}
	if def.WriteTimeout != 5*time.Second {
		t.Fatalf("expected default write timeout 5s, got %v", def.WriteTimeout)
	}

	t.Setenv("DTS2D_WS_COMPRESSION", "nocontext")
	t.Setenv("DTS2D_WS_ORIGINS", "same-origin")
	t.Setenv("DTS2D_WS_WRITE_TIMEOUT_MS", "8000")
	strictCfg := lobby.LoadWSConfigFromEnv()
	if strictCfg.CompressionMode != websocket.CompressionNoContextTakeover || strictCfg.CompressionName != "nocontext" {
		t.Fatalf("expected nocontext compression, got %+v", strictCfg)
	}
	if strictCfg.InsecureSkipVerify || len(strictCfg.OriginPatterns) != 0 {
		t.Fatalf("expected same-origin strict verify without extra patterns, got %+v", strictCfg)
	}
	if strictCfg.WriteTimeout != 8*time.Second {
		t.Fatalf("expected 8s write timeout, got %v", strictCfg.WriteTimeout)
	}

	t.Setenv("DTS2D_WS_COMPRESSION", "off")
	t.Setenv("DTS2D_WS_ORIGINS", "https://play.example.com/, http://localhost:5173")
	t.Setenv("DTS2D_WS_WRITE_TIMEOUT_MS", "999999")
	customCfg := lobby.LoadWSConfigFromEnv()
	if customCfg.CompressionMode != websocket.CompressionDisabled || customCfg.CompressionName != "off" {
		t.Fatalf("expected off compression, got %+v", customCfg)
	}
	if customCfg.InsecureSkipVerify || len(customCfg.OriginPatterns) != 2 ||
		customCfg.OriginPatterns[0] != "play.example.com" || customCfg.OriginPatterns[1] != "localhost:5173" {
		t.Fatalf("unexpected stripped origin patterns: %+v", customCfg.OriginPatterns)
	}
	if customCfg.WriteTimeout != 5*time.Second {
		t.Fatalf("expected out-of-range timeout to fall back to 5s, got %v", customCfg.WriteTimeout)
	}
}

func TestStaticCacheControlAndGzipMiddleware(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "static_test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer repo.Close()

	webDir := t.TempDir()
	imgDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(webDir, "assets", "tiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("<!doctype html><html><body>ok</body></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	jsBody := strings.Repeat("console.log('dts2d');", 32)
	if err := os.WriteFile(filepath.Join(webDir, "assets", "index-AbCd1234.js"), []byte(jsBody), 0o644); err != nil {
		t.Fatal(err)
	}
	pngStub := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0}
	if err := os.WriteFile(filepath.Join(webDir, "assets", "tiles", "ground.png"), pngStub, 0o644); err != nil {
		t.Fatal(err)
	}
	gifStub := []byte("GIF89a......")
	if err := os.WriteFile(filepath.Join(imgDir, "avatar.gif"), gifStub, 0o644); err != nil {
		t.Fatal(err)
	}

	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, imgDir, webDir)
	h := srv.Routes()

	// 1. Cache-Control on index.html, SPA fallback, hashed JS, non-hashed asset, and /img/
	cacheCases := []struct {
		path string
		want string
	}{
		{"/", "no-cache"},
		{"/dev", "no-cache"},
		{"/assets/index-AbCd1234.js", "public, max-age=31536000, immutable"},
		{"/assets/tiles/ground.png", "public, max-age=604800"},
		{"/img/avatar.gif", "public, max-age=604800"},
	}
	for _, tc := range cacheCases {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d", tc.path, rec.Code)
		}
		if got := rec.Header().Get("Cache-Control"); got != tc.want {
			t.Fatalf("GET %s Cache-Control expected %q, got %q", tc.path, tc.want, got)
		}
	}

	// 2. Gzip enabled for JSON API and hashed JS when Accept-Encoding: gzip
	reqAPI := httptest.NewRequest(http.MethodGet, "/api/config/summary", nil)
	reqAPI.Header.Set("Accept-Encoding", "gzip")
	recAPI := httptest.NewRecorder()
	h.ServeHTTP(recAPI, reqAPI)
	if recAPI.Code != http.StatusOK || recAPI.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected gzipped /api/config/summary, code=%d ce=%q", recAPI.Code, recAPI.Header().Get("Content-Encoding"))
	}
	grAPI, err := gzip.NewReader(recAPI.Body)
	if err != nil {
		t.Fatalf("gzip reader /api/config/summary: %v", err)
	}
	unzippedAPI, err := io.ReadAll(grAPI)
	_ = grAPI.Close()
	if err != nil || !strings.Contains(string(unzippedAPI), "mapCount") {
		t.Fatalf("gunzipped summary invalid: err=%v body=%q", err, string(unzippedAPI))
	}

	reqJS := httptest.NewRequest(http.MethodGet, "/assets/index-AbCd1234.js", nil)
	reqJS.Header.Set("Accept-Encoding", "gzip")
	recJS := httptest.NewRecorder()
	h.ServeHTTP(recJS, reqJS)
	if recJS.Code != http.StatusOK || recJS.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected gzipped JS, code=%d ce=%q", recJS.Code, recJS.Header().Get("Content-Encoding"))
	}
	lastMod := recJS.Header().Get("Last-Modified")
	grJS, err := gzip.NewReader(recJS.Body)
	if err != nil {
		t.Fatalf("gzip reader JS: %v", err)
	}
	unzippedJS, err := io.ReadAll(grJS)
	_ = grJS.Close()
	if err != nil || string(unzippedJS) != jsBody {
		t.Fatalf("gunzipped JS mismatch: err=%v", err)
	}

	// 3. Do NOT gzip pre-compressed .png even when Accept-Encoding: gzip
	reqPNG := httptest.NewRequest(http.MethodGet, "/assets/tiles/ground.png", nil)
	reqPNG.Header.Set("Accept-Encoding", "gzip")
	recPNG := httptest.NewRecorder()
	h.ServeHTTP(recPNG, reqPNG)
	if recPNG.Code != http.StatusOK || recPNG.Header().Get("Content-Encoding") != "" {
		t.Fatalf("expected uncompressed PNG, code=%d ce=%q", recPNG.Code, recPNG.Header().Get("Content-Encoding"))
	}

	// 4. HEAD and 304 Not Modified stay clean with empty body & no Content-Encoding
	reqHead := httptest.NewRequest(http.MethodHead, "/assets/index-AbCd1234.js", nil)
	reqHead.Header.Set("Accept-Encoding", "gzip")
	recHead := httptest.NewRecorder()
	h.ServeHTTP(recHead, reqHead)
	if recHead.Code != http.StatusOK || recHead.Header().Get("Content-Encoding") != "" || recHead.Body.Len() != 0 {
		t.Fatalf("HEAD should bypass gzip and send empty body: code=%d ce=%q len=%d",
			recHead.Code, recHead.Header().Get("Content-Encoding"), recHead.Body.Len())
	}

	if lastMod != "" {
		req304 := httptest.NewRequest(http.MethodGet, "/assets/index-AbCd1234.js", nil)
		req304.Header.Set("Accept-Encoding", "gzip")
		req304.Header.Set("If-Modified-Since", lastMod)
		rec304 := httptest.NewRecorder()
		h.ServeHTTP(rec304, req304)
		if rec304.Code != http.StatusNotModified || rec304.Header().Get("Content-Encoding") != "" || rec304.Body.Len() != 0 {
			t.Fatalf("304 should not be gzipped: code=%d ce=%q len=%d",
				rec304.Code, rec304.Header().Get("Content-Encoding"), rec304.Body.Len())
		}
	}
}

func TestWSCompressionAndOriginPolicy(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gd, err := config.LoadAll(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	repo, err := store.OpenSQLite(ctx, filepath.Join(t.TempDir(), "ws_policy_test.db"))
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer repo.Close()

	t.Setenv("DTS2D_WS_COMPRESSION", "context")
	t.Setenv("DTS2D_WS_ORIGINS", "allowed.example.com")
	rooms := engine.NewRoomManager(ctx, gd, repo)
	srv := lobby.NewServer(gd, repo, rooms, "", "")
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?roomId=room-1&name=wsCompressTester&club=2"

	// 1. Disallowed origin should be rejected
	badHdr := http.Header{}
	badHdr.Set("Origin", "https://evil.example.com")
	if cBad, _, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{HTTPHeader: badHdr}); err == nil {
		_ = cBad.CloseNow()
		t.Fatalf("expected WS dial with disallowed origin to fail")
	}

	// 2. Allowed origin succeeds and negotiates permessage-deflate compression
	goodHdr := http.Header{}
	goodHdr.Set("Origin", "https://allowed.example.com")
	cGood, resp, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{
		HTTPHeader:      goodHdr,
		CompressionMode: websocket.CompressionContextTakeover,
	})
	if err != nil {
		t.Fatalf("expected WS dial with allowed origin to succeed: %v", err)
	}
	defer cGood.Close(websocket.StatusNormalClosure, "done")

	if ext := resp.Header.Get("Sec-WebSocket-Extensions"); !strings.Contains(ext, "permessage-deflate") {
		t.Fatalf("expected permessage-deflate negotiation, got Sec-WebSocket-Extensions=%q", ext)
	}

	actorID, _, _ := readWelcomeMsg(ctx, t, cGood)
	if actorID == 0 {
		t.Fatalf("expected non-zero actorID from compressed WS welcome")
	}
}
