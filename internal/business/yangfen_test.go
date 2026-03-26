package business

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/armylong/trae-llm-testing-dogfood-2-210/internal/common/webcache"
)

func TestTransfer_ConcurrentSafety(t *testing.T) {
	ctx := context.Background()
	fromUid := "test_concurrent_from"
	toUid1 := "test_concurrent_to1"
	toUid2 := "test_concurrent_to2"

	webcache.RedisClient.Del(ctx, "yangfen:balance:"+fromUid)
	webcache.RedisClient.Del(ctx, "yangfen:balance:"+toUid1)
	webcache.RedisClient.Del(ctx, "yangfen:balance:"+toUid2)
	webcache.RedisClient.Del(ctx, "yangfen:transactions:"+fromUid)
	webcache.RedisClient.Del(ctx, "yangfen:transactions:"+toUid1)
	webcache.RedisClient.Del(ctx, "yangfen:transactions:"+toUid2)

	err := YangfenBusiness.Recharge(ctx, fromUid, 100, 86400)
	if err != nil {
		t.Fatalf("充值失败: %v", err)
	}

	var wg sync.WaitGroup
	var successCount int
	var mu sync.Mutex

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			var toUid string
			if idx == 0 {
				toUid = toUid1
			} else {
				toUid = toUid2
			}
			err := YangfenBusiness.Transfer(ctx, fromUid, toUid, 80)
			if err == nil {
				mu.Lock()
				successCount++
				mu.Unlock()
			} else {
				t.Logf("转账 %d 失败(预期): %v", idx, err)
			}
		}(i)
	}

	wg.Wait()

	if successCount > 1 {
		t.Errorf("并发转账成功次数 %d > 1，存在超支问题", successCount)
	}

	finalBalance, _ := YangfenBusiness.GetBalance(ctx, fromUid)
	if finalBalance < 0 {
		t.Errorf("最终余额 %d < 0，余额为负数", finalBalance)
	}

	fmt.Printf("测试通过: 成功转账次数=%d, 最终余额=%d\n", successCount, finalBalance)
}

func TestConsume_ConcurrentSafety(t *testing.T) {
	ctx := context.Background()
	uid := "test_concurrent_consume"

	webcache.RedisClient.Del(ctx, "yangfen:balance:"+uid)
	webcache.RedisClient.Del(ctx, "yangfen:transactions:"+uid)

	err := YangfenBusiness.Recharge(ctx, uid, 100, 86400)
	if err != nil {
		t.Fatalf("充值失败: %v", err)
	}

	var wg sync.WaitGroup
	var successCount int
	var mu sync.Mutex

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			err := YangfenBusiness.Consume(ctx, uid, 60)
			if err == nil {
				mu.Lock()
				successCount++
				mu.Unlock()
			} else {
				t.Logf("消费 %d 失败(预期): %v", idx, err)
			}
		}(i)
	}

	wg.Wait()

	if successCount > 1 {
		t.Errorf("并发消费成功次数 %d > 1，存在超支问题", successCount)
	}

	finalBalance, _ := YangfenBusiness.GetBalance(ctx, uid)
	if finalBalance < 0 {
		t.Errorf("最终余额 %d < 0，余额为负数", finalBalance)
	}

	fmt.Printf("测试通过: 成功消费次数=%d, 最终余额=%d\n", successCount, finalBalance)
}
