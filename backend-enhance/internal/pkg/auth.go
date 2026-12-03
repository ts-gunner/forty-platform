package pkg

import "github.com/golang-jwt/jwt/v5"

func CreateToken(claim jwt.Claims, key string) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)
	signString, _ := token.SignedString([]byte(key))
	return signString
}
