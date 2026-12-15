package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"practice/internal/model"
)

var _ model.ISessionStore = (*RedisSessionStore)(nil)

type RedisSessionStore struct{ client *redis.Client }

func NewRedisSessionStore(client *redis.Client) *RedisSessionStore {
	return &RedisSessionStore{client: client}
}

func (s *RedisSessionStore) Create(ctx context.Context, session model.Session, ttl time.Duration) error {
	data, err := json.Marshal(session)
	if err != nil {
		return err
	}
	pipe := s.client.TxPipeline()
	pipe.Set(ctx, "session:"+session.ID, data, ttl)
	_, err = pipe.Exec(ctx)
	return err
}

func (s *RedisSessionStore) Get(ctx context.Context, id string) (model.Session, error) {
	data, err := s.client.Get(ctx, "session:"+id).Bytes()
	if errors.Is(err, redis.Nil) {
		return model.Session{}, model.ErrUnauthorized
	}
	if err != nil {
		return model.Session{}, err
	}
	var session model.Session
	if err := json.Unmarshal(data, &session); err != nil {
		return model.Session{}, err
	}
	if !session.ExpiresAt.After(time.Now()) {
		return model.Session{}, model.ErrUnauthorized
	}
	return session, nil
}

func (s *RedisSessionStore) Delete(ctx context.Context, id string) error {
	return s.client.Del(ctx, "session:"+id).Err()
}

func (s *RedisSessionStore) DeleteByUserID(ctx context.Context, userID string) error {
	var cursor uint64
	for {
		keys, next, err := s.client.Scan(ctx, cursor, "session:*", 100).Result()
		if err != nil {
			return err
		}
		for _, key := range keys {
			data, err := s.client.Get(ctx, key).Bytes()
			if errors.Is(err, redis.Nil) {
				continue
			}
			if err != nil {
				return err
			}
			var session model.Session
			if err := json.Unmarshal(data, &session); err != nil {
				return err
			}
			if session.UserID == userID {
				if err := s.client.Del(ctx, key).Err(); err != nil {
					return err
				}
			}
		}
		cursor = next
		if cursor == 0 {
			return nil
		}
	}
}
