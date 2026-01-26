package hybridsystem

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// claims
type Claims struct {
	Email     string `json:"email"`
	Tokentype string `json:"token_type"`
	jwt.RegisteredClaims
}

// credentails
type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

var SecretKey []byte

// access and refresh token TTL
const (
	accessTokenTTL  = 15 * time.Minute
	refreshtokenTTL = 7 * 24 * time.Hour
)

// Generate access token
func GenerateAccessToken(email string) (string, error) {
	claims := &Claims{
		Email:     email,
		Tokentype: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(SecretKey)
}

// Generate Refresh token
func GenerateRefreshToken(email string) (string, error) {
	claims := &Claims{
		Email:     email,
		Tokentype: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(refreshtokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(SecretKey)
}

// Set access cookies
func SetAccessCookies(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    token,
		HttpOnly: true,
		Secure:   false,
		Path:     "/",
		Expires:  time.Now().Add(accessTokenTTL),
		SameSite: http.SameSiteStrictMode,
	})
}

// Set refresh cookies
func SetRefreshCookies(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    token,
		HttpOnly: true,
		Secure:   false,
		Path:     "/",
		Expires:  time.Now().Add(refreshtokenTTL),
		SameSite: http.SameSiteStrictMode,
	})
}

// Clear access cookies
func ClearAccessCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    "",
		HttpOnly: true,
		Path:     "/",
		Expires:  time.Now().Add(-time.Hour),
	})
}

// Validation
func Validation(tokenstr string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenstr, claims, func(t *jwt.Token) (interface{}, error) {
		return SecretKey, nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("Token not valid ")
	}
	return claims, nil
}

// Login
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var creds Credentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		http.Error(w, "failed to decode response", http.StatusInternalServerError)
		return
	}
	if creds.Email != "akashpaul@gmail.com" || creds.Password != "Akash@123" {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	accesstoken, _ := GenerateAccessToken(creds.Email)
	refresntoken, _ := GenerateAccessToken(creds.Email)

	SetAccessCookies(w, accesstoken)
	SetRefreshCookies(w, refresntoken)

	json.NewEncoder(w).Encode(map[string]string{"message": "Login succesfull!"})
}

// Refresh
func RefreshHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("Refresh_token")
	if err != nil {
		http.Error(w, "refresh token missing", http.StatusUnauthorized)
		return
	}
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(cookie.Value, claims, func(t *jwt.Token) (interface{}, error) {
		return SecretKey, nil
	})
	if err != nil || !token.Valid {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	if claims.Tokentype != "refresh" {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}
	NewAccesstoken, _ := GenerateAccessToken(claims.Email)

	SetAccessCookies(w, NewAccesstoken)

	json.NewEncoder(w).Encode(map[string]string{"message": "new access token issued via refresh token", "access_token": NewAccesstoken})
}

// JWTMiddleware
func JWTMideleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("access_token")
		if err != nil {
			http.Error(w, "access token missing", http.StatusUnauthorized)
			return
		}
		tokenstr := cookie.Value

		claims, err := Validation(tokenstr)
		if err != nil {
			http.Error(w, "invalid or expired JWT cookie", http.StatusUnauthorized)
			return
		}
		if claims.Tokentype != "access" {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		r.Header.Set("X-User-Email", claims.Email)

		next.ServeHTTP(w, r)
	})
}

// Logout
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	ClearAccessCookies(w)

	json.NewEncoder(w).Encode(map[string]string{"message": "Logout succesful!"})
}
