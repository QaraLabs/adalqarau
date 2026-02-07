package human_error

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/pkg/errors"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

type respError struct {
	Error string `json:"error"`
	Data  struct {
		HumanReadable string `json:"humanReadable"`
	} `json:"data"`
}

// ErrHandler write http human readable error.
func ErrHandler(
	_ context.Context,
	_ *runtime.ServeMux,
	_ runtime.Marshaler,
	w http.ResponseWriter,
	_ *http.Request,
	err error,
) {
	setHTTPError(w, err)
}

func setHTTPError(w http.ResponseWriter, err error) {
	var st *status.Status
	hErr := &HumanError{}
	ok := errors.As(err, &hErr)
	st = hErr.status
	if !ok {
		st = status.Convert(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Del("Cache-Control")
	w.WriteHeader(runtime.HTTPStatusFromCode(st.Code()))

	he := toRespError(st, err)
	jErr := json.NewEncoder(w).Encode(&he)
	if jErr != nil {
		_, _ = w.Write([]byte(jErr.Error()))
	}
}

func toRespError(st *status.Status, err error) respError {
	var he respError
	he.Error = err.Error()

	d := st.Details()
	if len(d) < 1 {
		he.Data.HumanReadable = err.Error()
		return he
	}

	errStrings := make([]string, 0, len(st.Details()))
	for i := range d {
		v, ok := d[i].(*wrapperspb.StringValue)
		if !ok {
			errStrings = append(errStrings, fmt.Sprintf("%s", d[i]))
			continue
		}

		errStrings = append(errStrings, v.GetValue())
	}

	he.Data.HumanReadable = strings.Join(errStrings, "\r\n")

	return he
}
