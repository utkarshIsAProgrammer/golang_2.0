package booking

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const defaultHoldTTL = 2 * time.Minute

type RedisStore struct {
	rdb     redis.UniversalClient
	holdTTL time.Duration
}

func NewRedisStore(rdb redis.UniversalClient) *RedisStore {
	return &RedisStore{rdb: rdb, holdTTL: defaultHoldTTL}
}

func seatKey(movieID, seatID string) string { return fmt.Sprintf("cinego:seat:%s:%s", movieID, seatID) }
func sessionKey(id string) string           { return "cinego:session:" + id }

// Both records are changed in one Redis script. SET NX makes the seat the
// serialization point, so concurrent application instances have one winner.
var holdScript = redis.NewScript(`
if redis.call('EXISTS', KEYS[1]) == 1 then return 0 end
redis.call('SET', KEYS[1], ARGV[1], 'PX', ARGV[3])
redis.call('SET', KEYS[2], KEYS[1], 'PX', ARGV[3])
return 1
`)

var confirmScript = redis.NewScript(`
local key = redis.call('GET', KEYS[1])
if not key then return -1 end
local raw = redis.call('GET', key)
if not raw then return -1 end
local b = cjson.decode(raw)
if b.user_id ~= ARGV[1] then return -2 end
if b.status == 'confirmed' then return raw end
b.status = 'confirmed'
b.expires_at = cjson.null
local updated = cjson.encode(b)
redis.call('SET', key, updated)
redis.call('PERSIST', KEYS[1])
return updated
`)

var releaseScript = redis.NewScript(`
local key = redis.call('GET', KEYS[1])
if not key then return -1 end
local raw = redis.call('GET', key)
if not raw then return -1 end
local b = cjson.decode(raw)
if b.user_id ~= ARGV[1] then return -2 end
if b.status == 'confirmed' then return -3 end
redis.call('DEL', key, KEYS[1])
return 1
`)

func (s *RedisStore) Book(ctx context.Context, b Booking) (Booking, error) {
	b.ID, b.Status = uuid.NewString(), "held"
	b.ExpiresAt = time.Now().Add(s.holdTTL)
	raw, err := json.Marshal(b)
	if err != nil {
		return Booking{}, err
	}
	result, err := holdScript.Run(ctx, s.rdb, []string{seatKey(b.MovieID, b.SeatID), sessionKey(b.ID)}, raw, b.UserID, s.holdTTL.Milliseconds()).Int()
	if err != nil {
		return Booking{}, err
	}
	if result != 1 {
		return Booking{}, ErrSeatAlreadyBooked
	}
	return b, nil
}

func (s *RedisStore) Confirm(ctx context.Context, id, userID string) (Booking, error) {
	result, err := confirmScript.Run(ctx, s.rdb, []string{sessionKey(id)}, userID).Result()
	if err != nil {
		return Booking{}, err
	}
	if code, ok := result.(int64); ok {
		if code == -2 {
			return Booking{}, ErrNotOwner
		}
		return Booking{}, ErrSessionNotFound
	}
	var b Booking
	if err := json.Unmarshal([]byte(result.(string)), &b); err != nil {
		return Booking{}, err
	}
	return b, nil
}

func (s *RedisStore) Release(ctx context.Context, id, userID string) error {
	result, err := releaseScript.Run(ctx, s.rdb, []string{sessionKey(id)}, userID).Int()
	if err != nil {
		return err
	}
	switch result {
	case 1:
		return nil
	case -2:
		return ErrNotOwner
	case -3:
		return ErrAlreadyConfirmed
	default:
		return ErrSessionNotFound
	}
}

func (s *RedisStore) ListBookings(ctx context.Context, movieID string) ([]Booking, error) {
	out := make([]Booking, 0)
	iter := s.rdb.Scan(ctx, 0, "cinego:seat:"+movieID+":*", 200).Iterator()
	for iter.Next(ctx) {
		raw, err := s.rdb.Get(ctx, iter.Val()).Bytes()
		if err == redis.Nil {
			continue
		}
		if err != nil {
			return nil, err
		}
		var b Booking
		if err := json.Unmarshal(raw, &b); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	if err := iter.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
