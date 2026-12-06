package server

import (
	"errors"
	"net/http"
	"strings"
)

// groupAccess allows admins and group members; ownerOnly additionally requires
// group ownership (admins always pass).
func (s *Server) groupAccess(w http.ResponseWriter, r *http.Request, groupID string, ownerOnly bool) (User, bool) {
	u, _ := userFrom(r.Context())
	if u.Role == "admin" {
		return u, true
	}
	var ok bool
	var err error
	if ownerOnly {
		ok, err = s.store.IsGroupOwner(r.Context(), groupID, u.ID)
	} else {
		ok, err = s.store.IsGroupMember(r.Context(), groupID, u.ID)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return u, false
	}
	if !ok {
		writeError(w, http.StatusForbidden, "no access to this group")
		return u, false
	}
	return u, true
}

func (s *Server) handleGroups(w http.ResponseWriter, r *http.Request) {
	u, _ := userFrom(r.Context())
	groups, err := s.store.GroupsForUser(r.Context(), u.ID, u.Role == "admin")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, groups)
}

func (s *Server) handleCreateGroup(w http.ResponseWriter, r *http.Request) {
	var body struct{ Name string }
	if !readJSON(w, r, &body) {
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "name required")
		return
	}
	u, _ := userFrom(r.Context())
	g, err := s.store.CreateGroup(r.Context(), body.Name, u.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (s *Server) handleGroup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := s.groupAccess(w, r, id, false); !ok {
		return
	}
	g, err := s.store.GroupByID(r.Context(), id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "group not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	members, err := s.store.GroupMembers(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": g.ID, "name": g.Name, "owner_id": g.OwnerID, "members": members})
}

func (s *Server) handleAddGroupMember(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := s.groupAccess(w, r, id, true); !ok {
		return
	}
	var body struct{ Email string }
	if !readJSON(w, r, &body) {
		return
	}
	body.Email = strings.TrimSpace(body.Email)
	if body.Email == "" {
		writeError(w, http.StatusBadRequest, "email required")
		return
	}
	if err := s.store.AddGroupMemberByEmail(r.Context(), id, body.Email); err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "no user with that email")
			return
		}
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleRemoveGroupMember(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, ok := s.groupAccess(w, r, id, true); !ok {
		return
	}
	if err := s.store.RemoveGroupMember(r.Context(), id, r.PathValue("userId")); err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
