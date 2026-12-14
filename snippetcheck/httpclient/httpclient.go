package httpclient

type Client struct{}
type Option func(*Client)

func New(opts ...Option) *Client { return &Client{} }
func Default() *Client           { return &Client{} }

type HTTPError struct {
	Status int
	URL    string
	Body   string
}

func (e *HTTPError) Error() string { return e.URL }
