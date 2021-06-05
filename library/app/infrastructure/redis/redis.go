package redis

import (
	"encoding/json"
	"github.com/go-redis/redis/v7"
	"time"
)

const Nil = redis.Nil

// Client which can be used as a queue.adapter
type Client struct {
	*redis.Client
}

func NewClient(c Config) (*Client, error) {
	var cli *redis.Client
	if c.SentinelAddrs != nil {
		cli = redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName:         c.SentinelConfig.MasterName,
			SentinelAddrs:      c.SentinelConfig.SentinelAddrs,
			SentinelPassword:   c.SentinelPassword,
			Password:           c.Password,
			DB:                 c.Database,
			MinIdleConns:       5,
			MaxConnAge:         time.Second * 1800,
			IdleTimeout:        time.Second * 20,
			IdleCheckFrequency: time.Second * 5,
			MaxRetries:         3,
		})
	} else {
		opts := &redis.Options{
			Addr:               c.Address,
			Password:           c.Password,
			DB:                 c.Database,
			MinIdleConns:       5,
			MaxConnAge:         time.Second * 1800,
			IdleTimeout:        time.Second * 20,
			IdleCheckFrequency: time.Second * 5,
			MaxRetries:         3,
		}
		cli = redis.NewClient(opts)
	}

	err := cli.Ping().Err()
	return &Client{cli}, err
}

func (c *Client) Push(key string, value interface{}) (int64, error) {
	s, err := json.Marshal(value)
	if err == nil {
		value = s
	}
	return c.Client.LPush(key, value).Result()
}

func (c *Client) Pop(key string, value interface{}, timeout time.Duration) error {
	s, err := c.Client.BRPop(timeout, key).Result()
	if err != nil {
		return err
	}

	if _, ok := value.(string); ok {
		value = s[1]
		return nil
	}
	err = json.Unmarshal([]byte(s[1]), &value)
	return err
}
