package jike

import "errors"

// ErrUnauthorized is returned when the API responds with 401.
// The caller should prompt the user to run `jike login`.
var ErrUnauthorized = errors.New("unauthorized: run `jike login` to authenticate")

// ErrNotFound is returned when a resource is not found.
var ErrNotFound = errors.New("not found")

// Post is one Jike post (originalPost or repost).
type Post struct {
	ID           string `json:"id"`
	Type         string `json:"type"`          // "ORIGINAL_POST", "REPOST"
	Content      string `json:"content"`
	AuthorID     string `json:"author_id"`
	AuthorName   string `json:"author_name"`
	LikeCount    int    `json:"like_count"`
	CommentCount int    `json:"comment_count"`
	ShareCount   int    `json:"share_count"`
	TopicName    string `json:"topic_name"`
	TopicID      string `json:"topic_id"`
	CreatedAt    string `json:"created_at"` // RFC3339
	URL          string `json:"url"`
}

// User is a Jike user profile.
type User struct {
	ID             string `json:"id"`
	Username       string `json:"username"`
	ScreenName     string `json:"screen_name"`
	Bio            string `json:"bio"`
	FollowerCount  int    `json:"follower_count"`
	FollowingCount int    `json:"following_count"`
	PostCount      int    `json:"post_count"`
	AvatarURL      string `json:"avatar_url"`
	URL            string `json:"url"`
}

// Topic is a Jike topic community.
type Topic struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Brief         string `json:"brief"`
	FollowerCount int    `json:"follower_count"`
	PostCount     int    `json:"post_count"`
	URL           string `json:"url"`
}

// apiPost is the raw API post shape from Jike.
type apiPost struct {
	ID      string  `json:"id"`
	Type    string  `json:"type"`
	Content string  `json:"content"`
	User    apiUser `json:"user"`
	Topic   struct {
		ID      string `json:"id"`
		Content string `json:"content"`
	} `json:"topic"`
	LikeCount    int    `json:"likeCount"`
	CommentCount int    `json:"commentCount"`
	ShareCount   int    `json:"shareCount"`
	CreatedAt    string `json:"createdAt"`
}

type apiUser struct {
	ID         string `json:"id"`
	Username   string `json:"username"`
	ScreenName string `json:"screenName"`
	Bio        string `json:"briefIntro"`
	AvatarURL  string `json:"avatarImage"`
	StatsCount struct {
		FollowedCount                 int `json:"followedCount"`
		FollowingCount                int `json:"followingCount"`
		HighlightedPersonalUpdates    int `json:"highlightedPersonalUpdates"`
	} `json:"statsCount"`
}

type apiTopic struct {
	ID            string `json:"id"`
	Content       string `json:"content"`
	Brief         string `json:"briefIntro"`
	FollowerCount int    `json:"subscriberCount"`
	PostCount     int    `json:"postCount"`
	SquareURL     string `json:"squareDatelineUpdatesCount"`
}

// toPost converts an apiPost to a Post.
func toPost(a apiPost) Post {
	url := "https://" + WebHost + "/originalPost/" + a.ID
	if a.Type == "REPOST" {
		url = "https://" + WebHost + "/repost/" + a.ID
	}
	return Post{
		ID:           a.ID,
		Type:         a.Type,
		Content:      a.Content,
		AuthorID:     a.User.ID,
		AuthorName:   a.User.ScreenName,
		LikeCount:    a.LikeCount,
		CommentCount: a.CommentCount,
		ShareCount:   a.ShareCount,
		TopicName:    a.Topic.Content,
		TopicID:      a.Topic.ID,
		CreatedAt:    a.CreatedAt,
		URL:          url,
	}
}

// toUser converts an apiUser to a User.
func toUser(a apiUser) User {
	return User{
		ID:             a.ID,
		Username:       a.Username,
		ScreenName:     a.ScreenName,
		Bio:            a.Bio,
		FollowerCount:  a.StatsCount.FollowedCount,
		FollowingCount: a.StatsCount.FollowingCount,
		PostCount:      a.StatsCount.HighlightedPersonalUpdates,
		AvatarURL:      a.AvatarURL,
		URL:            "https://" + WebHost + "/u/" + a.ID,
	}
}

// toTopic converts an apiTopic to a Topic.
func toTopic(a apiTopic) Topic {
	return Topic{
		ID:            a.ID,
		Name:          a.Content,
		Brief:         a.Brief,
		FollowerCount: a.FollowerCount,
		PostCount:     a.PostCount,
		URL:           "https://" + WebHost + "/topic/" + a.ID,
	}
}
