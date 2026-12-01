package ask

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/tenancy"
)

// Staff a project (sb-agents(7), The staff works as a team; SB-8306). A project names the
// roles it needs from each department, SPACE/ROLE, and the day it ends. While it is open,
// the work of those roles since it started is its work, shown together to its lead: an
// item's title only where the lead can open its source, the rest counted (LAW-35). Each
// role's agent still works as its own person (LAW-37); naming a role widens nothing. When
// the project is closed or its end day passes, it has no work, and its rhythms stop as any
// closed project's do (LAW-29).

// MaxProjectRoles is how many roles a project names at most.
const MaxProjectRoles = 20

// projectStaff checks a project's roles and end day.
func (x Rhythms) projectStaff(ctx context.Context, in ProjectInput) ([]string, string, error) {
	if len(in.Roles) > MaxProjectRoles {
		return nil, "", fmt.Errorf("%w: a project names at most %d roles", ErrInvalid, MaxProjectRoles)
	}
	var roles []string
	for _, r := range in.Roles {
		space, role, ok := strings.Cut(strings.ToLower(strings.TrimSpace(r)), "/")
		if !ok || space == "" || role == "" {
			return nil, "", fmt.Errorf("%w: a project's role is SPACE/ROLE, not %q", ErrInvalid, r)
		}
		if _, _, found, err := x.Stewards.roleMeta(ctx, space, role); err != nil {
			return nil, "", err
		} else if !found {
			return nil, "", fmt.Errorf("%w: %s has no role %q", ErrInvalid, space, role)
		}
		if !contains(roles, space+"/"+role) {
			roles = append(roles, space+"/"+role)
		}
	}
	ends := strings.TrimSpace(in.Ends)
	if ends != "" {
		if _, err := time.Parse(time.DateOnly, ends); err != nil {
			return nil, "", fmt.Errorf("%w: a project's end is YYYY-MM-DD", ErrInvalid)
		}
	}
	return roles, ends, nil
}

// ProjectItem is one item of a project's work as its lead sees it.
type ProjectItem struct {
	ID    string `json:"id"`
	Space string `json:"space"`
	Role  string `json:"role"`
	Head  string `json:"head"`
	State string `json:"state"`
	Title string `json:"title,omitempty"`
}

// ProjectWork is GET /v1/projects/ID/work.
type ProjectWork struct {
	Project string        `json:"project"`
	Roles   []string      `json:"roles"`
	Ended   bool          `json:"ended,omitempty"`
	Items   []ProjectItem `json:"items"`
	Hidden  int           `json:"hidden"`
}

// ProjectWork is the work of project id's roles, for its lead.
func (x Rhythms) ProjectWork(ctx context.Context, s tenancy.Scope, id string) (ProjectWork, error) {
	p, err := x.readProject(ctx, s, id)
	if err != nil {
		return ProjectWork{}, err
	}
	if p.Lead != s.User() {
		return ProjectWork{}, fmt.Errorf("%w: a project's work is its lead's to see", ErrNotMember)
	}
	out := ProjectWork{Project: p.ID, Roles: append([]string{}, p.Roles...), Items: []ProjectItem{}}
	now := x.now()
	if p.State != ProjectOpen || p.Ends != "" && p.Ends < now.UTC().Format(time.DateOnly) {
		out.Ended = true
		return out, nil
	}
	w := x.Stewards.Work
	if w == nil || len(p.Roles) == 0 {
		return out, nil
	}
	bySpace := map[string][]string{}
	for _, r := range p.Roles {
		space, role, _ := strings.Cut(r, "/")
		bySpace[space] = append(bySpace[space], role)
	}
	for space, roles := range bySpace {
		items, err := w.WorkIn(ctx, x.Stewards.Agent.Tenant, space)
		if err != nil {
			return ProjectWork{}, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
		}
		for _, it := range items {
			if !contains(roles, it.Role) || it.At.Before(p.At) {
				continue
			}
			pi := ProjectItem{ID: it.ID, Space: it.Space, Role: it.Role, Head: it.Head, State: it.State}
			ok, err := x.Stewards.sourceOpen(ctx, s, it, false)
			if err != nil {
				return ProjectWork{}, err
			}
			if !ok {
				out.Hidden++
				continue
			}
			pi.Title = it.Title
			out.Items = append(out.Items, pi)
		}
	}
	sort.Slice(out.Items, func(i, j int) bool { return out.Items[i].ID < out.Items[j].ID })
	return out, nil
}
