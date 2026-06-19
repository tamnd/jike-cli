package jike

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testClient(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.AccessToken = "test-token"
	return NewClient(cfg)
}

// mockPostData creates a minimal apiPost for test responses.
func mockPostData(id, content string) apiPost {
	return apiPost{
		ID:      id,
		Type:    "ORIGINAL_POST",
		Content: content,
		User: apiUser{
			ID:         "user-1",
			ScreenName: "Test User",
		},
		LikeCount:    10,
		CommentCount: 2,
		CreatedAt:    "2026-06-16T12:00:00.000Z",
	}
}

func TestTrending(t *testing.T) {
	posts := []apiPost{
		mockPostData("post-1", "Hello Jike"),
		mockPostData("post-2", "AI is interesting"),
	}
	respBody, _ := json.Marshal(map[string]any{
		"loadMoreKey": nil,
		"data":        posts,
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-jike-access-token") == "" {
			t.Error("request should carry x-jike-access-token")
		}
		if !strings.HasSuffix(r.URL.Path, "/recommendFeed/list") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(respBody)
	}))
	defer srv.Close()

	c := testClient(t, srv)
	result, err := c.Trending(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Fatalf("got %d posts, want 2", len(result))
	}
	if result[0].ID != "post-1" {
		t.Errorf("first post ID = %q", result[0].ID)
	}
	if result[0].Content != "Hello Jike" {
		t.Errorf("first post content = %q", result[0].Content)
	}
	if result[0].AuthorName != "Test User" {
		t.Errorf("author = %q", result[0].AuthorName)
	}
	if result[0].URL == "" {
		t.Error("URL should not be empty")
	}
}

func TestGetUser(t *testing.T) {
	user := apiUser{
		ID:         "user-abc",
		Username:   "testuser",
		ScreenName: "Test User",
		Bio:        "Software engineer",
	}
	user.StatsCount.FollowedCount = 1000
	user.StatsCount.FollowingCount = 200
	respBody, _ := json.Marshal(map[string]any{"user": user})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(respBody)
	}))
	defer srv.Close()

	c := testClient(t, srv)
	u, err := c.GetUser(context.Background(), "user-abc")
	if err != nil {
		t.Fatal(err)
	}
	if u.ID != "user-abc" {
		t.Errorf("ID = %q", u.ID)
	}
	if u.ScreenName != "Test User" {
		t.Errorf("ScreenName = %q", u.ScreenName)
	}
	if u.FollowerCount != 1000 {
		t.Errorf("FollowerCount = %d", u.FollowerCount)
	}
}

func TestGetPost(t *testing.T) {
	post := mockPostData("post-xyz", "Testing the API")
	respBody, _ := json.Marshal(map[string]any{"data": post})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(respBody)
	}))
	defer srv.Close()

	c := testClient(t, srv)
	p, err := c.GetPost(context.Background(), "post-xyz")
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "post-xyz" {
		t.Errorf("ID = %q", p.ID)
	}
	if p.Content != "Testing the API" {
		t.Errorf("Content = %q", p.Content)
	}
}

func TestSearch(t *testing.T) {
	post := mockPostData("search-result-1", "Found this post about AI")
	results := []searchResult{
		{TargetType: "ORIGINAL_POST"},
	}
	rawPost, _ := json.Marshal(post)
	results[0].Target = json.RawMessage(rawPost)

	respBody, _ := json.Marshal(map[string]any{
		"loadMoreKey": nil,
		"data":        results,
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(respBody)
	}))
	defer srv.Close()

	c := testClient(t, srv)
	posts, err := c.Search(context.Background(), "AI", "post", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 {
		t.Fatalf("got %d results, want 1", len(posts))
	}
	if posts[0].ID != "search-result-1" {
		t.Errorf("result ID = %q", posts[0].ID)
	}
}

func TestGetTopic(t *testing.T) {
	topic := apiTopic{
		ID:            "topic-123",
		Content:       "Artificial Intelligence",
		Brief:         "Discussions about AI",
		FollowerCount: 50000,
		PostCount:     10000,
	}
	respBody, _ := json.Marshal(map[string]any{"topic": topic})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(respBody)
	}))
	defer srv.Close()

	c := testClient(t, srv)
	tpc, err := c.GetTopic(context.Background(), "topic-123")
	if err != nil {
		t.Fatal(err)
	}
	if tpc.ID != "topic-123" {
		t.Errorf("ID = %q", tpc.ID)
	}
	if tpc.Name != "Artificial Intelligence" {
		t.Errorf("Name = %q", tpc.Name)
	}
}

func TestRetryOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[],"loadMoreKey":null}`))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	cfg.AccessToken = "tok"
	c := NewClient(cfg)

	start := time.Now()
	_, err := c.Trending(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestUnauthorized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("<html>401</html>"))
	}))
	defer srv.Close()

	c := testClient(t, srv)
	_, err := c.Trending(context.Background(), 5)
	if err == nil {
		t.Fatal("expected error for 401")
	}
	if !strings.Contains(err.Error(), "unauthorized") {
		t.Errorf("error = %q, want to contain 'unauthorized'", err.Error())
	}
}

func TestPaceRespected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[],"loadMoreKey":null}`))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 100 * time.Millisecond
	cfg.AccessToken = "tok"
	c := NewClient(cfg)

	start := time.Now()
	for i := 0; i < 3; i++ {
		_, _ = c.post(context.Background(), "/1.0/recommendFeed/list", nil)
	}
	if time.Since(start) < 200*time.Millisecond {
		t.Error("3 requests should take >= 200ms with 100ms rate")
	}
}

func TestToPost(t *testing.T) {
	a := apiPost{
		ID:           "abc123",
		Type:         "ORIGINAL_POST",
		Content:      "Hello world",
		User:         apiUser{ID: "u1", ScreenName: "Alice"},
		LikeCount:    5,
		CommentCount: 2,
		ShareCount:   1,
		Topic:        struct {
			ID      string `json:"id"`
			Content string `json:"content"`
		}{ID: "t1", Content: "Tech"},
		CreatedAt: "2026-06-16T12:00:00.000Z",
	}
	p := toPost(a)
	if p.ID != "abc123" {
		t.Errorf("ID = %q", p.ID)
	}
	if p.AuthorName != "Alice" {
		t.Errorf("AuthorName = %q", p.AuthorName)
	}
	if p.TopicName != "Tech" {
		t.Errorf("TopicName = %q", p.TopicName)
	}
	if !strings.Contains(p.URL, "originalPost") {
		t.Errorf("URL = %q, should contain originalPost", p.URL)
	}
}

func TestToUser(t *testing.T) {
	a := apiUser{
		ID:         "u123",
		Username:   "alice",
		ScreenName: "Alice Smith",
		Bio:        "Engineer",
	}
	a.StatsCount.FollowedCount = 500
	a.StatsCount.FollowingCount = 100
	u := toUser(a)
	if u.ID != "u123" {
		t.Errorf("ID = %q", u.ID)
	}
	if u.FollowerCount != 500 {
		t.Errorf("FollowerCount = %d", u.FollowerCount)
	}
	if !strings.Contains(u.URL, "u123") {
		t.Errorf("URL = %q, should contain user ID", u.URL)
	}
}
