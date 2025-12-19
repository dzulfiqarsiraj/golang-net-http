package middleware

import (
	"net-http/src/utils"
	"net/http"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Ambil token dari header
		tokenStr, err := utils.ExtractToken(r)
		if err != nil {
			utils.RespHelper(w, http.StatusUnauthorized, utils.Response{
				Success: false,
				Message: "Missing or invalid Authorization header. Use: Bearer <token>",
			})
			return
		}

		// 2. Verifikasi token
		_, err = utils.VerifyToken(tokenStr)
		if err != nil {
			utils.RespHelper(w, http.StatusUnauthorized, utils.Response{
				Success: false,
				Message: "Invalid or expired token",
			})
			return
		}

		// 3. jika valid, lanjutkan
		next.ServeHTTP(w, r)
	})
}
