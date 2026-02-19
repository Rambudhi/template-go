package utils

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestJWT(t *testing.T) {
	type basicClaim struct {
		Username string `json:"username"`
		Role     int    `json:"role"`
		IsAdmin  bool   `json:"isAdmin"`
	}
	claim := basicClaim{
		Username: "sakana",
		Role:     -1,
		IsAdmin:  true,
	}
	fmt.Printf("using basicClaim: %v\n", claim)

	token, err := NewJWTClaim(claim, "test.issuer", time.Now().Add(15*time.Minute)).GenerateJWT()
	if err != nil {
		t.Fatal(err)
	}

	fmt.Printf("token: %v\n", token)

	claimedToken, err := VerifyJWT[basicClaim](token)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, claim.IsAdmin, claimedToken.Claim.IsAdmin)
	assert.Equal(t, claim.Username, claimedToken.Claim.Username)
	assert.Equal(t, claim.Role, claimedToken.Claim.Role)

	fmt.Printf("claimedToken: %v\n", claimedToken)
}
