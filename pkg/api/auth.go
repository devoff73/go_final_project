package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// passwordEnv — переменная окружения с паролем. Пустое значение отключает аутентификацию.
	passwordEnv = "TODO_PASSWORD"
	// tokenCookie — имя куки, в которой фронтенд хранит токен.
	tokenCookie = "token"
	// tokenTTL — срок жизни токена (совпадает со сроком жизни куки на фронтенде).
	tokenTTL = 8 * time.Hour
)

// claims — полезная нагрузка JWT-токена.
type claims struct {
	// PasswordHash — хэш пароля, для которого выдан токен.
	// После смены пароля старые токены перестают быть валидными.
	PasswordHash string `json:"pwd"`
	jwt.RegisteredClaims
}

// signinRequest — тело запроса /api/signin.
type signinRequest struct {
	Password string `json:"password"`
}

// password возвращает пароль из переменной окружения.
func password() string {
	return os.Getenv(passwordEnv)
}

// passwordHash возвращает SHA-256 хэш пароля в виде hex-строки.
func passwordHash(pass string) string {
	sum := sha256.Sum256([]byte(pass))
	return hex.EncodeToString(sum[:])
}

// newToken создаёт JWT-токен для пароля pass, подписанный этим же паролем.
func newToken(pass string) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		PasswordHash: passwordHash(pass),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
		},
	})
	return token.SignedString([]byte(pass))
}

// validToken проверяет подпись, срок действия токена и соответствие текущему паролю.
func validToken(tokenString, pass string) error {
	var c claims
	_, err := jwt.ParseWithClaims(tokenString, &c,
		func(*jwt.Token) (any, error) { return []byte(pass), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare([]byte(c.PasswordHash), []byte(passwordHash(pass))) != 1 {
		return errors.New("токен выдан для другого пароля")
	}
	return nil
}

// signinHandler обрабатывает POST /api/signin — проверяет пароль и возвращает токен.
// Возвращает {"token":"<JWT>"} или {"error":"<текст ошибки>"}.
func signinHandler(w http.ResponseWriter, r *http.Request) {
	pass := password()
	if pass == "" {
		writeError(w, http.StatusBadRequest, "аутентификация не настроена")
		return
	}

	var req signinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("ошибка десериализации JSON: %v", err))
		return
	}

	if subtle.ConstantTimeCompare([]byte(req.Password), []byte(pass)) != 1 {
		writeError(w, http.StatusUnauthorized, "неверный пароль")
		return
	}

	token, err := newToken(pass)
	if err != nil {
		log.Printf("создание токена: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать токен")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

// auth — middleware, которое пропускает запрос дальше, только если
// в куке token передан валидный токен. Если пароль не задан, проверка не выполняется.
func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pass := password()
		if pass != "" {
			cookie, err := r.Cookie(tokenCookie)
			if err != nil || validToken(cookie.Value, pass) != nil {
				writeError(w, http.StatusUnauthorized, "требуется аутентификация")
				return
			}
		}
		next(w, r)
	}
}
