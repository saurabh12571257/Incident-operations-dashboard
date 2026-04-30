package redis

import (
	"context"
	"encoding/json"
	"fmt"

	goredis "github.com/redis/go-redis/v9"

	"github.com/saurabhdave/incident-management-system/backend/internal/domain"
	"github.com/saurabhdave/incident-management-system/backend/internal/repository"
)

const activeIncidentSetKey = "ims:dashboard:active"

type DashboardCache struct {
	client *goredis.Client
}

var _ repository.DashboardStore = (*DashboardCache)(nil)

func NewDashboardCache(address string) *DashboardCache {
	return &DashboardCache{
		client: goredis.NewClient(&goredis.Options{Addr: address}),
	}
}

func (c *DashboardCache) Close() error {
	return c.client.Close()
}

func (c *DashboardCache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

func (c *DashboardCache) UpsertIncident(ctx context.Context, item domain.WorkItem) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}

	pipe := c.client.Pipeline()
	pipe.Set(ctx, incidentKey(item.ID), payload, 0)

	if item.Active() {
		pipe.SAdd(ctx, activeIncidentSetKey, item.ID)
	} else {
		pipe.SRem(ctx, activeIncidentSetKey, item.ID)
	}

	_, err = pipe.Exec(ctx)
	return err
}

func (c *DashboardCache) RemoveIncident(ctx context.Context, workItemID string) error {
	pipe := c.client.Pipeline()
	pipe.Del(ctx, incidentKey(workItemID))
	pipe.SRem(ctx, activeIncidentSetKey, workItemID)
	_, err := pipe.Exec(ctx)
	return err
}

func (c *DashboardCache) ListActiveIncidents(ctx context.Context) ([]domain.WorkItem, error) {
	ids, err := c.client.SMembers(ctx, activeIncidentSetKey).Result()
	if err != nil {
		return nil, err
	}

	if len(ids) == 0 {
		return []domain.WorkItem{}, nil
	}

	pipe := c.client.Pipeline()
	commands := make([]*goredis.StringCmd, 0, len(ids))

	for _, id := range ids {
		commands = append(commands, pipe.Get(ctx, incidentKey(id)))
	}

	if _, err := pipe.Exec(ctx); err != nil && err != goredis.Nil {
		return nil, err
	}

	items := make([]domain.WorkItem, 0, len(commands))
	for _, command := range commands {
		payload, err := command.Result()
		if err != nil {
			if err == goredis.Nil {
				continue
			}

			return nil, err
		}

		var item domain.WorkItem
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			return nil, fmt.Errorf("decode dashboard item: %w", err)
		}

		items = append(items, item)
	}

	return items, nil
}

func incidentKey(workItemID string) string {
	return "ims:dashboard:incident:" + workItemID
}
