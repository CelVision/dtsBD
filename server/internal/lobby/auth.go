package lobby

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"dts2d/internal/store"
)

const (
	passwordRounds = 10000
	tokenTTL       = 7 * 24 * time.Hour
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,24}$`)

type TokenClaims struct {
	UserID   int64  `json:"uid"`
	Username string `json:"usr"`
	Role     string `json:"role"`
	Exp      int64  `json:"exp"`
}

type AuthService struct {
	repo      store.Repository
	secret    []byte
	ephemeral bool
}

func NewAuthService(repo store.Repository, secret []byte) *AuthService {
	ephemeral := false
	if len(secret) == 0 {
		if env := strings.TrimSpace(os.Getenv("DTS2D_AUTH_SECRET")); env != "" {
			secret = []byte(env)
		} else {
			secret = make([]byte, 32)
			_, _ = rand.Read(secret)
			ephemeral = true
		}
	}
	return &AuthService{
		repo:      repo,
		secret:    append([]byte(nil), secret...),
		ephemeral: ephemeral,
	}
}

func (a *AuthService) IsEphemeralSecret() bool {
	if a == nil {
		return true
	}
	return a.ephemeral
}

func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	digest := deriveDigest([]byte(password), salt, passwordRounds)
	return fmt.Sprintf("hmac-sha256:%d:%s:%s", passwordRounds, hex.EncodeToString(salt), hex.EncodeToString(digest)), nil
}

func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, ":")
	if len(parts) != 4 || parts[0] != "hmac-sha256" {
		return false
	}
	salt, err := hex.DecodeString(parts[2])
	if err != nil {
		return false
	}
	expected, err := hex.DecodeString(parts[3])
	if err != nil {
		return false
	}
	actual := deriveDigest([]byte(password), salt, passwordRounds)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func deriveDigest(password, salt []byte, rounds int) []byte {
	mac := hmac.New(sha256.New, salt)
	mac.Write(password)
	cur := mac.Sum(nil)
	for i := 1; i < rounds; i++ {
		step := hmac.New(sha256.New, salt)
		step.Write(cur)
		cur = step.Sum(nil)
	}
	return cur
}

func (a *AuthService) SignToken(u *store.User) (string, error) {
	claims := TokenClaims{
		UserID:   u.ID,
		Username: u.Username,
		Role:     u.Role,
		Exp:      time.Now().UTC().Add(tokenTTL).Unix(),
	}
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadBytes)
	sig := a.signHMAC([]byte(payloadB64))
	return payloadB64 + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

func (a *AuthService) ParseToken(token string) (*TokenClaims, error) {
	token = strings.TrimSpace(token)
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, errors.New("invalid token format")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("invalid token signature encoding")
	}
	expected := a.signHMAC([]byte(parts[0]))
	if !hmac.Equal(sig, expected) {
		return nil, errors.New("invalid token signature")
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, errors.New("invalid token payload")
	}
	var claims TokenClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, errors.New("malformed token claims")
	}
	if time.Now().UTC().Unix() > claims.Exp {
		return nil, errors.New("token expired")
	}
	return &claims, nil
}

func (a *AuthService) signHMAC(data []byte) []byte {
	mac := hmac.New(sha256.New, a.secret)
	mac.Write(data)
	return mac.Sum(nil)
}

func extractRawToken(r *http.Request) string {
	authHdr := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(authHdr) > 7 && strings.EqualFold(authHdr[:7], "Bearer ") {
		return strings.TrimSpace(authHdr[7:])
	}
	return strings.TrimSpace(r.URL.Query().Get("token"))
}

func (a *AuthService) ExtractUser(r *http.Request) (*store.User, error) {
	if a == nil || a.repo == nil {
		return nil, errors.New("auth service unavailable")
	}
	raw := extractRawToken(r)
	if raw == "" {
		return nil, errors.New("missing token")
	}
	claims, err := a.ParseToken(raw)
	if err != nil {
		return nil, err
	}
	u, err := a.repo.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var req struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		DisplayName string `json:"displayName"`
		Avatar      string `json:"avatar"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if !usernamePattern.MatchString(req.Username) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "用户名需为 3~24 位字母、数字、下划线或连字符"})
		return
	}
	if len(req.Password) < 4 || len(req.Password) > 72 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "密码长度需在 4~72 位之间"})
		return
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = req.Username
	}
	avatar := strings.TrimSpace(req.Avatar)
	if avatar == "" {
		avatar = "f_0.gif"
	}

	if _, err := s.Store.GetUserByUsername(r.Context(), req.Username); err == nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "该用户名已被注册"})
		return
	} else if !errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "查询账号失败"})
		return
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "密码加密失败"})
		return
	}

	role := "player"
	if cnt, err := s.Store.CountUsers(r.Context()); err == nil && cnt == 0 {
		role = "admin"
	}

	user, err := s.Store.CreateUserWithMeta(r.Context(), req.Username, hash, displayName, role, avatar)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "创建账号失败"})
		return
	}
	token, err := s.Auth.SignToken(user)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "签发会话令牌失败"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"token": token,
		"user":  user,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
		return
	}
	user, err := s.Store.GetUserByUsername(r.Context(), strings.TrimSpace(req.Username))
	if err != nil || !VerifyPassword(req.Password, user.PasswordHash) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "用户名或密码错误"})
		return
	}
	token, err := s.Auth.SignToken(user)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "签发会话令牌失败"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  user,
	})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "未登录或令牌已失效"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	user, err := s.Auth.ExtractUser(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "未登录或令牌已失效"})
		return
	}
	var req struct {
		DisplayName string `json:"displayName"`
		Avatar      string `json:"avatar"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式错误"})
		return
	}
	dn := strings.TrimSpace(req.DisplayName)
	if dn == "" {
		dn = user.DisplayName
	}
	av := strings.TrimSpace(req.Avatar)
	if av == "" {
		av = user.Avatar
	}
	if err := s.Store.UpdateUserProfile(r.Context(), user.ID, dn, av); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "保存资料失败"})
		return
	}
	updated, _ := s.Store.GetUserByID(r.Context(), user.ID)
	writeJSON(w, http.StatusOK, map[string]any{"user": updated})
}
