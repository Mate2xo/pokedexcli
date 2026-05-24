package pokeapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetBody(t *testing.T) {
	cases := map[string]struct {
		status        int
		expectedBody  string
		expectedError string
	}{
		"with a 200 HTTP status": {
			status:       200,
			expectedBody: "Nooice",
		},
		"with a 404 HTTP status": {
			status:        404,
			expectedError: HTTPError{status: "404 Not Found", body: []byte("Where's Waldo?")}.Error(),
			expectedBody:  "Where's Waldo?",
		},
		"with a 5xx HTTP status": {
			status:        500,
			expectedError: HTTPError{status: "500 Internal Server Error", body: []byte("BOOM")}.Error(),
			expectedBody:  "BOOM",
		},
	}

	for context, c := range cases {
		t.Run(context, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
				res.WriteHeader(c.status)
				res.Write([]byte(c.expectedBody))
			}))
			defer server.Close()

			client := NewClient(time.Millisecond, time.Millisecond)
			body, err := client.getBody(server.URL)
			if err != nil {
				if err.Error() != c.expectedError {
					t.Errorf("expected '%q' error, got '%q'", c.expectedError, err.Error())
				}
				return
			}

			if string(body) != c.expectedBody {
				t.Errorf("expected %s, got %s\n", c.expectedBody, body)
			}
		})
	}
}
