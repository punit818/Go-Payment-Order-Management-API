package worker

import (
	"context"
	"log"
	"math/rand"
	"time"

	"payment-order-api/internal/model"
	"payment-order-api/internal/payment"
	"payment-order-api/internal/service"

	"github.com/redis/go-redis/v9"
)

type Pool struct {
	client   *redis.Client
	payments *service.PaymentService
	count    int
}

func NewPool(client *redis.Client, payments *service.PaymentService, count int) *Pool {
	return &Pool{client: client, payments: payments, count: count}
}

func (p *Pool) Start(ctx context.Context) {
	for i := 1; i <= p.count; i++ {
		go p.worker(ctx, i)
	}
}

func (p *Pool) worker(ctx context.Context, id int) {
	log.Printf("payment worker %d started", id)
	for {
		result, err := p.client.BRPop(ctx, 0, payment.QueueName).Result()
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("worker %d redis pop error: %v", id, err)
			continue
		}
		if len(result) != 2 {
			continue
		}
		job, err := payment.DecodeJob(result[1])
		if err != nil {
			log.Printf("worker %d decode error: %v", id, err)
			continue
		}
		if err := ProcessPayment(ctx, p.payments, job); err != nil {
			log.Printf("worker %d payment error: %v", id, err)
		}
	}
}

func ProcessPayment(ctx context.Context, payments *service.PaymentService, job model.PaymentJob) error {
	time.Sleep(2 * time.Second)
	return payments.Complete(ctx, job, rand.Intn(100) < 80)
}
