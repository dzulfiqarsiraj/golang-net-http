package utils

import (
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

// Mengambil nilai variabel lingkungan JWT_SECRET (misalnya dari file .env)
// Disimpan sebagai slice byte, karena JWT butuh kunci dalam bentuk byte
var JWTSecret = []byte(os.Getenv("JWT_SECRET"))

func ExtractToken(r *http.Request) (string, error) {
	// Ambil token dari Header Request
	bearerToken := r.Header.Get("Authorization")

	// Pengecekkan jika bearer token tidak ada isinya
	if bearerToken == "" {
		return "", errors.New("Missing authorization header")
	}

	// Harapkan format: "Bearer <token>"
	// Memisahkan string dengan delimiter " "
	parts := strings.Split(bearerToken, " ")

	// Pengecekkan jika panjang parts tidak sama dengan 2 karena parts seharusnya menjadi ["Bearer","<token>"], artinya parts[0] harus berisi Bearer
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", errors.New("invalid authorization header format")
	}

	// Kembalikan string token
	return parts[1], nil
}

// Verifikasi token melalui login
func VerifyToken(tokenStr string) (*jwt.Token, error) {
	// Coba muat .env jika ada
	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(); err != nil {
			log.Print("Error loading .env file")
		}
	}

	// Cek apakah JWT_SECRET sudah di-set
	if len(JWTSecret) == 0 {
		log.Print("JWT_SECRET is not set in .env")
	}

	// Parse dan verifikasi token
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		// Pastikan algoritma signing sesuai (HS256) (HMAC-SHA256)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return JWTSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return token, nil
}

// Membuat token baru
func GenerateJWT(userID string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"_id": userID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	})
	return token.SignedString(JWTSecret)
}
