package server

import "slices"

import "net/http"

type middleware func(http.Handler) http.Handler

func middlewareStack(mds ...middleware) middleware {
	return func(next http.Handler) http.Handler {
		for _, md := range slices.Backward(mds) {
			next = md(next)
		}
		return next
	}
}
