package jike

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// Trending fetches the recommend feed.
func (c *Client) Trending(ctx context.Context, limit int) ([]Post, error) {
	body := map[string]any{"loadMoreKey": nil}
	var all []Post
	for {
		data, err := c.post(ctx, "/1.0/recommendFeed/list", body)
		if err != nil {
			return nil, err
		}
		var resp struct {
			LoadMoreKey any       `json:"loadMoreKey"`
			Data        []apiPost `json:"data"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return nil, fmt.Errorf("parse trending: %w", err)
		}
		for _, p := range resp.Data {
			all = append(all, toPost(p))
			if limit > 0 && len(all) >= limit {
				return all, nil
			}
		}
		if resp.LoadMoreKey == nil || len(resp.Data) == 0 {
			break
		}
		body["loadMoreKey"] = resp.LoadMoreKey
	}
	return all, nil
}

// GetUser fetches a user's profile by their ID.
func (c *Client) GetUser(ctx context.Context, id string) (*User, error) {
	body := map[string]any{"id": id}
	data, err := c.post(ctx, "/1.0/users/profile", body)
	if err != nil {
		return nil, err
	}
	var resp struct {
		User apiUser `json:"user"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse user: %w", err)
	}
	if resp.User.ID == "" {
		return nil, ErrNotFound
	}
	u := toUser(resp.User)
	return &u, nil
}

// GetPost fetches a single post by ID.
func (c *Client) GetPost(ctx context.Context, id string) (*Post, error) {
	body := map[string]any{"id": id}
	data, err := c.post(ctx, "/1.0/originalPosts/get", body)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data apiPost `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse post: %w", err)
	}
	if resp.Data.ID == "" {
		return nil, ErrNotFound
	}
	p := toPost(resp.Data)
	return &p, nil
}

// searchResult is one item from the search/integrate response.
type searchResult struct {
	TargetType string          `json:"targetType"`
	Target     json.RawMessage `json:"target"`
}

// Search queries the Jike search API for posts.
// docType filters by result type: "post", "user", "topic", or "" for all.
func (c *Client) Search(ctx context.Context, query, docType string, limit int) ([]Post, error) {
	body := map[string]any{
		"keywords":    query,
		"loadMoreKey": nil,
	}
	var all []Post
	for {
		data, err := c.post(ctx, "/1.0/search/integrate", body)
		if err != nil {
			return nil, err
		}
		var resp struct {
			LoadMoreKey any            `json:"loadMoreKey"`
			Data        []searchResult `json:"data"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return nil, fmt.Errorf("parse search: %w", err)
		}
		for _, item := range resp.Data {
			if !matchesSearchType(item.TargetType, docType) {
				continue
			}
			if item.TargetType == "ORIGINAL_POST" || item.TargetType == "REPOST" {
				var p apiPost
				if json.Unmarshal(item.Target, &p) == nil {
					all = append(all, toPost(p))
				}
			}
			if limit > 0 && len(all) >= limit {
				return all, nil
			}
		}
		if resp.LoadMoreKey == nil || len(resp.Data) == 0 {
			break
		}
		body["loadMoreKey"] = resp.LoadMoreKey
	}
	return all, nil
}

func matchesSearchType(targetType, filter string) bool {
	if filter == "" {
		return true
	}
	switch strings.ToLower(filter) {
	case "post":
		return targetType == "ORIGINAL_POST" || targetType == "REPOST"
	case "user":
		return targetType == "USER"
	case "topic":
		return targetType == "TOPIC"
	}
	return true
}

// GetTopic fetches a topic by ID.
func (c *Client) GetTopic(ctx context.Context, id string) (*Topic, error) {
	body := map[string]any{"id": id}
	data, err := c.post(ctx, "/1.0/topics/getDetail", body)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Topic apiTopic `json:"topic"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse topic: %w", err)
	}
	if resp.Topic.ID == "" {
		return nil, ErrNotFound
	}
	t := toTopic(resp.Topic)
	return &t, nil
}

// TopicFeed fetches posts from a topic's feed.
func (c *Client) TopicFeed(ctx context.Context, topicID, tab string, limit int) ([]Post, error) {
	if tab == "" {
		tab = "HOMEFEED"
	}
	path := fmt.Sprintf("/1.0/topics/tabs/%s/feed", tab)
	body := map[string]any{
		"id":          topicID,
		"loadMoreKey": nil,
	}
	var all []Post
	for {
		data, err := c.post(ctx, path, body)
		if err != nil {
			return nil, err
		}
		var resp struct {
			LoadMoreKey any       `json:"loadMoreKey"`
			Data        []apiPost `json:"data"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return nil, fmt.Errorf("parse topic feed: %w", err)
		}
		for _, p := range resp.Data {
			all = append(all, toPost(p))
			if limit > 0 && len(all) >= limit {
				return all, nil
			}
		}
		if resp.LoadMoreKey == nil || len(resp.Data) == 0 {
			break
		}
		body["loadMoreKey"] = resp.LoadMoreKey
	}
	return all, nil
}
