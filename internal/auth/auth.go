// Package auth signs in with a Microsoft account and gets a Minecraft token:
// MSA (device code) → Xbox Live → XSTS → Minecraft services → entitlements → profile.
// Tokens are never logged or put in error messages.
package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/httpx"
)

// Endpoints (variables so tests can point them at a fake server).
var (
	MSABase      = "https://login.microsoftonline.com/consumers/oauth2/v2.0"
	XboxAuthURL  = "https://user.auth.xboxlive.com/user/authenticate"
	XSTSURL      = "https://xsts.auth.xboxlive.com/xsts/authorize"
	MinecraftAPI = "https://api.minecraftservices.com"
)

// Scope asked from Microsoft.
const Scope = "XboxLive.signin offline_access"

// ErrNoClientID means the Azure client ID is not set in Settings.
var ErrNoClientID = errors.New("set the Azure client ID in Settings first")

// ErrNotOwned means the account does not own Minecraft: Java Edition.
var ErrNotOwned = errors.New("this Microsoft account does not own Minecraft: Java Edition")

// ErrPending is returned while the user has not finished the device-code sign-in.
var ErrPending = errors.New("authorization pending")

// DeviceCode is what the user types at the verification page.
type DeviceCode struct {
	UserCode        string `json:"userCode"`
	VerificationURI string `json:"verificationUri"`
	Message         string `json:"message"`
	ExpiresIn       int    `json:"expiresIn"`
	Interval        int    `json:"interval"`
	deviceCode      string
}

// MSToken is a Microsoft OAuth token.
type MSToken struct {
	AccessToken  string
	RefreshToken string
	Expires      time.Time
}

// Skin of a profile.
type Skin struct {
	ID      string `json:"id"`
	State   string `json:"state"` // ACTIVE / INACTIVE
	URL     string `json:"url"`
	Variant string `json:"variant"` // CLASSIC / SLIM
}

// Cape of a profile.
type Cape struct {
	ID    string `json:"id"`
	State string `json:"state"`
	URL   string `json:"url"`
	Alias string `json:"alias"`
}

// Profile is the Minecraft profile.
type Profile struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Skins []Skin `json:"skins"`
	Capes []Cape `json:"capes"`
}

// Session is a signed-in account, ready to launch the game.
type Session struct {
	Profile        Profile   `json:"profile"`
	XUID           string    `json:"xuid"`
	MinecraftToken string    `json:"minecraftToken"`
	MinecraftUntil time.Time `json:"minecraftUntil"`
	RefreshToken   string    `json:"refreshToken"`
}

// Valid reports whether the Minecraft token can still be used for a while.
func (s *Session) Valid() bool {
	return s != nil && s.MinecraftToken != "" && time.Until(s.MinecraftUntil) > 10*time.Minute
}

// apiError hides token-bearing bodies; it only keeps the status and a short code.
type apiError struct {
	Step   string
	Status int
	Code   string
	// Message is the service's own short explanation (Mojang's "errorMessage"), never a token.
	Message string
}

func (e *apiError) Error() string {
	s := fmt.Sprintf("%s failed (%d)", e.Step, e.Status)
	if e.Code != "" {
		s = fmt.Sprintf("%s failed (%d: %s)", e.Step, e.Status, e.Code)
	}
	if e.Message != "" {
		s += ": " + e.Message
	}
	return s
}

func doJSON(ctx context.Context, step, method, u string, headers map[string]string, body io.Reader, contentType string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", httpx.UserAgent)
	req.Header.Set("Accept", "application/json")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpx.Client.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", step, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var e struct {
			Error string `json:"error"`
			XErr  int64  `json:"XErr"`
			Err   string `json:"errorMessage"`
		}
		_ = json.Unmarshal(b, &e)
		code := e.Error
		if e.XErr != 0 {
			code = fmt.Sprint(e.XErr)
		}
		msg := e.Err
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return &apiError{Step: step, Status: resp.StatusCode, Code: code, Message: msg}
	}
	if out == nil || len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, out)
}

func postForm(ctx context.Context, step, u string, form url.Values, out any) error {
	return doJSON(ctx, step, http.MethodPost, u, nil, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded", out)
}

func postJSON(ctx context.Context, step, u string, headers map[string]string, payload, out any) error {
	b, _ := json.Marshal(payload)
	return doJSON(ctx, step, http.MethodPost, u, headers, bytes.NewReader(b), "application/json", out)
}

// StartDeviceCode asks Microsoft for a code the user enters at microsoft.com/link.
func StartDeviceCode(ctx context.Context, clientID string) (*DeviceCode, error) {
	if strings.TrimSpace(clientID) == "" {
		return nil, ErrNoClientID
	}
	var r struct {
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURI string `json:"verification_uri"`
		ExpiresIn       int    `json:"expires_in"`
		Interval        int    `json:"interval"`
		Message         string `json:"message"`
	}
	if err := postForm(ctx, "Microsoft device code", MSABase+"/devicecode", url.Values{"client_id": {clientID}, "scope": {Scope}}, &r); err != nil {
		return nil, err
	}
	if r.Interval <= 0 {
		r.Interval = 5
	}
	return &DeviceCode{UserCode: r.UserCode, VerificationURI: r.VerificationURI, Message: r.Message,
		ExpiresIn: r.ExpiresIn, Interval: r.Interval, deviceCode: r.DeviceCode}, nil
}

type tokenResp struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

func (t tokenResp) token() *MSToken {
	return &MSToken{AccessToken: t.AccessToken, RefreshToken: t.RefreshToken, Expires: time.Now().Add(time.Duration(t.ExpiresIn) * time.Second)}
}

// PollDeviceCode waits until the user finishes signing in (or the code expires).
func PollDeviceCode(ctx context.Context, clientID string, dc *DeviceCode) (*MSToken, error) {
	deadline := time.Now().Add(time.Duration(dc.ExpiresIn) * time.Second)
	interval := time.Duration(dc.Interval) * time.Second
	for {
		var t tokenResp
		err := postForm(ctx, "Microsoft sign-in", MSABase+"/token", url.Values{
			"client_id":   {clientID},
			"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
			"device_code": {dc.deviceCode},
		}, &t)
		if err == nil {
			return t.token(), nil
		}
		var ae *apiError
		if !errors.As(err, &ae) {
			return nil, err
		}
		switch ae.Code {
		case "authorization_pending":
		case "slow_down":
			interval += 5 * time.Second
		case "authorization_declined":
			return nil, errors.New("sign-in was cancelled")
		case "expired_token":
			return nil, errors.New("the code expired, try again")
		default:
			return nil, err
		}
		if time.Now().After(deadline) {
			return nil, errors.New("the code expired, try again")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}
	}
}

// Refresh gets a new Microsoft token from a refresh token.
func Refresh(ctx context.Context, clientID, refreshToken string) (*MSToken, error) {
	if strings.TrimSpace(clientID) == "" {
		return nil, ErrNoClientID
	}
	var t tokenResp
	err := postForm(ctx, "Microsoft refresh", MSABase+"/token", url.Values{
		"client_id":     {clientID},
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"scope":         {Scope},
	}, &t)
	if err != nil {
		return nil, err
	}
	return t.token(), nil
}

// xstsMessage turns known XSTS error codes into plain advice.
func xstsMessage(code string) string {
	switch code {
	case "2148916233":
		return "this Microsoft account has no Xbox profile: sign in once at xbox.com, then try again"
	case "2148916235":
		return "Xbox Live is not available in your country"
	case "2148916236", "2148916237":
		return "this account needs adult verification on xbox.com"
	case "2148916238":
		return "this is a child account: an adult must add it to a Microsoft family first"
	}
	return ""
}

// Minecraft turns a Microsoft token into a full session (checks ownership and loads the profile).
func Minecraft(ctx context.Context, ms *MSToken) (*Session, error) {
	var xbl struct {
		Token         string `json:"Token"`
		DisplayClaims struct {
			XUI []struct {
				UHS string `json:"uhs"`
			} `json:"xui"`
		} `json:"DisplayClaims"`
	}
	err := postJSON(ctx, "Xbox Live sign-in", XboxAuthURL, nil, map[string]any{
		"Properties":   map[string]any{"AuthMethod": "RPS", "SiteName": "user.auth.xboxlive.com", "RpsTicket": "d=" + ms.AccessToken},
		"RelyingParty": "http://auth.xboxlive.com",
		"TokenType":    "JWT",
	}, &xbl)
	if err != nil {
		return nil, err
	}
	if len(xbl.DisplayClaims.XUI) == 0 {
		return nil, errors.New("Xbox Live sign-in returned no user")
	}
	uhs := xbl.DisplayClaims.XUI[0].UHS

	var xsts struct {
		Token         string `json:"Token"`
		DisplayClaims struct {
			XUI []struct {
				XID string `json:"xid"`
			} `json:"xui"`
		} `json:"DisplayClaims"`
	}
	err = postJSON(ctx, "Xbox security token", XSTSURL, nil, map[string]any{
		"Properties":   map[string]any{"SandboxId": "RETAIL", "UserTokens": []string{xbl.Token}},
		"RelyingParty": "rp://api.minecraftservices.com/",
		"TokenType":    "JWT",
	}, &xsts)
	if err != nil {
		var ae *apiError
		if errors.As(err, &ae) {
			if m := xstsMessage(ae.Code); m != "" {
				return nil, errors.New(m)
			}
		}
		return nil, err
	}
	xuid := ""
	if len(xsts.DisplayClaims.XUI) > 0 {
		xuid = xsts.DisplayClaims.XUI[0].XID
	}

	var mc struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	err = postJSON(ctx, "Minecraft sign-in", MinecraftAPI+"/authentication/login_with_xbox", nil,
		map[string]string{"identityToken": "XBL3.0 x=" + uhs + ";" + xsts.Token}, &mc)
	if err != nil {
		var ae *apiError
		if errors.As(err, &ae) && ae.Status == http.StatusForbidden {
			return nil, errors.New("Minecraft services refused the sign-in: Nexo's app is still waiting for Mojang's approval")
		}
		return nil, err
	}
	s := &Session{XUID: xuid, MinecraftToken: mc.AccessToken, RefreshToken: ms.RefreshToken,
		MinecraftUntil: time.Now().Add(time.Duration(mc.ExpiresIn) * time.Second)}

	owned, err := OwnsGame(ctx, s.MinecraftToken)
	if err != nil {
		return nil, err
	}
	if !owned {
		return nil, ErrNotOwned
	}
	p, err := GetProfile(ctx, s.MinecraftToken)
	if err != nil {
		return nil, err
	}
	s.Profile = *p
	return s, nil
}

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

// OwnsGame checks the store entitlements for Minecraft: Java Edition.
func OwnsGame(ctx context.Context, token string) (bool, error) {
	var r struct {
		Items []struct {
			Name string `json:"name"`
		} `json:"items"`
	}
	if err := doJSON(ctx, "Minecraft ownership check", http.MethodGet, MinecraftAPI+"/entitlements/mcstore", bearer(token), nil, "", &r); err != nil {
		return false, err
	}
	for _, it := range r.Items {
		if it.Name == "game_minecraft" || it.Name == "product_minecraft" {
			return true, nil
		}
	}
	return false, nil
}

// GetProfile loads the player's name, UUID, skins and capes.
func GetProfile(ctx context.Context, token string) (*Profile, error) {
	var p Profile
	if err := doJSON(ctx, "Minecraft profile", http.MethodGet, MinecraftAPI+"/minecraft/profile", bearer(token), nil, "", &p); err != nil {
		var ae *apiError
		if errors.As(err, &ae) && ae.Status == http.StatusNotFound {
			return nil, errors.New("this account has no Minecraft profile yet: open the official launcher once to pick a name")
		}
		return nil, err
	}
	return &p, nil
}

// UploadSkin sets a new skin from a PNG file. variant is "classic" or "slim".
func UploadSkin(ctx context.Context, token, pngPath, variant string) (*Profile, error) {
	if variant != "slim" {
		variant = "classic"
	}
	data, err := os.ReadFile(pngPath)
	if err != nil {
		return nil, err
	}
	if err := CheckSkin(data); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("variant", variant)
	// Mojang wants the file part marked as a PNG (CreateFormFile would say octet-stream).
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, strings.ReplaceAll(filepath.Base(pngPath), `"`, "")))
	h.Set("Content-Type", "image/png")
	fw, err := mw.CreatePart(h)
	if err != nil {
		return nil, err
	}
	fw.Write(data)
	mw.Close()
	var p Profile
	if err := doJSON(ctx, "Skin upload", http.MethodPost, MinecraftAPI+"/minecraft/profile/skins", bearer(token), &buf, mw.FormDataContentType(), &p); err != nil {
		return nil, err
	}
	return fresh(ctx, token, &p)
}

// CheckSkin makes sure the file is a PNG skin Minecraft accepts (64x64, or the old 64x32).
func CheckSkin(data []byte) error {
	if len(data) < 8 || !bytes.Equal(data[:8], []byte("\x89PNG\r\n\x1a\n")) {
		return errors.New("the skin must be a PNG image")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return errors.New("the skin PNG could not be read")
	}
	if cfg.Width != 64 || (cfg.Height != 64 && cfg.Height != 32) {
		return fmt.Errorf("a skin must be 64×64 pixels (this image is %d×%d)", cfg.Width, cfg.Height)
	}
	return nil
}

// fresh returns p, or reloads the profile when the service answered without one.
func fresh(ctx context.Context, token string, p *Profile) (*Profile, error) {
	if p != nil && p.ID != "" {
		return p, nil
	}
	return GetProfile(ctx, token)
}

// ResetSkin goes back to the default skin.
func ResetSkin(ctx context.Context, token string) (*Profile, error) {
	var p Profile
	if err := doJSON(ctx, "Skin reset", http.MethodDelete, MinecraftAPI+"/minecraft/profile/skins/active", bearer(token), nil, "", &p); err != nil {
		return nil, err
	}
	return fresh(ctx, token, &p)
}

// SetCape shows a cape the player owns; an empty id hides the cape.
func SetCape(ctx context.Context, token, capeID string) (*Profile, error) {
	var p Profile
	var err error
	if capeID == "" {
		err = doJSON(ctx, "Hide cape", http.MethodDelete, MinecraftAPI+"/minecraft/profile/capes/active", bearer(token), nil, "", &p)
	} else {
		err = postJSONMethod(ctx, "Show cape", http.MethodPut, MinecraftAPI+"/minecraft/profile/capes/active", bearer(token), map[string]string{"capeId": capeID}, &p)
	}
	if err != nil {
		return nil, err
	}
	return fresh(ctx, token, &p)
}

func postJSONMethod(ctx context.Context, step, method, u string, headers map[string]string, payload, out any) error {
	b, _ := json.Marshal(payload)
	return doJSON(ctx, step, method, u, headers, bytes.NewReader(b), "application/json", out)
}
