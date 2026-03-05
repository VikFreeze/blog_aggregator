package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/VikFreeze/blog_aggregator/internal/database"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func handlerLogin(s *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return errors.New("login requires a username")
	}
	name := cmd.Args[0]

	if _, err := s.db.GetUser(context.Background(), name); err != nil {
		return fmt.Errorf("Error getting user %s: %w", name, err)
	}

	if err := s.Conf.SetUser(name); err != nil {
		return fmt.Errorf("Error setting user %s in config: %w", name, err)
	}
	fmt.Printf("✅ User set to '%s'\n", name)
	return nil
}

func handlerRegister(s *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return errors.New("login requires a username")
	}
	name := cmd.Args[0]

	if _, err := s.db.CreateUser(context.Background(), database.CreateUserParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), Name: name}); err != nil {
		return fmt.Errorf("Error adding user %s: %w", name, err)
	}

	if err := s.Conf.SetUser(name); err != nil {
		return fmt.Errorf("Error setting user %s in config: %w", name, err)
	}
	fmt.Printf("✅ User '%s' registered\n", name)
	return nil
}

func handlerReset(s *State, cmd Command) error {
	if err := s.db.ResetUsers(context.Background()); err != nil {
		return fmt.Errorf("Error resetting users table: %w", err)
	}

	fmt.Print("✅ users table reset\n")
	return nil
}

func handlerUsers(s *State, cmd Command) error {
	if users, err := s.db.GetUsers(context.Background()); err != nil {
		return fmt.Errorf("Error listing users: %w", err)
	} else {
		for _, user := range users {
			if user.Name == s.Conf.CurrentUserName {
				fmt.Printf("%s (current)\n", user.Name)
			} else {
				fmt.Printf("%s\n", user.Name)
			}
		}
	}
	return nil
}

func tryParsePubDate(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		time.RFC3339,
		time.RFC3339Nano,
		"Mon, 02 Jan 2006 15:04:05 MST", // some feeds
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, raw); err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("unable to parse time: %q", raw)
}

func scrapeFeeds(s *State) {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		fmt.Printf("Error No feed ready to fetch: %v\n", err)
		return
	}

	if err := s.db.MarkFeedFetched(context.Background(), feed.ID); err != nil {
		fmt.Printf("Marking feed %q as fetched failed: %v\n", feed.Name, err)
		return
	}

	rss, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		fmt.Printf("Fetching RSS for %q failed: %v\n", feed.Name, err)
		return
	}

	fmt.Printf("=== %s ===\n", rss.Channel.Title)
	for _, item := range rss.Channel.Item {
		fmt.Printf("- %s\n", item.Title)
	}

	// Store every item in the DB
	for _, itm := range rss.Channel.Item {
		// Normalise the published date
		pub, _ := tryParsePubDate(itm.PubDate) // ignore parse errors – leave NULL

		// Build the params
		params := database.CreatePostParams{
			ID:          uuid.New(),
			Title:       itm.Title,
			Url:         itm.Link,
			Description: sql.NullString{String: itm.Description, Valid: itm.Description != ""},
			PublishedAt: sql.NullTime{Time: *pub, Valid: pub != nil},
			FeedID:      feed.ID,
		}

		if err := s.db.CreatePost(context.Background(), params); err != nil {
			// Duplicate URL is fine – ignore
			if e, ok := err.(*pq.Error); ok && e.Code == "23505" {
				continue
			}
			fmt.Printf("Error inserting post %q failed: %v\n", itm.Title, err)
		}
	}
}

func handlerAgg(s *State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("agg requires <time_between_reqs>")
	}

	d, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("Error invalid duration %q: %w", cmd.Args[0], err)
	}

	fmt.Printf("Collecting feeds every %s\n", d)

	ticker := time.NewTicker(d)
	defer ticker.Stop()

	for {
		scrapeFeeds(s)
		<-ticker.C
	}
}

func handlerAddFeed(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("addfeed requires <name> <url>")
	}
	name, url := cmd.Args[0], cmd.Args[1]

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), Name: name, Url: url, UserID: user.ID})
	if err != nil {
		return fmt.Errorf("Error inserting feed: %w", err)
	}

	fmt.Printf("✅ New feed added:\n")
	fmt.Printf("  ID:         %d\n", feed.ID)
	fmt.Printf("  Name:       %s\n", feed.Name)
	fmt.Printf("  URL:        %s\n", feed.Url)
	fmt.Printf("  UserID:     %d\n", feed.UserID)
	fmt.Printf("  CreatedAt:  %s\n", feed.CreatedAt)
	fmt.Printf("  UpdatedAt:  %s\n", feed.UpdatedAt)
	fmt.Printf("  FetchedAt:  %s\n", func() interface{} {
		if feed.LastFetchedAt.Valid {
			return feed.LastFetchedAt.Time
		} else {
			return "never"
		}
	}())

	// 2️⃣ Auto‑follow the newly created feed
	follow, err := s.db.FollowFeed(context.Background(), database.FollowFeedParams{
		ID:     uuid.New(),
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("Error following feed %s: %w", url, err)
	}
	fmt.Printf("✅ You’re now following '%s'\n", follow.FeedName)

	return nil
}

func handlerGetFeeds(s *State, cmd Command) error {
	// 1️⃣ Pull all feeds with user names.
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("Error fetching feeds: %w", err)
	}

	// 2️⃣ If there are none, let the user know.
	if len(feeds) == 0 {
		fmt.Println("⚠️  No feeds found in the database.")
		return nil
	}

	// 3️⃣ Pretty‑print each feed.
	fmt.Println("📥  All feeds:")
	for _, f := range feeds {
		fmt.Printf("- %s\n  URL: %s\n  Created by: %s\n\n", f.Name, f.Url, f.UserName)
	}
	return nil
}

func handlerFollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("follow requires <url>")
	}
	url := cmd.Args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("Error getting feed %s: %w", url, err)
	}

	follow, err := s.db.FollowFeed(context.Background(), database.FollowFeedParams{ID: uuid.New(), UserID: user.ID, FeedID: feed.ID})
	if err != nil {
		return fmt.Errorf("Error following feed %s: %w", url, err)
	}

	fmt.Printf("✅ You’re now following '%s' (by %s)\n", follow.FeedName, follow.UserName)
	return nil
}

func handlerUnfollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("unfollow requires <url>")
	}
	url := cmd.Args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("Error fetching feed %s: %w", url, err)
	}

	_, err = s.db.UnfollowFeed(context.Background(), database.UnfollowFeedParams{UserID: user.ID, FeedID: feed.ID})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// No matching row → nothing was deleted
			return fmt.Errorf("Error feed not found: %w", err)
		}
		return fmt.Errorf("Error unfollowing feed: %w", err)
	}

	fmt.Printf("✅ You have unfollowed %q\n", feed.Name)
	return nil
}

func handlerFollowing(s *State, cmd Command, user database.User) error {
	follows, err := s.db.GetFeedsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("Error getting followed feeds: %w", err)
	}

	if len(follows) == 0 {
		fmt.Println("🙌 You’re not following any feeds yet.")
		return nil
	}

	fmt.Println("📚 Feeds you’re following:")
	for _, f := range follows {
		fmt.Printf("- %s\n", f.FeedName)
	}
	return nil
}

func middlewareLoggedIn(handler func(s *State, cmd Command, user database.User) error) func(*State, Command) error {
	return func(s *State, cmd Command) error {
		// Load the current user once – if it fails we bail out.
		user, err := s.db.GetUser(context.Background(), s.Conf.CurrentUserName)
		if err != nil {
			return fmt.Errorf("Error getting current user: %w", err)
		}

		// Call the real handler with the resolved user.
		return handler(s, cmd, user)
	}
}

func handlerBrowse(s *State, cmd Command, user database.User) error {
	// Optional limit – default 2
	limit := int32(2)
	if len(cmd.Args) > 0 {
		l, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("Error invalid limit %q: %w", cmd.Args[0], err)
		}
		limit = int32(l)
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	})
	if err != nil {
		return fmt.Errorf("Error fetching posts: %w", err)
	}

	if len(posts) == 0 {
		fmt.Println("No posts to show.")
		return nil
	}

	for _, p := range posts {
		fmt.Printf("Title: %s\n", p.Title)
		if !p.PublishedAt.Time.IsZero() {
			fmt.Printf("Published: %s\n", p.PublishedAt.Time.Format(time.RFC1123))
		}
		fmt.Printf("URL: %s\n", p.Url)
		if p.Description.Valid {
			fmt.Printf("Desc: %s\n", p.Description.String)
		}
		fmt.Println(strings.Repeat("-", 40))
	}
	return nil
}
