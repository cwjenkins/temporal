package main

import (
	"context"

	"go.temporal.io/server/common/authorization"
)

type myAuthorizer struct{}

func NewAuthorizer() (authorization.Authorizer, error) {
	return &myAuthorizer{}, nil
}

func (a *myAuthorizer) Authorize(_ context.Context, _ *authorization.Claims, target *authorization.CallTarget) (authorization.Result, error) {
	// Implement your authorization logic here
	// DO NOT DO THIS
	return authorization.Result{Decision: authorization.DecisionAllow}, nil
}
