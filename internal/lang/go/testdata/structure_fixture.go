package fixture

type StatusResponse struct {
	Indexed   bool
	FileCount int
}

type Handler interface {
	ServeHTTP(w int) error
}

type ID = string

func Plain(a int) int {
	return a
}

type Server struct{}

func (s *Server) Serve() {
}
