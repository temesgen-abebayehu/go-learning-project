package repository

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"sync"

	"practice/internal/model"
)

var _ model.IUserRepository = (*MemoryUserRepository)(nil)

type MemoryUserRepository struct {
	mu     sync.RWMutex
	users  map[string]model.User
	nextID int
}

func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{
		users:  make(map[string]model.User),
		nextID: 1,
	}
}

func (r *MemoryUserRepository) Create(ctx context.Context, u model.User) (model.User, error) {
	if err := ctx.Err(); err != nil {
		return model.User{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	u.ID = strconv.Itoa(r.nextID)
	r.nextID++
	r.users[u.ID] = u
	return u, nil
}

func (r *MemoryUserRepository) List(ctx context.Context) ([]model.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]model.User, 0, len(r.users))
	for _, u := range r.users {
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool {
		a, _ := strconv.Atoi(out[i].ID)
		b, _ := strconv.Atoi(out[j].ID)
		return a < b
	})
	return out, nil
}

func (r *MemoryUserRepository) ListPage(ctx context.Context, q model.UserListQuery) (model.UserPage, error) {
	users, err := r.List(ctx)
	if err != nil {
		return model.UserPage{}, err
	}
	filtered := make([]model.User, 0, len(users))
	for _, u := range users {
		if q.Email == "" || strings.Contains(strings.ToLower(u.Email), strings.ToLower(q.Email)) {
			filtered = append(filtered, u)
		}
	}
	if q.Sort == "name" {
		sort.SliceStable(filtered, func(i, j int) bool {
			if q.Order == "desc" {
				return filtered[i].Name > filtered[j].Name
			}
			return filtered[i].Name < filtered[j].Name
		})
	}
	return page(filtered, q), nil
}

func page(users []model.User, q model.UserListQuery) model.UserPage {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 {
		q.PageSize = 20
	}
	total := len(users)
	start := (q.Page - 1) * q.PageSize
	if start > total {
		start = total
	}
	end := start + q.PageSize
	if end > total {
		end = total
	}
	totalPages := (total + q.PageSize - 1) / q.PageSize
	if totalPages == 0 {
		totalPages = 1
	}
	return model.UserPage{Users: users[start:end], Page: q.Page, PageSize: q.PageSize, Total: total, TotalPages: totalPages}
}

func (r *MemoryUserRepository) Get(ctx context.Context, id string) (model.User, error) {
	if err := ctx.Err(); err != nil {
		return model.User{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	u, ok := r.users[id]
	if !ok {
		return model.User{}, model.ErrUserNotFound
	}
	return u, nil
}

func (r *MemoryUserRepository) FindByEmail(ctx context.Context, email string) (model.User, error) {
	if err := ctx.Err(); err != nil {
		return model.User{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return model.User{}, model.ErrUserNotFound
}

func (r *MemoryUserRepository) Update(ctx context.Context, id string, u model.User) (model.User, error) {
	if err := ctx.Err(); err != nil {
		return model.User{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	existing, ok := r.users[id]
	if !ok {
		return model.User{}, model.ErrUserNotFound
	}
	u.ID = id
	if u.PasswordHash == "" {
		u.PasswordHash = existing.PasswordHash
	}
	if u.Role == "" {
		u.Role = existing.Role
	}
	r.users[id] = u
	return u, nil
}

func (r *MemoryUserRepository) Delete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.users[id]; !ok {
		return model.ErrUserNotFound
	}
	delete(r.users, id)
	return nil
}

func (r *MemoryUserRepository) UpdateRole(ctx context.Context, id, role string) (model.User, error) {
	if err := ctx.Err(); err != nil {
		return model.User{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[id]
	if !ok {
		return model.User{}, model.ErrUserNotFound
	}
	u.Role = role
	r.users[id] = u
	return u, nil
}
