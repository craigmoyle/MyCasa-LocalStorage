package route

import (
	"net/http"
	"strconv"

	"github.com/IceWhaleTech/CasaOS-Common/model"
	"github.com/IceWhaleTech/CasaOS-Common/utils/common_err"
	"github.com/IceWhaleTech/CasaOS-Common/utils/jwt"
	"github.com/gin-gonic/gin"
)

// accessClaims returns nil unless token is a valid access token. A refresh token is signed with the same key,
// so only the issuer tells them apart.
func accessClaims(token string) *jwt.Claims {
	valid, claims, err := jwt.Validate(token, getPublicKey)
	if err != nil || !valid || claims.Issuer != "casaos" {
		return nil
	}
	return claims
}

// requireAccessToken is CasaOS-Common's jwt.JWT, which accepts any issuer, limited to access tokens.
func requireAccessToken(c *gin.Context) {
	token := c.GetHeader("Authorization")
	if token == "" {
		token = c.Query("token")
	}

	claims := accessClaims(token)
	if claims == nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, model.Result{Success: common_err.ERROR_AUTH_TOKEN, Message: "token is invalid"})
		return
	}

	c.Request.Header.Set("user_id", strconv.Itoa(claims.ID))
	c.Next()
}
