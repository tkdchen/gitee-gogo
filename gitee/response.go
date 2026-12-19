package gitee

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Response wraps the raw HTTP response returned by Gitee along with
// pagination and rate limit information.
type Response struct {
	*http.Response

	NextPage  int
	PrevPage  int
	FirstPage int
	LastPage  int

	Rate Rate
}

// Rate describes the rate limit state reported by Gitee.
type Rate struct {
	// Limit is the maximum number of requests allowed in the current window.
	Limit int

	// Remaining is the number of requests left in the current window.
	Remaining int
}

func newResponse(r *http.Response) *Response {
	response := &Response{Response: r}
	response.populatePageValues()
	response.Rate = parseRate(r)
	return response
}

func (r *Response) populatePageValues() {
	for _, linkHeader := range r.Header.Values("Link") {
		for _, link := range strings.Split(linkHeader, ",") {
			segments := strings.Split(strings.TrimSpace(link), ";")
			if len(segments) < 2 {
				continue
			}

			href := strings.TrimSpace(segments[0])
			if !strings.HasPrefix(href, "<") || !strings.HasSuffix(href, ">") {
				continue
			}

			u, err := url.Parse(href[1 : len(href)-1])
			if err != nil {
				continue
			}

			pageStr := u.Query().Get("page")
			if pageStr == "" {
				continue
			}
			page, err := strconv.Atoi(pageStr)
			if err != nil {
				continue
			}

			for _, segment := range segments[1:] {
				switch strings.TrimSpace(segment) {
				case `rel="next"`:
					r.NextPage = page
				case `rel="prev"`:
					r.PrevPage = page
				case `rel="first"`:
					r.FirstPage = page
				case `rel="last"`:
					r.LastPage = page
				}
			}
		}
	}
}

func parseRate(r *http.Response) Rate {
	var rate Rate
	if v := r.Header.Get("X-RateLimit-Limit"); v != "" {
		rate.Limit, _ = strconv.Atoi(v)
	}
	if v := r.Header.Get("X-RateLimit-Remaining"); v != "" {
		rate.Remaining, _ = strconv.Atoi(v)
	}
	return rate
}
