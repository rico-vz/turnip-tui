package alerts

import (
	"strconv"
	"strings"

	"github.com/rico-vz/turnip-tui/internal/turnipexchange"
)

type Engine struct {
	alerted map[string]struct{}
}

func NewEngine() *Engine {
	return &Engine{
		alerted: make(map[string]struct{}),
	}
}

func (e *Engine) Evaluate(islands []turnipexchange.Island, minPrice int) []turnipexchange.Island {
	newAlerts := make([]turnipexchange.Island, 0)
	for _, island := range islands {
		if island.TurnipPrice < minPrice {
			continue
		}
		key := IdentityKey(island)
		if _, exists := e.alerted[key]; exists {
			continue
		}
		e.alerted[key] = struct{}{}
		newAlerts = append(newAlerts, island)
	}
	return newAlerts
}

func IdentityKey(island turnipexchange.Island) string {
	messageID := strings.TrimSpace(island.MessageID)
	if _, err := strconv.ParseUint(messageID, 10, 64); err == nil && messageID != "" {
		return "msg:" + messageID
	}

	turnipCode := strings.ToLower(strings.TrimSpace(island.TurnipCode))
	if turnipCode != "" {
		return "code:" + turnipCode
	}

	name := strings.ToLower(strings.TrimSpace(island.Name))
	creationTime := strings.TrimSpace(island.CreationTime)
	islandTime := strings.TrimSpace(island.IslandTime)
	return "legacy:" + name + "|" + creationTime + "|" + islandTime
}
