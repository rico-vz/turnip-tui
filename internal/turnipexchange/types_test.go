package turnipexchange

import (
	"encoding/json"
	"testing"
	"time"
)

func TestIslandsResponseDecode(t *testing.T) {
	raw := []byte(`{
		"success": true,
		"message": "Island Results!",
		"islands": [
			{
				"name": "Tom Nook",
				"background": null,
				"fruit": "pear",
				"turnipPrice": 361,
				"maxQueue": 35,
				"turnipCode": "00000001",
				"hemisphere": "north",
				"watchlist": 0,
				"fee": 0,
				"islander": "neither",
				"category": "turnips",
				"islandTime": "2026-02-27T10:12:53Z",
				"creationTime": "2026-02-27 01:43:33",
				"description": "Test island aga",
				"queued": "12/34",
				"patreon": 0,
				"discordOnly": 0,
				"patreonOnly": 0,
				"messageID": "1000000000000000001",
				"rating": 5,
				"ratingCount": 2,
				"live": 0,
				"thumbsupt": 0,
				"thumbsdown": -1,
				"heart": -1,
				"poop": -1,
				"clown": -1,
				"islandScore": -1
			}
		],
		"$$time": 139580989.0381775
	}`)

	var response IslandsResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if !response.Success {
		t.Fatalf("expected success=true")
	}
	if len(response.Islands) != 1 {
		t.Fatalf("expected 1 island, got %d", len(response.Islands))
	}
	if response.Islands[0].Background != nil {
		t.Fatalf("expected null background to decode as nil pointer")
	}
}

func TestIslandsResponseDecodeWithMissingFields(t *testing.T) {
	raw := []byte(`{
		"success": true,
		"message": "ok",
		"islands": [{"name":"only name","turnipPrice":500}]
	}`)

	var response IslandsResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got := response.Islands[0].CreationTime; got != "" {
		t.Fatalf("expected empty creation time, got %q", got)
	}
	if got := response.Islands[0].Queued; got != "" {
		t.Fatalf("expected empty queued, got %q", got)
	}
}

func TestIslandsResponseDecodeWithFractionalIslandScore(t *testing.T) {
	raw := []byte(`{
		"success": true,
		"message": "ok",
		"islands": [
			{
				"name": "fractional",
				"turnipPrice": 550,
				"islandScore": -1.1429
			}
		]
	}`)

	var response IslandsResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if len(response.Islands) != 1 {
		t.Fatalf("expected 1 island, got %d", len(response.Islands))
	}
	if got := response.Islands[0].IslandScore; got != -1.1429 {
		t.Fatalf("expected islandScore -1.1429, got %v", got)
	}
}

func TestCreationTimestampPrefersMessageID(t *testing.T) {
	island := Island{
		MessageID:    "1000000000000000001",
		CreationTime: "2026-02-27 09:30:00",
		IslandTime:   "2026-02-27T10:30:00Z",
	}
	got := island.CreationTimestamp()
	want := time.Date(2022, 7, 22, 11, 22, 59, 101000000, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("expected messageID to win (%v), got %v", want, got)
	}
}

func TestCreationTimestampFallsBackToCreationTime(t *testing.T) {
	island := Island{
		MessageID:    "not-a-snowflake",
		CreationTime: "2026-02-27 09:30:00",
		IslandTime:   "2026-02-27T10:30:00Z",
	}
	got := island.CreationTimestamp()
	want := time.Date(2026, 2, 27, 9, 30, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("expected creationTime fallback (%v), got %v", want, got)
	}
}

func TestCreationTimestampFallsBackToIslandTime(t *testing.T) {
	island := Island{
		MessageID:    "",
		CreationTime: "bad timestamp",
		IslandTime:   "2026-02-27T10:30:00Z",
	}
	got := island.CreationTimestamp()
	want := time.Date(2026, 2, 27, 10, 30, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("expected islandTime fallback (%v), got %v", want, got)
	}
}

func TestCreationTimestampZeroWhenAllInvalid(t *testing.T) {
	island := Island{
		CreationTime: "bad",
		IslandTime:   "also bad",
	}
	if !island.CreationTimestamp().IsZero() {
		t.Fatalf("expected zero timestamp for invalid fields")
	}
}
