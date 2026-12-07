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
	var body struct{ Username string }
	if !readJSON(w, r, &body) {
		return
	}
	body.Username = strings.TrimSpace(body.Username)
	if body.Username == "" {
		writeError(w, http.StatusBadRequest, "username required")
		return
	}
	if err := s.store.AddGroupMemberByUsername(r.Context(), id, body.Username); err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "no user with that username")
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

// handleAddGroupDevice moves an already-enrolled personal device into a group,
// so adding a device no longer requires enrolling a new token.
func (s *Server) handleAddGroupDevice(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	u, ok := s.groupAccess(w, r, id, true)
	if !ok {
		return
	}
	var body struct {
		DeviceID string `json:"device_id"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if body.DeviceID == "" {
		writeError(w, http.StatusBadRequest, "device_id required")
		return
	}
	d, err := s.store.DeviceByID(r.Context(), body.DeviceID)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "device not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	if d.OwnerUserID == nil || (*d.OwnerUserID != u.ID && u.Role != "admin") {
		writeError(w, http.StatusForbidden, "only a personal device you own can be added")
		return
	}
	if err := s.store.MoveDeviceToGroup(r.Context(), d.ID, id); err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	s.store.Audit(r.Context(), u.ID, d.ID, "device.group_add")
	w.WriteHeader(http.StatusNoContent)
}
