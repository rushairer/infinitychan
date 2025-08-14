package infinitychan_test

import (
	"log"
	"sync"
	"testing"
	"time"

	"github.com/rushairer/infinitychan"
)

func TestInfinityChan(t *testing.T) {
	chIn, chOut := infinitychan.MakeInfinityChan()
	lastValue := -1
	go func() {
		for v := range chOut {
			vi := v.(int)
			if vi != lastValue+1 {
				log.Println("read:", vi, "lastValue:", lastValue)
			}
			lastValue = vi
		}
	}()
	for i := 0; i < 1000; i++ {
		chIn <- i
	}
	close(chIn)
	time.Sleep(time.Second * 3)
	if lastValue != 999 {
		t.Error("lastValue != 999")
	}
}
func TestInfinityChanBasic(t *testing.T) {
	chIn, chOut := infinitychan.MakeInfinityChan()

	// 测试基本发送接收
	go func() {
		chIn <- 1
		chIn <- 2
		close(chIn)
	}()

	var results []int
	for v := range chOut {
		results = append(results, v.(int))
	}

	if len(results) != 2 || results[0] != 1 || results[1] != 2 {
		t.Errorf("expected [1 2], got %v", results)
	}
}

func TestInfinityChanConcurrent(t *testing.T) {
	chIn, chOut := infinitychan.MakeInfinityChan()
	var wg sync.WaitGroup
	const count = 1000

	// 并发写入
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < count; i++ {
			chIn <- i
		}
	}()

	// 并发读取
	wg.Add(1)
	go func() {
		defer wg.Done()
		last := -1
		for i := 0; i < count; i++ {
			v := <-chOut
			vi := v.(int)
			if vi != last+1 {
				t.Errorf("out of order: got %d, expected %d", vi, last+1)
			}
			last = vi
		}
	}()

	wg.Wait()
}

func BenchmarkInfinityChanWrite(b *testing.B) {
	chIn, _ := infinitychan.MakeInfinityChan()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		chIn <- i
	}
}

func BenchmarkInfinityChanRead(b *testing.B) {
	chIn, chOut := infinitychan.MakeInfinityChan()
	go func() {
		for i := 0; i < b.N; i++ {
			chIn <- i
		}
	}()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		<-chOut
	}
}

func BenchmarkInfinityChanParallel(b *testing.B) {
	chIn, chOut := infinitychan.MakeInfinityChan()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			chIn <- 1
			<-chOut
		}
	})
}
