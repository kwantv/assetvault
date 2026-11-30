package server

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

type contextKey string

const userIDContextKey contextKey = "userID"

func withUserID(ctx context.Context, userID pgtype.UUID) context.Context {
	return context.WithValue(ctx, userIDContextKey, userID)
}

func userIDFromContext(ctx context.Context) (pgtype.UUID, bool) {
	userID, ok := ctx.Value(userIDContextKey).(pgtype.UUID)
	return userID, ok
}
