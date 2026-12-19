package gitee

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// NewRequest creates an API request. A relative URL can be provided in urlStr,
// in which case it is resolved relative to the BaseURL of the Client.
// Relative URLs should always be specified without a preceding slash. If
// specified, the value pointed to by body is JSON encoded and included as the
// request body.
func (c *Client) NewRequest(method, urlStr string, body any) (*http.Request, error) {
	if !strings.HasSuffix(c.BaseURL.Path, "/") {
		return nil, fmt.Errorf("BaseURL must have a trailing slash, but %q does not", c.BaseURL)
	}

	u, err := c.BaseURL.Parse(urlStr)
	if err != nil {
		return nil, err
	}

	var buf io.ReadWriter
	if body != nil {
		buf = &bytes.Buffer{}
		enc := json.NewEncoder(buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(body); err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequest(method, u.String(), buf)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

// Do sends an API request and returns the API response. The API response is
// JSON decoded and stored in the value pointed to by v. If v implements
// io.Writer, the raw response body is written to v instead. If v is nil, no
// decoding is performed. A non-2xx response is returned as *ErrorResponse.
func (c *Client) Do(ctx context.Context, req *http.Request, v any) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("gitee: nil context")
	}

	req = req.WithContext(ctx)
	httpResp, err := c.httpClient.Do(req)
	if err != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		return nil, err
	}

	resp := newResponse(httpResp)
	if err := checkResponse(httpResp); err != nil {
		return resp, err
	}
	defer httpResp.Body.Close()

	switch v := v.(type) {
	case nil:
	case io.Writer:
		if _, err := io.Copy(v, httpResp.Body); err != nil {
			return resp, err
		}
	default:
		if err := json.NewDecoder(httpResp.Body).Decode(v); err != nil && !errors.Is(err, io.EOF) {
			return resp, err
		}
	}
	return resp, nil
}

// ErrorResponse reports an error caused by an API request.
type ErrorResponse struct {
	Response *http.Response
	Message  string
	Errors   []Error
}

type Error struct {
	Resource string `json:"resource"`
	Field    string `json:"field"`
	Code     string `json:"code"`
	Message  string `json:"message"`
}

func (r *ErrorResponse) Error() string {
	msg := r.Message
	if msg == "" && r.Response != nil {
		msg = r.Response.Status
	}
	method := ""
	urlStr := ""
	if r.Response != nil {
		if r.Response.Request != nil {
			method = r.Response.Request.Method
			if r.Response.Request.URL != nil {
				urlStr = sanitizeURL(r.Response.Request.URL).String()
			}
		}
		return fmt.Sprintf("%v %v: %d %v", method, urlStr, r.Response.StatusCode, msg)
	}
	return msg
}

func checkResponse(r *http.Response) error {
	if r.StatusCode >= 200 && r.StatusCode <= 299 {
		return nil
	}

	data, err := io.ReadAll(r.Body)
	r.Body.Close()
	if err == nil {
		r.Body = io.NopCloser(bytes.NewReader(data))
	} else {
		r.Body = io.NopCloser(strings.NewReader(""))
	}

	errResp := &ErrorResponse{Response: r}
	if len(data) > 0 {
		var payload struct {
			Message string          `json:"message"`
			Error   string          `json:"error"`
			Errors  json.RawMessage `json:"errors"`
		}
		if err := json.Unmarshal(data, &payload); err == nil {
			errResp.Message = payload.Message
			if errResp.Message == "" {
				errResp.Message = payload.Error
			}
			if len(payload.Errors) > 0 {
				_ = json.Unmarshal(payload.Errors, &errResp.Errors)
			}
		}
		if errResp.Message == "" {
			errResp.Message = strings.TrimSpace(string(data))
		}
	}
	return errResp
}

// sanitizeURL removes sensitive query parameters from a URL for error output.
func sanitizeURL(u *url.URL) *url.URL {
	clone := *u
	if clone.RawQuery == "" {
		return &clone
	}
	params := clone.Query()
	if params.Has("access_token") {
		params.Set("access_token", "REDACTED")
		clone.RawQuery = params.Encode()
	}
	return &clone
}
