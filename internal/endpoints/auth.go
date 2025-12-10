package endpoints

import (
	"context"
	"net/http"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	jwtgo "github.com/dgrijalva/jwt-go"
	"github.com/go-chi/render"
)

// o EndpointFunc vem do handler_error.go
func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("Authorization")
		if tokenString == "" {
			render.Status(r, http.StatusUnauthorized)
			render.JSON(w, r, map[string]string{"error": "request does not contain an authorization header"})
			return
		}
		tokenString = strings.Replace(tokenString, "Bearer ", "", 1)
		// provider, err := oidc.NewProvider(r.Context(), "http:localhost:8080/auth/realms/profile") //padrao antigo
		provider, err := oidc.NewProvider(r.Context(), "http://localhost:8080/realms/profile")
		if err != nil {
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, map[string]string{"error": "error to conect to the provider"})
			return
		}
		// verifier := provider.Verifier(&oidc.Config{SkipClientIDCheck: true}) // para nao validar a audiencia
		verifier := provider.Verifier(&oidc.Config{ClientID: "email_campaign"})
		_, err = verifier.Verify(r.Context(), tokenString)
		if err != nil {
			render.Status(r, http.StatusUnauthorized)
			render.JSON(w, r, map[string]string{"error": "invalid token"})
			return
		}

		// decodificando e pegando os dados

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
