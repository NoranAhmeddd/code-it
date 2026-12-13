package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NoranAhmeddd/code-it/backend/internal/middleware"
	"github.com/NoranAhmeddd/code-it/backend/internal/model"
	"github.com/NoranAhmeddd/code-it/backend/internal/repository"
	"github.com/NoranAhmeddd/code-it/backend/internal/service"
	"github.com/gin-gonic/gin"
)

type fakeFriendshipStore struct {
	nextID int64
	users  map[string]int64
	pairs  map[string]*model.FriendRequestItem
}

func newFakeFriendshipStore() *fakeFriendshipStore {
	return &fakeFriendshipStore{
		nextID: 1,
		users: map[string]int64{
			"alice": 1,
			"bob":   2,
			"carol": 3,
		},
		pairs: make(map[string]*model.FriendRequestItem),
	}
}

func pairKey(a, b string) string {
	return strings.ToLower(a) + "->" + strings.ToLower(b)
}

func (f *fakeFriendshipStore) SendFriendRequest(_ context.Context, requester, target string) (*model.FriendRequestItem, error) {
	if _, ok := f.users[strings.ToLower(requester)]; !ok {
		return nil, repository.ErrNotFound
	}
	if _, ok := f.users[strings.ToLower(target)]; !ok {
		return nil, repository.ErrNotFound
	}
	if strings.EqualFold(requester, target) {
		return nil, repository.ErrSelfFriendRequest
	}
	k1 := pairKey(requester, target)
	k2 := pairKey(target, requester)
	for _, k := range []string{k1, k2} {
		if existing, ok := f.pairs[k]; ok {
			switch existing.Status {
			case "accepted":
				return nil, repository.ErrAlreadyFriends
			case "pending":
				return nil, repository.ErrDuplicateFriendRequest
			case "blocked":
				return nil, repository.ErrUserBlocked
			}
		}
	}
	item := &model.FriendRequestItem{
		FriendshipID:      f.nextID,
		RequesterUsername: requester,
		ReceiverUsername:  target,
		Status:            "pending",
		Direction:         "outgoing",
		CreatedAt:         "2026-12-11T18:00:00Z",
	}
	f.nextID++
	f.pairs[k1] = item
	cp := *item
	return &cp, nil
}

func (f *fakeFriendshipStore) AcceptFriendRequest(_ context.Context, actor, requester string) (*model.FriendRequestItem, error) {
	k := pairKey(requester, actor)
	item, ok := f.pairs[k]
	if !ok {
		return nil, repository.ErrFriendshipNotFound
	}
	if item.Status != "pending" {
		return nil, repository.ErrInvalidFriendshipState
	}
	item.Status = "accepted"
	acc := "2026-12-11T18:05:00Z"
	item.AcceptedAt = &acc
	cp := *item
	return &cp, nil
}

func (f *fakeFriendshipStore) RejectFriendRequest(_ context.Context, actor, requester string) (*model.FriendRequestItem, error) {
	k := pairKey(requester, actor)
	item, ok := f.pairs[k]
	if !ok {
		return nil, repository.ErrFriendshipNotFound
	}
	if item.Status != "pending" {
		return nil, repository.ErrInvalidFriendshipState
	}
	item.Status = "rejected"
	cp := *item
	return &cp, nil
}

func (f *fakeFriendshipStore) CancelFriendRequest(_ context.Context, actor, target string) error {
	k := pairKey(actor, target)
	item, ok := f.pairs[k]
	if !ok {
		return repository.ErrFriendshipNotFound
	}
	if item.Status != "pending" {
		return repository.ErrInvalidFriendshipState
	}
	delete(f.pairs, k)
	return nil
}

func (f *fakeFriendshipStore) RemoveFriend(_ context.Context, actor, friend string) error {
	for _, k := range []string{pairKey(actor, friend), pairKey(friend, actor)} {
		if item, ok := f.pairs[k]; ok && item.Status == "accepted" {
			delete(f.pairs, k)
			return nil
		}
	}
	return repository.ErrFriendshipNotFound
}

func (f *fakeFriendshipStore) GetFriends(_ context.Context, username string) ([]model.FriendUser, error) {
	if _, ok := f.users[strings.ToLower(username)]; !ok {
		return nil, repository.ErrNotFound
	}
	out := make([]model.FriendUser, 0)
	for _, item := range f.pairs {
		if item.Status != "accepted" {
			continue
		}
		var other string
		if strings.EqualFold(item.RequesterUsername, username) {
			other = item.ReceiverUsername
		} else if strings.EqualFold(item.ReceiverUsername, username) {
			other = item.RequesterUsername
		} else {
			continue
		}
		out = append(out, model.FriendUser{
			UserID:   f.users[strings.ToLower(other)],
			Username: other,
			Rating:   1500,
		})
	}
	return out, nil
}

func (f *fakeFriendshipStore) GetFriendRequests(_ context.Context, username string) (*model.FriendRequestsResponse, error) {
	if _, ok := f.users[strings.ToLower(username)]; !ok {
		return nil, repository.ErrNotFound
	}
	resp := &model.FriendRequestsResponse{
		Incoming: []model.FriendRequestItem{},
		Outgoing: []model.FriendRequestItem{},
	}
	for _, item := range f.pairs {
		if item.Status != "pending" {
			continue
		}
		if strings.EqualFold(item.ReceiverUsername, username) {
			cp := *item
			cp.Direction = "incoming"
			resp.Incoming = append(resp.Incoming, cp)
		} else if strings.EqualFold(item.RequesterUsername, username) {
			cp := *item
			cp.Direction = "outgoing"
			resp.Outgoing = append(resp.Outgoing, cp)
		}
	}
	return resp, nil
}

func setupFriendshipRouter(store service.FriendshipStore) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	svc := service.NewFriendshipService(store)
	h := NewFriendshipHandler(svc)
	auth := middleware.RequireGinAuth()
	owner := middleware.RequireProfileOwnerOrAdmin("username")

	r.GET("/api/friends", auth, h.GetMyFriends)
	r.GET("/api/users/:username/friends", h.GetUserFriends)
	r.GET("/api/friends/requests", auth, h.GetMyFriendRequests)
	r.GET("/api/users/:username/friend-requests", auth, owner, h.GetUserFriendRequests)
	r.POST("/api/friends/requests", auth, h.SendFriendRequest)
	r.POST("/api/friends/requests/:username/accept", auth, h.AcceptFriendRequest)
	r.POST("/api/friends/requests/:username/reject", auth, h.RejectFriendRequest)
	r.DELETE("/api/friends/requests/:username", auth, h.CancelFriendRequest)
	r.DELETE("/api/friends/:username", auth, h.RemoveFriend)
	return r
}

func TestFriendshipHandler_LifecycleAndAuth(t *testing.T) {
	store := newFakeFriendshipStore()
	r := setupFriendshipRouter(store)

	// 1. Unauthenticated request -> 401
	req := httptest.NewRequest(http.MethodPost, "/api/friends/requests", strings.NewReader(`{"target_username":"bob"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated send: got %d, want 401", rec.Code)
	}

	// 2. Self friend request -> 400
	req = httptest.NewRequest(http.MethodPost, "/api/friends/requests", strings.NewReader(`{"target_username":"alice"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Username", "alice")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("self request: got %d, want 400", rec.Code)
	}

	// 3. Alice sends friend request to Bob -> 201
	req = httptest.NewRequest(http.MethodPost, "/api/friends/requests", strings.NewReader(`{"target_username":"bob"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Username", "alice")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("send request: got %d, want 201 (body=%s)", rec.Code, rec.Body.String())
	}

	// 4. Duplicate request from Alice or reverse from Bob -> 409
	req = httptest.NewRequest(http.MethodPost, "/api/friends/requests", strings.NewReader(`{"target_username":"bob"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Username", "alice")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate request: got %d, want 409", rec.Code)
	}

	// 5. Unauthorized user (Carol) cannot view Bob's incoming requests -> 403
	req = httptest.NewRequest(http.MethodGet, "/api/users/bob/friend-requests", nil)
	req.Header.Set("X-Username", "carol")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("carol viewing bob requests: got %d, want 403", rec.Code)
	}

	// 6. Bob retrieves incoming requests -> sees Alice
	req = httptest.NewRequest(http.MethodGet, "/api/friends/requests", nil)
	req.Header.Set("X-Username", "bob")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("bob get requests: got %d, want 200", rec.Code)
	}
	var bobReqs model.FriendRequestsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &bobReqs); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(bobReqs.Incoming) != 1 || bobReqs.Incoming[0].RequesterUsername != "alice" {
		t.Fatalf("expected 1 incoming request from alice, got %+v", bobReqs)
	}

	// 7. Bob accepts Alice's request -> 200
	req = httptest.NewRequest(http.MethodPost, "/api/friends/requests/alice/accept", nil)
	req.Header.Set("X-Username", "bob")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("accept request: got %d, want 200", rec.Code)
	}

	// 8. Alice retrieves friends list -> sees Bob
	req = httptest.NewRequest(http.MethodGet, "/api/friends", nil)
	req.Header.Set("X-Username", "alice")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get friends: got %d, want 200", rec.Code)
	}
	var friendsBody struct {
		Friends []model.FriendUser `json:"friends"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &friendsBody); err != nil {
		t.Fatalf("unmarshal friends: %v", err)
	}
	if len(friendsBody.Friends) != 1 || friendsBody.Friends[0].Username != "bob" {
		t.Fatalf("expected bob in friends list, got %+v", friendsBody.Friends)
	}

	// 9. Alice removes Bob -> 200
	req = httptest.NewRequest(http.MethodDelete, "/api/friends/bob", nil)
	req.Header.Set("X-Username", "alice")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("remove friend: got %d, want 200", rec.Code)
	}

	// 10. Alice sends request to Carol, then cancels it -> 200
	req = httptest.NewRequest(http.MethodPost, "/api/friends/requests", strings.NewReader(`{"target_username":"carol"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Username", "alice")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("send to carol: got %d, want 201", rec.Code)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/friends/requests/carol", nil)
	req.Header.Set("X-Username", "alice")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("cancel request to carol: got %d, want 200", rec.Code)
	}

	// 11. Carol sends request to Alice, Alice rejects it -> 200
	req = httptest.NewRequest(http.MethodPost, "/api/friends/requests", strings.NewReader(`{"target_username":"alice"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Username", "carol")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("carol send to alice: got %d, want 201", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/friends/requests/carol/reject", nil)
	req.Header.Set("X-Username", "alice")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("alice reject carol: got %d, want 200", rec.Code)
	}
}
