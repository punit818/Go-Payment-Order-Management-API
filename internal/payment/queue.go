package payment

import (
	"context"
	"encoding/json"

	"payment-order-api/internal/model"

	"github.com/redis/go-redis/v9"
)

const QueueName = "payment_jobs"

type Queue struct {
	client *redis.Client
}

type Pusher interface {
	Push(ctx context.Context, job model.PaymentJob) error
}

func NewQueue(client *redis.Client) *Queue {
	return &Queue{client: client}
}

func NewRedis(addr, password string, db int) *redis.Client {
	return redis.NewClient(&redis.Options{Addr: addr, Password: password, DB: db})
}

func (q *Queue) Push(ctx context.Context, job model.PaymentJob) error {
	payload, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return q.client.LPush(ctx, QueueName, payload).Err()
}

func DecodeJob(raw string) (model.PaymentJob, error) {
	var job model.PaymentJob
	err := json.Unmarshal([]byte(raw), &job)
	return job, err
}
