package httpapi

import (
	"net/http"

	"hostidian/backend/internal/projects"
)

func projectsService(s *Server) *projects.Service {
	return Ext(s, "projects", func() *projects.Service { return projects.NewService(s.Deps.Q, nil) })
}

// ListProjects: GET /projects
func (s *Server) ListProjects(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	list, err := projectsService(s).List(r.Context(), p.User.ID, nil)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}
