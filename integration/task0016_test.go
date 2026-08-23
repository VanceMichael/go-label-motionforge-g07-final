package integration_test

import (
	"context"
	"sync"
	"testing"

	"github.com/VanceMichael/go-base-motionforge-g07/internal/domain"
)

func TestTask0016ConcurrentAnnotationClaimHasOneOwner(t *testing.T) {
	e := newEnvironment(t)
	fixture := e.validatedCapture(t)
	batch, _, err := e.annotations.Create(context.Background(), e.steward, fixture.plan.Capture.ID, "task0016-create")
	if err != nil {
		t.Fatal(err)
	}
	second := e.createPrincipal(t, "reviewer-two@motion.test", "Second Reviewer", domain.RoleReviewer)
	start := make(chan struct{})
	errs := make(chan error, 2)
	var wait sync.WaitGroup
	wait.Add(2)
	go func() {
		defer wait.Done()
		<-start
		_, err := e.annotations.Claim(context.Background(), e.reviewer, batch.ID, "task0016-a")
		errs <- err
	}()
	go func() {
		defer wait.Done()
		<-start
		_, err := e.annotations.Claim(context.Background(), second, batch.ID, "task0016-b")
		errs <- err
	}()
	close(start)
	wait.Wait()
	close(errs)
	successes := 0
	for err := range errs {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent claim produced %d owners", successes)
	}
	claimed, _, err := e.annotations.Get(context.Background(), e.reviewer, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if claimed.Status != domain.AnnotationClaimed || claimed.Owner == "" {
		t.Fatalf("invalid final claim state: %+v", claimed)
	}
}
