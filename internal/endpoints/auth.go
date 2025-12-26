package endpoints

import (
	"context"
	"email-campaign/internal/infra/credential"
	"net/http"

	jwtgo "github.com/dgrijalva/jwt-go"
	"github.com/go-chi/render"
)

type ValidateTokenFunc func(token string, ctx context.Context) error //interface|contrato

var ValidateToken ValidateTokenFunc = credential.ValidateToken //injetando o que queremos

// o EndpointFunc vem do handler_error.go
func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("Authorization")
		if tokenString == "" {
			render.Status(r, http.StatusUnauthorized)
			render.JSON(w, r, map[string]string{"error": "request does not contain an authorization header"})
			return
		}
		err := ValidateToken(tokenString, r.Context())
		if err != nil {
			render.Status(r, http.StatusUnauthorized)
			render.JSON(w, r, map[string]string{"error": "invalid token"})
			return
		}
		// recebe token e função para validar a assinatura
		token, _ := jwtgo.Parse(tokenString, nil)
		claims := token.Claims.(jwtgo.MapClaims)
		email := claims["email"]

		//ctx da requisição, nome da variavel e valor
		ctx := context.WithValue(r.Context(), "email", email)
		// response e requisição recebendo o email no contexto
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
