package auth

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fake struct {
	srv      *httptest.Server
	polls    atomic.Int32
	owned    bool
	xstsXErr int64
	gotSkin  string
}

func newFake(t *testing.T) *fake {
	f := &fake{owned: true}
	mux := http.NewServeMux()
	mux.HandleFunc("/msa/devicecode", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("client_id") != "client" || r.Form.Get("scope") != Scope {
			t.Errorf("devicecode form %v", r.Form)
		}
		json.NewEncoder(w).Encode(map[string]any{"device_code": "dev", "user_code": "ABCD-1234", "verification_uri": "https://microsoft.com/link", "expires_in": 60, "interval": 1})
	})
	mux.HandleFunc("/msa/token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("grant_type") == "refresh_token" {
			json.NewEncoder(w).Encode(map[string]any{"access_token": "ms2", "refresh_token": "r2", "expires_in": 3600})
			return
		}
		if f.polls.Add(1) < 2 {
			w.WriteHeader(400)
			w.Write([]byte(`{"error":"authorization_pending"}`))
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"access_token": "ms", "refresh_token": "r1", "expires_in": 3600})
	})
	mux.HandleFunc("/xbl", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		if body["Properties"].(map[string]any)["RpsTicket"] != "d=ms" {
			t.Errorf("rps ticket %v", body)
		}
		w.Write([]byte(`{"Token":"xbl","DisplayClaims":{"xui":[{"uhs":"UHS"}]}}`))
	})
	mux.HandleFunc("/xsts", func(w http.ResponseWriter, r *http.Request) {
		if f.xstsXErr != 0 {
			w.WriteHeader(401)
			json.NewEncoder(w).Encode(map[string]any{"XErr": f.xstsXErr})
			return
		}
		w.Write([]byte(`{"Token":"xsts","DisplayClaims":{"xui":[{"xid":"123","uhs":"UHS"}]}}`))
	})
	mux.HandleFunc("/mc/authentication/login_with_xbox", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["identityToken"] != "XBL3.0 x=UHS;xsts" {
			t.Errorf("identity %v", body)
		}
		w.Write([]byte(`{"access_token":"mctoken","expires_in":86400}`))
	})
	mux.HandleFunc("/mc/entitlements/mcstore", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer mctoken" {
			w.WriteHeader(401)
			return
		}
		if f.owned {
			w.Write([]byte(`{"items":[{"name":"product_minecraft"},{"name":"game_minecraft"}]}`))
		} else {
			w.Write([]byte(`{"items":[]}`))
		}
	})
	mux.HandleFunc("/mc/minecraft/profile", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":"uuid","name":"Steve","skins":[{"id":"s","state":"ACTIVE","url":"http://x","variant":"CLASSIC"}],"capes":[]}`))
	})
	mux.HandleFunc("/mc/minecraft/profile/skins", func(w http.ResponseWriter, r *http.Request) {
		_, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		mr := multipart.NewReader(r.Body, params["boundary"])
		for {
			p, err := mr.NextPart()
			if err != nil {
				break
			}
			b, _ := io.ReadAll(p)
			if p.FormName() == "variant" {
				f.gotSkin = string(b)
			}
		}
		w.Write([]byte(`{"id":"uuid","name":"Steve","skins":[],"capes":[]}`))
	})
	mux.HandleFunc("/mc/minecraft/profile/capes/active", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut && r.Method != http.MethodDelete {
			t.Errorf("method %s", r.Method)
		}
		w.Write([]byte(`{"id":"uuid","name":"Steve"}`))
	})
	f.srv = httptest.NewServer(mux)
	MSABase, XboxAuthURL, XSTSURL, MinecraftAPI = f.srv.URL+"/msa", f.srv.URL+"/xbl", f.srv.URL+"/xsts", f.srv.URL+"/mc"
	t.Cleanup(f.srv.Close)
	return f
}

func TestDeviceCodeFlow(t *testing.T) {
	newFake(t)
	ctx := context.Background()
	if _, err := StartDeviceCode(ctx, " "); err != ErrNoClientID {
		t.Errorf("want ErrNoClientID, got %v", err)
	}
	dc, err := StartDeviceCode(ctx, "client")
	if err != nil || dc.UserCode != "ABCD-1234" {
		t.Fatalf("%+v %v", dc, err)
	}
	ms, err := PollDeviceCode(ctx, "client", dc)
	if err != nil || ms.AccessToken != "ms" || ms.RefreshToken != "r1" {
		t.Fatalf("%+v %v", ms, err)
	}
	s, err := Minecraft(ctx, ms)
	if err != nil {
		t.Fatal(err)
	}
	if s.Profile.Name != "Steve" || s.XUID != "123" || s.MinecraftToken != "mctoken" || !s.Valid() || s.RefreshToken != "r1" {
		t.Errorf("session %+v", s)
	}
	ms2, err := Refresh(ctx, "client", "r1")
	if err != nil || ms2.AccessToken != "ms2" {
		t.Errorf("refresh %+v %v", ms2, err)
	}
}

func TestNotOwnedAndXboxErrors(t *testing.T) {
	f := newFake(t)
	f.owned = false
	if _, err := Minecraft(context.Background(), &MSToken{AccessToken: "ms"}); err != ErrNotOwned {
		t.Errorf("want ErrNotOwned, got %v", err)
	}
	f.xstsXErr = 2148916233
	_, err := Minecraft(context.Background(), &MSToken{AccessToken: "ms"})
	if err == nil || !strings.Contains(err.Error(), "Xbox profile") {
		t.Errorf("xsts error: %v", err)
	}
}

func TestErrorsNeverContainTokens(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		w.Write([]byte(`{"error":"boom","access_token":"SECRET"}`))
	}))
	defer srv.Close()
	MinecraftAPI = srv.URL
	_, err := GetProfile(context.Background(), "SECRET")
	if err == nil || strings.Contains(err.Error(), "SECRET") {
		t.Errorf("error leaks token: %v", err)
	}
}

func TestSkinsAndCapes(t *testing.T) {
	f := newFake(t)
	dir := t.TempDir()
	png := filepath.Join(dir, "skin.png")
	os.WriteFile(png, []byte("\x89PNG\r\n\x1a\nrest"), 0o644)
	if _, err := UploadSkin(context.Background(), "mctoken", png, "slim"); err != nil {
		t.Fatal(err)
	}
	if f.gotSkin != "slim" {
		t.Errorf("variant %q", f.gotSkin)
	}
	bad := filepath.Join(dir, "x.png")
	os.WriteFile(bad, []byte("GIF89a"), 0o644)
	if _, err := UploadSkin(context.Background(), "mctoken", bad, "classic"); err == nil {
		t.Error("non-PNG accepted")
	}
	if _, err := SetCape(context.Background(), "mctoken", "cape1"); err != nil {
		t.Error(err)
	}
	if _, err := SetCape(context.Background(), "mctoken", ""); err != nil {
		t.Error(err)
	}
}

func TestStoreEncrypted(t *testing.T) {
	st := Store{Path: filepath.Join(t.TempDir(), "account.dat")}
	if s, err := st.Load(); s != nil || err != nil {
		t.Fatalf("empty store: %v %v", s, err)
	}
	in := &Session{Profile: Profile{Name: "Steve"}, MinecraftToken: "TOKEN-xyz", RefreshToken: "REFRESH-abc", MinecraftUntil: time.Now().Add(time.Hour)}
	if err := st.Save(in); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(st.Path)
	if strings.Contains(string(raw), "REFRESH-abc") || strings.Contains(string(raw), "TOKEN-xyz") {
		t.Error("tokens stored in plain text")
	}
	out, err := st.Load()
	if err != nil || out.RefreshToken != "REFRESH-abc" || out.Profile.Name != "Steve" {
		t.Errorf("load %+v %v", out, err)
	}
	st.Clear()
	if s, _ := st.Load(); s != nil {
		t.Error("clear failed")
	}
}
