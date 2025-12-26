package credential

import (
	"context"
	"errors"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	jwtgo "github.com/dgrijalva/jwt-go"
)

func ValidateToken(token string, ctx context.Context) (string, error) {
	token = strings.Replace(token, "Bearer ", "", 1)
	// provider, err := oidc.NewProvider(ctx, "http:localhost:8080/auth/realms/profile") //padrao antigo
	provider, err := oidc.NewProvider(ctx, "http://localhost:8080/realms/profile")
	if err != nil {
		return "", errors.New("error to conect to the provider")
	}
	// verifier := provider.Verifier(&oidc.Config{SkipClientIDCheck: true}) // para nao validar a audiencia
	verifier := provider.Verifier(&oidc.Config{ClientID: "email_campaign"})
	_, err = verifier.Verify(ctx, token)
	if err != nil {
		return "", errors.New("invalid token")
	}

	// recebe token e função para validar a assinatura
	tokenJwt, _ := jwtgo.Parse(token, nil)
	claims := tokenJwt.Claims.(jwtgo.MapClaims)

	return claims["email"].(string), nil
}
