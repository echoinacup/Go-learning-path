package optionspattern

type Server struct {
	host string
	port int
}

type ServerOptions func(*Server)

func WithHost(host string) ServerOptions {
	return func(server *Server) {
		server.host = host
	}
}

func WithPort(port int) ServerOptions {
	return func(server *Server) {
		server.port = port
	}
}

func newServer(opts ...ServerOptions) *Server {
	server := &Server{
		host: "localhost",
		port: 80,
	}

	for _, opt := range opts {
		opt(server)
	}
	return server
}
