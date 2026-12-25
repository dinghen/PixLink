package server

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/dinghen/PixLink/pkg/utils"
	"github.com/dinghen/PixLink/services/shorturl/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const redirectRPCTimeout = 3 * time.Second

// NewHTTPHandler serves public and user-scoped short links.
func NewHTTPHandler(service proto.ShortUrlServer) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /p/{short_key}", func(w http.ResponseWriter, r *http.Request) {
		redirectShortURL(w, r, service, true, 0)
	})
	mux.HandleFunc("GET /u/{user_id}/{short_key}", func(w http.ResponseWriter, r *http.Request) {
		userID, err := strconv.ParseInt(r.PathValue("user_id"), 10, 64)
		if err != nil || userID <= 0 {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		redirectShortURL(w, r, service, false, userID)
	})
	return mux
}

func redirectShortURL(w http.ResponseWriter, r *http.Request, service proto.ShortUrlServer, isPublic bool, userID int64) {
	if service == nil {
		http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), redirectRPCTimeout)
	defer cancel()

	result, err := service.GetOriginalUrl(ctx, &proto.ShortKey{
		Key:      r.PathValue("short_key"),
		UserID:   userID,
		IsPublic: isPublic,
	})
	if err != nil {
		code := http.StatusInternalServerError
		switch status.Code(err) {
		case codes.InvalidArgument:
			code = http.StatusBadRequest
		case codes.Unauthenticated, codes.PermissionDenied:
			code = http.StatusForbidden
		case codes.NotFound:
			code = http.StatusNotFound
		case codes.Unavailable, codes.DeadlineExceeded:
			code = http.StatusServiceUnavailable
		}
		http.Error(w, http.StatusText(code), code)
		return
	}
	if result == nil || !utils.IsUrl(result.GetUrl()) {
		http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		return
	}
	if _, err := url.ParseRequestURI(result.GetUrl()); err != nil {
		http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		return
	}
	http.Redirect(w, r, result.GetUrl(), http.StatusFound)
}
