package battery

import (
	"errors"
	"net/http"

	"github.com/cheng-alvin/esplanade/server/respond"
)

var errorMappings = []errorMapping{
	{
		err:     errRateLimited,
		status:  http.StatusTooManyRequests,
		code:    "rate_limited",
		message: "too many requests; try again later",
	},
}

type errorMapping struct {
	err     error
	status  int
	code    string
	message string
}

func writeError(w http.ResponseWriter, err error) {
	for _, m := range errorMappings {
		if errors.Is(err, m.err) {
			respond.ErrorCode(w, m.status, m.code, m.message)
			return
		}
	}
	respond.Error(w, http.StatusInternalServerError, "internal server error")
}