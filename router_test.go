package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/marcus-crane/gunslinger/config"
	"github.com/marcus-crane/gunslinger/events"
	"github.com/marcus-crane/gunslinger/migrations"
	"github.com/marcus-crane/gunslinger/playback"
)

func TestPlaybackImageURLs(t *testing.T) {
	db, err := sqlx.Connect("sqlite", ":memory:")
	require.NoError(t, err)
	defer db.Close()
	goose.SetBaseFS(migrations.GetMigrations())
	require.NoError(t, goose.SetDialect("sqlite3"))
	require.NoError(t, goose.Up(db.DB, "."))

	ps := playback.NewPlaybackSystem(db)
	handler := RegisterRoutes(http.NewServeMux(), config.Config{}, ps, nil)
	check := func(target, proto, want string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.Header.Set("X-Forwarded-Proto", proto)
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		var items []playback.FullPlaybackEntry
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &items))
		require.Len(t, items, 1)
		assert.Equal(t, want, items[0].Image)
	}

	srv := httptest.NewServer(handler)
	defer srv.Close()
	client := &http.Client{Timeout: 5 * time.Second}
	stream, err := client.Get(srv.URL + "/events")
	require.NoError(t, err)
	defer stream.Body.Close()
	require.Eventually(t, func() bool { return events.ActiveSessions.Load() == 1 }, time.Second, time.Millisecond)

	update := playback.Update{
		MediaItem: playback.MediaItem{Title: "Test", Category: "track", Source: "plex"},
		Status:    playback.StatusPlaying,
	}
	path := "/static/" + strings.ReplaceAll(playback.GenerateMediaID(&update), ":", ".") + ".png"
	update.MediaItem.Image = path
	require.NoError(t, ps.UpdatePlaybackState(update))
	check("http://localhost:8080/api/v4/playing", "", "http://localhost:8080"+path)
	check("http://player.example/api/v4/playing", "https", "https://player.example"+path)
	require.Len(t, ps.GetState(), 1)
	assert.Equal(t, path, ps.GetState()[0].Image)

	line, err := bufio.NewReader(stream.Body).ReadString('\n')
	require.NoError(t, err)
	var items []playback.FullPlaybackEntry
	require.NoError(t, json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &items))
	require.Len(t, items, 1)
	assert.Equal(t, srv.URL+path, items[0].Image)

	update.Status = playback.StatusPaused
	require.NoError(t, ps.UpdatePlaybackState(update))
	check("https://player.example/api/v4/playing", "", "https://player.example"+path)
	check("http://[::1]:8080/api/v4/history", "invalid", "http://[::1]:8080"+path)
	history, err := ps.GetHistory(1)
	require.NoError(t, err)
	require.Len(t, history, 1)
	assert.Equal(t, path, history[0].Image)
}

func TestWithImageURLs(t *testing.T) {
	entries := []playback.FullPlaybackEntry{
		{ID: "plex:track:123"},
		{ID: "steam:gaming:456", Image: "/static/steam.gaming.456.png"},
	}
	req := httptest.NewRequest(http.MethodGet, "https://media.example/events", nil)
	req.Header.Set("X-Forwarded-Host", "other.example")
	items := playback.WithImageURLs(req, entries)
	assert.Equal(t, "https://media.example/static/plex.track.123.jpeg", items[0].Image)
	assert.Equal(t, "https://media.example/static/steam.gaming.456.png", items[1].Image)
	assert.Empty(t, entries[0].Image)
	assert.Equal(t, "/static/steam.gaming.456.png", entries[1].Image)
}
