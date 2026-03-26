package business

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

// 测试并发转账场景：用户A仅有100积分，同时向用户B、用户C各转账80积分
// 预期结果：只能成功一笔转账，另一笔应因余额不足而失败
func TestTransferConcurrency(t *testing.T) {
	ctx := context.Background()
	fromUid := "user_concurrent_A"
	toUid1 := "user_concurrent_B"
	toUid2 := "user_concurrent_C"

	// 清除测试数据
	YangfenBusiness.ClearData(ctx, fromUid)
	YangfenBusiness.ClearData(ctx, toUid1)
	YangfenBusiness.ClearData(ctx, toUid2)

	// 给用户A充值100积分
	err := YangfenBusiness.Recharge(ctx, fromUid, 100, 3600)
	if err != nil {
		t.Fatalf("充值失败: %v", err)
	}

	balance, _ := YangfenBusiness.GetBalance(ctx, fromUid)
	fmt.Printf("初始余额: %d\n", balance)

	// 使用WaitGroup等待所有goroutine完成
	var wg sync.WaitGroup
	var successCount int
	var failCount int
	var mu sync.Mutex

	// 启动两个并发转账请求
	transferAmount := 80

	// 第一次转账：给userB
	wg.Add(1)
	go func() {
		defer wg.Done()
		err := YangfenBusiness.Transfer(ctx, fromUid, toUid1, transferAmount)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			fmt.Printf("转账给%s失败: %v\n", toUid1, err)
			failCount++
		} else {
			fmt.Printf("转账给%s成功\n", toUid1)
			successCount++
		}
	}()

	// 第二次转账：给userC
	wg.Add(1)
	go func() {
		defer wg.Done()
		err := YangfenBusiness.Transfer(ctx, fromUid, toUid2, transferAmount)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			fmt.Printf("转账给%s失败: %v\n", toUid2, err)
			failCount++
		} else {
			fmt.Printf("转账给%s成功\n", toUid2)
			successCount++
		}
	}()

	// 等待所有转账完成
	wg.Wait()

	// 检查最终余额
	finalBalance, _ := YangfenBusiness.GetBalance(ctx, fromUid)
	fmt.Printf("最终余额: %d\n", finalBalance)
	fmt.Printf("成功转账次数: %d, 失败次数: %d\n", successCount, failCount)

	// 验证结果
	// 由于每笔转账80，初始100，只能成功一笔
	if successCount > 1 {
		t.Errorf("并发转账控制失败：成功了%d次，预期最多成功1次", successCount)
	}

	if finalBalance < 0 {
		t.Errorf("并发转账导致余额为负：%d", finalBalance)
	}

	if finalBalance > 20 { // 100 - 80 = 20
		t.Errorf("余额异常：%d，预期应小于等于20", finalBalance)
	}

	// 清除测试数据
	YangfenBusiness.ClearData(ctx, fromUid)
	YangfenBusiness.ClearData(ctx, toUid1)
	YangfenBusiness.ClearData(ctx, toUid2)
}

// 测试三线程并发转账，模拟更极端的竞态条件
func TestMultiTransferConcurrency(t *testing.T) {
	ctx := context.Background()
	fromUid := "user_multi_A"
	toUidPrefix := "user_multi_to_"

	// 清除测试数据
	YangfenBusiness.ClearData(ctx, fromUid)
	for i := 0; i < 5; i++ {
		YangfenBusiness.ClearData(ctx, fmt.Sprintf("%s%d", toUidPrefix, i))
	}

	// 给用户A充值100积分
	err := YangfenBusiness.Recharge(ctx, fromUid, 100, 3600)
	if err != nil {
		t.Fatalf("充值失败: %v", err)
	}

	balance, _ := YangfenBusiness.GetBalance(ctx, fromUid)
	fmt.Printf("初始余额: %d\n", balance)

	// 使用WaitGroup等待所有goroutine完成
	var wg sync.WaitGroup
	var successCount int
	var failCount int
	var mu sync.Mutex

	// 启动5个并发转账请求，每个转30
	// 100积分最多只能成功3笔（3*30=90，剩余10）
	transferAmount := 30
	concurrentCount := 5

	for i := 0; i < concurrentCount; i++ {
		toUid := fmt.Sprintf("%s%d", toUidPrefix, i)
		wg.Add(1)
		go func(targetUid string) {
			defer wg.Done()
			// 加入微小随机延迟增加竞态条件概率
			time.Sleep(time.Millisecond * time.Duration(1))
			err := YangfenBusiness.Transfer(ctx, fromUid, targetUid, transferAmount)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				fmt.Printf("转账给%s失败: %v\n", targetUid, err)
				failCount++
			} else {
				fmt.Printf("转账给%s成功\n", targetUid)
				successCount++
			}
		}(toUid)
	}

	// 等待所有转账完成
	wg.Wait()

	// 检查最终余额
	finalBalance, _ := YangfenBusiness.GetBalance(ctx, fromUid)
	fmt.Printf("最终余额: %d\n", finalBalance)
	fmt.Printf("成功转账次数: %d, 失败次数: %d\n", successCount, failCount)

	// 验证结果
	if successCount > 3 { // 3*30=90 <=100，4*30=120>100
		t.Errorf("并发转账控制失败：成功了%d次，预期最多成功3次", successCount)
	}

	if finalBalance < 0 {
		t.Errorf("并发转账导致余额为负：%d", finalBalance)
	}

	if finalBalance > 100 {
		t.Errorf("余额异常：%d，预期应小于100", finalBalance)
	}

	// 清除测试数据
	YangfenBusiness.ClearData(ctx, fromUid)
	for i := 0; i < 5; i++ {
		YangfenBusiness.ClearData(ctx, fmt.Sprintf("%s%d", toUidPrefix, i))
	}
}

// 测试正常单线程转账功能，确保修复不影响原有功能
func TestNormalTransfer(t *testing.T) {
	ctx := context.Background()
	fromUid := "user_normal_A"
	toUid := "user_normal_B"

	// 清除测试数据
	YangfenBusiness.ClearData(ctx, fromUid)
	YangfenBusiness.ClearData(ctx, toUid)

	// 给用户A充值100积分
	err := YangfenBusiness.Recharge(ctx, fromUid, 100, 3600)
	if err != nil {
		t.Fatalf("充值失败: %v", err)
	}

	// 测试正常转账（余额足够）
	err = YangfenBusiness.Transfer(ctx, fromUid, toUid, 50)
	if err != nil {
		t.Errorf("正常转账失败: %v", err)
	}

	fromBalance, _ := YangfenBusiness.GetBalance(ctx, fromUid)
	toBalance, _ := YangfenBusiness.GetBalance(ctx, toUid)

	if fromBalance != 50 {
		t.Errorf("转出账户余额错误: 预期50，实际%d", fromBalance)
	}

	if toBalance != 50 {
		t.Errorf("转入账户余额错误: 预期50，实际%d", toBalance)
	}

	// 测试余额不足
	err = YangfenBusiness.Transfer(ctx, fromUid, toUid, 100)
	if err == nil {
		t.Errorf("余额不足时转账应该失败，但实际成功了")
	}

	// 清除测试数据
	YangfenBusiness.ClearData(ctx, fromUid)
	YangfenBusiness.ClearData(ctx, toUid)
}

// 测试消费接口的并发安全性
func TestConsumeConcurrency(t *testing.T) {
	ctx := context.Background()
	uid := "user_consume_A"

	// 清除测试数据
	YangfenBusiness.ClearData(ctx, uid)

	// 给用户充值100积分
	err := YangfenBusiness.Recharge(ctx, uid, 100, 3600)
	if err != nil {
		t.Fatalf("充值失败: %v", err)
	}

	balance, _ := YangfenBusiness.GetBalance(ctx, uid)
	fmt.Printf("初始余额: %d\n", balance)

	// 使用WaitGroup等待所有goroutine完成
	var wg sync.WaitGroup
	var successCount int
	var failCount int
	var mu sync.Mutex

	// 启动5个并发消费请求，每个消费30
	consumeAmount := 30
	concurrentCount := 5

	for i := 0; i < concurrentCount; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			err := YangfenBusiness.Consume(ctx, uid, consumeAmount)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				fmt.Printf("消费%d失败: %v\n", index, err)
				failCount++
			} else {
				fmt.Printf("消费%d成功\n", index)
				successCount++
			}
		}(i)
	}

	// 等待所有消费完成
	wg.Wait()

	// 检查最终余额
	finalBalance, _ := YangfenBusiness.GetBalance(ctx, uid)
	fmt.Printf("最终余额: %d\n", finalBalance)
	fmt.Printf("成功消费次数: %d, 失败次数: %d\n", successCount, failCount)

	// 验证结果
	if successCount > 3 { // 3*30=90 <=100，4*30=120>100
		t.Errorf("并发消费控制失败：成功了%d次，预期最多成功3次", successCount)
	}

	if finalBalance < 0 {
		t.Errorf("并发消费导致余额为负：%d", finalBalance)
	}

	// 清除测试数据
	YangfenBusiness.ClearData(ctx, uid)
}
