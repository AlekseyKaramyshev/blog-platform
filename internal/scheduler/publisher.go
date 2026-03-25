package scheduler

import (
	"context"
	"log"
	"sync"
	"time"

	"blog-platform/internal/service"
)

type PublisherScheduler struct {
	postService *service.PostService
	interval    time.Duration
	workerCount int
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
}

func NewPublisherScheduler(postService *service.PostService, interval time.Duration, workerCount int) *PublisherScheduler {
	ctx, cancel := context.WithCancel(context.Background())
	return &PublisherScheduler{
		postService: postService,
		interval:    interval,
		workerCount: workerCount,
		ctx:         ctx,
		cancel:      cancel,
	}
}

func (s *PublisherScheduler) Start() {
	log.Println("Starting publisher scheduler...")

	ticker := time.NewTicker(s.interval)

	for i := 0; i < s.workerCount; i++ {
		s.wg.Add(1)
		go s.worker(i)
	}

	go func() {
		for {
			select {
			case <-ticker.C:
				s.publishScheduledPosts()
			case <-s.ctx.Done():
				ticker.Stop()
				log.Println("Publisher scheduler stopped")
				return
			}
		}
	}()
}

func (s *PublisherScheduler) Stop() {
	log.Println("Stopping publisher scheduler...")
	s.cancel()
	s.wg.Wait()
	log.Println("Publisher scheduler stopped")
}

func (s *PublisherScheduler) worker(id int) {
	defer s.wg.Done()
	log.Printf("Publisher worker %d started", id)

	for {
		select {
		case <-s.ctx.Done():
			log.Printf("Publisher worker %d stopped", id)
			return
		default:
			time.Sleep(s.interval)
		}
	}
}

func (s *PublisherScheduler) publishScheduledPosts() {
	log.Println("Checking for scheduled posts...")

	if err := s.postService.PublishScheduledPosts(); err != nil {
		log.Printf("Error publishing scheduled posts: %v", err)
	}
}
