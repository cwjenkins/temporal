package main

import (
	"go.temporal.io/server/common/authorization"
)

type myClaimMapper struct{}

func NewClaimMapper() (authorization.ClaimMapper, error) {
	return &myClaimMapper{}, nil
}

func (*myClaimMapper) GetClaims(authInfo *authorization.AuthInfo) (*authorization.Claims, error) {
	// Implement your claim extraction/mapping logic here
	return &authorization.Claims{}, nil
}
