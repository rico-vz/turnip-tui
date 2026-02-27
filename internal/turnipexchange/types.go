package turnipexchange

import (
	"strconv"
	"strings"
	"time"
)

const discordEpochMS int64 = 1420070400000

type IslandsResponse struct {
	Success bool     `json:"success"`
	Message string   `json:"message"`
	Islands []Island `json:"islands"`
	TimeMS  float64  `json:"$$time"`
}

type Island struct {
	Name         string  `json:"name"`
	Background   *string `json:"background"`
	Fruit        string  `json:"fruit"`
	TurnipPrice  int     `json:"turnipPrice"`
	MaxQueue     int     `json:"maxQueue"`
	TurnipCode   string  `json:"turnipCode"`
	Hemisphere   string  `json:"hemisphere"`
	Watchlist    int     `json:"watchlist"`
	Fee          int     `json:"fee"`
	Islander     string  `json:"islander"`
	Category     string  `json:"category"`
	IslandTime   string  `json:"islandTime"`
	CreationTime string  `json:"creationTime"`
	Description  string  `json:"description"`
	Queued       string  `json:"queued"`
	Patreon      int     `json:"patreon"`
	DiscordOnly  int     `json:"discordOnly"`
	PatreonOnly  int     `json:"patreonOnly"`
	MessageID    string  `json:"messageID"`
	Rating       int     `json:"rating"`
	RatingCount  int     `json:"ratingCount"`
	Live         int     `json:"live"`
	ThumbsUpt    int     `json:"thumbsupt"`
	ThumbsDown   int     `json:"thumbsdown"`
	Heart        int     `json:"heart"`
	Poop         int     `json:"poop"`
	Clown        int     `json:"clown"`
	IslandScore  float64 `json:"islandScore"`
}

func (i Island) CreationTimestamp() time.Time {
	if t := i.messageTimestamp(); !t.IsZero() {
		return t
	}
	if i.CreationTime != "" {
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", i.CreationTime, time.UTC); err == nil {
			return t
		}
	}
	if i.IslandTime != "" {
		if t, err := time.Parse(time.RFC3339, i.IslandTime); err == nil {
			return t
		}
	}
	return time.Time{}
}

func (i Island) messageTimestamp() time.Time {
	id := strings.TrimSpace(i.MessageID)
	if id == "" {
		return time.Time{}
	}
	snowflake, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return time.Time{}
	}
	ms := int64(snowflake>>22) + discordEpochMS
	return time.UnixMilli(ms).UTC()
}
