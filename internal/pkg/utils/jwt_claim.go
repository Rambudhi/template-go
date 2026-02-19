package utils

import "context"

// UserDefinedClaim is user defined claim.
// NOTE: please define the claims to facilitate your usecases.
//
// When creating JWT, pass it to the function param.
//
//	yourClaim := UserDefinedClaim{}
//	tokenString, err := NewJWTClaim(yourClaim , iss , exp ).GenerateJWT()
//
//	// parsing
//	data, err := VerifyJWT\[UserDefinedClaim\](tokenString)
//	fmt.Println(data.Claim.UserEmail)
//	fmt.Println(data.Claim.OtherField)
//
// GenerateJWT & VerifyJWT does not care what type of struct you pass
// in, so you are free to use multiple user defined claims. Your defiend claims will
// be encoded together with the standard claims (iss, exp, and others).
type UserDefinedClaim struct {
	UserEmail  string `json:"user_email"`
	Role       string `json:"role"`
	OtherField string `json:"other_field"`
}

type ctxKey string

const (
	jwtContextKey ctxKey = "ctx-jwt-claim-key"
)

func InjectJWTClaim[UserDefinedClaim any](ctx context.Context, claims UserDefinedClaim) context.Context {
	ctx = context.WithValue(ctx, jwtContextKey, claims)
	return ctx
}

func ExtractJWTClaim[UserDefinedClaim any](ctx context.Context) UserDefinedClaim {
	var empty UserDefinedClaim
	val, ok := ctx.Value(jwtContextKey).(UserDefinedClaim)
	if !ok {
		return empty
	}
	return val
}
