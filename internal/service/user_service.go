package service

import (
	"context"
	"errors"
	"fmt"

	"practice/internal/model"
)

var _ model.IUserService = (*UserService)(nil)

type UserService struct {
	repo     model.IUserRepository
	sessions model.SessionStore
}

func NewUserService(repo model.IUserRepository, sessions model.SessionStore) *UserService {
	return &UserService{repo: repo, sessions: sessions}
}

func (s *UserService) List(ctx context.Context, query model.UserListQuery, actor model.AuthenticatedUser) (model.UserPage, error) {
	if actor.Role != model.RoleAdmin {
		return model.UserPage{}, model.ErrForbidden
	}
	return s.repo.ListPage(ctx, query)
}

func (s *UserService) Get(ctx context.Context, id string, actor model.AuthenticatedUser) (model.User, error) {
	if err := authorize(actor, id); err != nil {
		return model.User{}, err
	}
	return s.repo.Get(ctx, id)
}

func (s *UserService) Update(ctx context.Context, id string, u model.User, actor model.AuthenticatedUser) (model.User, error) {
	if err := authorize(actor, id); err != nil {
		return model.User{}, err
	}
	normalize(&u)
	if err := validate(u); err != nil {
		return model.User{}, err
	}
	if err := s.emailAvailable(ctx, u.Email, id); err != nil {
		return model.User{}, err
	}
	return s.repo.Update(ctx, id, u)
}

func (s *UserService) Delete(ctx context.Context, id string, actor model.AuthenticatedUser) error {
	if err := authorize(actor, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *UserService) Promote(ctx context.Context, id string, actor model.AuthenticatedUser) (model.User, error) {
	if actor.Role != model.RoleAdmin {
		return model.User{}, model.ErrForbidden
	}
	if actor.ID == id {
		return model.User{}, model.ErrCannotChangeOwnRole
	}
	u, err := s.repo.UpdateRole(ctx, id, model.RoleAdmin)
	if err != nil {
		return model.User{}, err
	}
	if err := s.sessions.DeleteByUserID(ctx, id); err != nil {
		return model.User{}, err
	}
	return u, nil
}

func (s *UserService) Demote(ctx context.Context, id string, actor model.AuthenticatedUser) (model.User, error) {
	if actor.Role != model.RoleAdmin {
		return model.User{}, model.ErrForbidden
	}
	if actor.ID == id {
		return model.User{}, model.ErrCannotChangeOwnRole
	}
	u, err := s.repo.UpdateRole(ctx, id, model.RoleUser)
	if err != nil {
		return model.User{}, err
	}
	if err := s.sessions.DeleteByUserID(ctx, id); err != nil {
		return model.User{}, err
	}
	return u, nil
}

func authorize(actor model.AuthenticatedUser, targetID string) error {
	if actor.Role != model.RoleAdmin && actor.ID != targetID {
		return model.ErrForbidden
	}
	return nil
}

func (s *UserService) emailAvailable(ctx context.Context, email, allowedID string) error {
	existing, err := s.repo.FindByEmail(ctx, email)
	if errors.Is(err, model.ErrUserNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if existing.ID == allowedID {
		return nil
	}
	return fmt.Errorf("%w: %s", model.ErrEmailTaken, email)
}
