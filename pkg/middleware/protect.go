package middleware

import (
	"context"
	"emoshop/internal/service"
	"net/http"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func HttpLogger(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		handler.ServeHTTP(w,r)
		duration := time.Since(start)

		log.Info().
		Str("protocal", "http").
		Str("method", r.Method).
		Str("path", r.RequestURI).
		Dur("duration", duration).
		Msg("received http request")
	})
}

func AuthorizeUser(ctx context.Context, tokenManager service.TokenManager) (string, error) {
	md, _ := metadata.FromIncomingContext(ctx)

	token := md.Get("Authorization")
	if len(token) == 0 {
		return "", status.Errorf(codes.Unauthenticated, "authorization token from user is not provided")
	}

	tokenString := strings.TrimPrefix(token[0], "Bearer ")
	tokenString = strings.TrimSpace(tokenString)

	claims, err := tokenManager.VerifyToken(tokenString)
	if err != nil {
		return "", status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	} 

	return claims.UserName, nil
}