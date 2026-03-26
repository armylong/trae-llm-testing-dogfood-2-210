package business

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestYangfenBusiness_TransferConcurrency(t *testing.T) {
	ctx := context.Background()
	userA := "test_user_a"
	userB := "test_user_b"
	userC := "test_user_c"

	YangfenBusiness.ClearData(ctx, userA)
	YangfenBusiness.ClearData(ctx, userB)
	YangfenBusiness.ClearData(ctx, userC)

	YangfenBusiness.Recharge(ctx, userA, 100, 3600)

	var wg sync.WaitGroup
	errors := make([]error, 0)
	var mu sync.Mutex

	wg.Add(2)
	go func() {
		defer wg.Done()
		err := YangfenBusiness.Transfer(ctx, userA, userB, 80)
		mu.Lock()
		errors = append(errors, err)
		mu.Unlock()
	}()

	go func() {
		defer wg.Done()
		time.Sleep(10 * time.Millisecond)
		err := YangfenBusiness.Transfer(ctx, userA, userC, 80)
		mu.Lock()
		errors = append(errors, err)
		mu.Unlock()
	}()

	wg.Wait()

	successCount := 0
	for _, err := range errors {
		if err == nil {
			successCount++
		}
	}

	if successCount > 1 {
		t.Errorf("Concurrent transfer should allow only 1 success, got %d", successCount)
	}

	balanceA, _ := YangfenBusiness.GetBalance(ctx, userA)
	if balanceA < 0 {
		t.Errorf("UserA balance should not be negative, got %d", balanceA)
	}

	fmt.Printf("UserA final balance: %d\n", balanceA)
	fmt.Printf("Success count: %d\n", successCount)

	YangfenBusiness.ClearData(ctx, userA)
	YangfenBusiness.ClearData(ctx, userB)
	YangfenBusiness.ClearData(ctx, userC)
	fmt.Println("TestYangfenBusiness_TransferConcurrency passed")
}

func TestYangfenBusiness_TransferNormal(t *testing.T) {
	ctx := context.Background()
	userA := "test_normal_a"
	userB := "test_normal_b"

	YangfenBusiness.ClearData(ctx, userA)
	YangfenBusiness.ClearData(ctx, userB)

	YangfenBusiness.Recharge(ctx, userA, 100, 3600)

	err := YangfenBusiness.Transfer(ctx, userA, userB, 50)
	if err != nil {
		t.Errorf("Normal transfer should succeed: %v", err)
	}

	balanceA, _ := YangfenBusiness.GetBalance(ctx, userA)
	balanceB, _ := YangfenBusiness.GetBalance(ctx, userB)

	if balanceA != 50 {
		t.Errorf("UserA balance should be 50, got %d", balanceA)
	}
	if balanceB != 50 {
		t.Errorf("UserB balance should be 50, got %d", balanceB)
	}

	YangfenBusiness.ClearData(ctx, userA)
	YangfenBusiness.ClearData(ctx, userB)
	fmt.Println("TestYangfenBusiness_TransferNormal passed")
}

func TestYangfenBusiness_TransferInsufficientBalance(t *testing.T) {
	ctx := context.Background()
	userA := "test_insufficient_a"
	userB := "test_insufficient_b"

	YangfenBusiness.ClearData(ctx, userA)
	YangfenBusiness.ClearData(ctx, userB)

	YangfenBusiness.Recharge(ctx, userA, 50, 3600)

	err := YangfenBusiness.Transfer(ctx, userA, userB, 100)
	if err == nil {
		t.Errorf("Transfer with insufficient balance should fail")
	}

	balanceA, _ := YangfenBusiness.GetBalance(ctx, userA)
	if balanceA != 50 {
		t.Errorf("UserA balance should still be 50, got %d", balanceA)
	}

	YangfenBusiness.ClearData(ctx, userA)
	YangfenBusiness.ClearData(ctx, userB)
	fmt.Println("TestYangfenBusiness_TransferInsufficientBalance passed")
}
