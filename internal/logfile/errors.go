package logfile

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
)

// ErrorClass deliberately excludes provider messages, URLs and local paths.
func ErrorClass(err error) string {
	var network net.Error
	switch {
	case err == nil:
		return "none"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline"
	case errors.Is(err, os.ErrNotExist):
		return "not_found"
	case errors.Is(err, os.ErrPermission):
		return "permission"
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return "incomplete"
	case errors.As(err, &network):
		if network.Timeout() {
			return "deadline"
		}
		return "network"
	default:
		return "error"
	}
}
