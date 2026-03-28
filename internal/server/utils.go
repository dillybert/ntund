package server

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
)

func extractRoomID(r *http.Request) string {
	path := strings.TrimPrefix(r.URL.Path, "/room/")
	if path == r.URL.Path {
		return ""
	}

	roomId, err := uuid.Parse(path)
	if err != nil {
		return ""
	}
	return roomId.String()
}
