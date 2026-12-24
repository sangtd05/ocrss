//go:build !gui

package platform

import (
	"github.com/sangtd05/ocrss/src/server"
)

func Start(s *server.Server) {
	s.Start()
}
