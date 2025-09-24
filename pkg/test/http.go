package test

type Response[R any] struct {
	StatusCode  int
	Response    R
	ContentType string
}

type Request[B any] struct {
	Method string
	Path   string
	Body   B
}
