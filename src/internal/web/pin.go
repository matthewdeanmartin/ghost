package web

import "net/http"

func (s *Server) apiPin(w http.ResponseWriter, r *http.Request) error {
	if err := s.Store.PinMessage(r.Context(), s.Cfg.Correspondent(), r.FormValue("body")); err != nil {
		return err
	}
	return wrote(w)
}
