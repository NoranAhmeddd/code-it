package service

import (
	"context"
	"strings"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
)

// FriendshipStore abstracts persistence for user friend relationships.
type FriendshipStore interface {
	SendFriendRequest(ctx context.Context, requesterUsername, targetUsername string) (*model.FriendRequestItem, error)
	AcceptFriendRequest(ctx context.Context, actorUsername, requesterUsername string) (*model.FriendRequestItem, error)
	RejectFriendRequest(ctx context.Context, actorUsername, requesterUsername string) (*model.FriendRequestItem, error)
	CancelFriendRequest(ctx context.Context, actorUsername, targetUsername string) error
	RemoveFriend(ctx context.Context, actorUsername, friendUsername string) error
	GetFriends(ctx context.Context, username string) ([]model.FriendUser, error)
	GetFriendRequests(ctx context.Context, username string) (*model.FriendRequestsResponse, error)
}

// FriendshipService validates and coordinates user relationship operations.
type FriendshipService struct {
	store FriendshipStore
}

func NewFriendshipService(store FriendshipStore) *FriendshipService {
	return &FriendshipService{store: store}
}

func (s *FriendshipService) SendFriendRequest(ctx context.Context, requester, target string) (*model.FriendRequestItem, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	req := strings.TrimSpace(requester)
	tgt := strings.TrimSpace(target)
	if req == "" || tgt == "" {
		return nil, repository.ErrNotFound
	}
	if strings.EqualFold(req, tgt) {
		return nil, repository.ErrSelfFriendRequest
	}
	return s.store.SendFriendRequest(ctx, req, tgt)
}

func (s *FriendshipService) AcceptFriendRequest(ctx context.Context, actor, requester string) (*model.FriendRequestItem, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	act := strings.TrimSpace(actor)
	req := strings.TrimSpace(requester)
	if act == "" || req == "" {
		return nil, repository.ErrNotFound
	}
	if strings.EqualFold(act, req) {
		return nil, repository.ErrSelfFriendRequest
	}
	return s.store.AcceptFriendRequest(ctx, act, req)
}

func (s *FriendshipService) RejectFriendRequest(ctx context.Context, actor, requester string) (*model.FriendRequestItem, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	act := strings.TrimSpace(actor)
	req := strings.TrimSpace(requester)
	if act == "" || req == "" {
		return nil, repository.ErrNotFound
	}
	if strings.EqualFold(act, req) {
		return nil, repository.ErrSelfFriendRequest
	}
	return s.store.RejectFriendRequest(ctx, act, req)
}

func (s *FriendshipService) CancelFriendRequest(ctx context.Context, actor, target string) error {
	if s == nil || s.store == nil {
		return repository.ErrNilDB
	}
	act := strings.TrimSpace(actor)
	tgt := strings.TrimSpace(target)
	if act == "" || tgt == "" {
		return repository.ErrNotFound
	}
	if strings.EqualFold(act, tgt) {
		return repository.ErrSelfFriendRequest
	}
	return s.store.CancelFriendRequest(ctx, act, tgt)
}

func (s *FriendshipService) RemoveFriend(ctx context.Context, actor, friend string) error {
	if s == nil || s.store == nil {
		return repository.ErrNilDB
	}
	act := strings.TrimSpace(actor)
	fr := strings.TrimSpace(friend)
	if act == "" || fr == "" {
		return repository.ErrNotFound
	}
	if strings.EqualFold(act, fr) {
		return repository.ErrSelfFriendRequest
	}
	return s.store.RemoveFriend(ctx, act, fr)
}

func (s *FriendshipService) GetFriends(ctx context.Context, username string) ([]model.FriendUser, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	return s.store.GetFriends(ctx, strings.TrimSpace(username))
}

func (s *FriendshipService) GetFriendRequests(ctx context.Context, username string) (*model.FriendRequestsResponse, error) {
	if s == nil || s.store == nil {
		return nil, repository.ErrNilDB
	}
	return s.store.GetFriendRequests(ctx, strings.TrimSpace(username))
}
