package main

/*
#include <stdint.h>

#if defined(_WIN32)
#include <windows.h>
static uint64_t getThreadID(void) {
	return (uint64_t)GetCurrentThreadId();
}
#elif defined(__APPLE__)
#include <pthread.h>
static uint64_t getThreadID(void) {
	uint64_t id;
	pthread_threadid_np(NULL, &id);
	return id;
}
#else
#include <unistd.h>
#include <sys/syscall.h>
static uint64_t getThreadID(void) {
	return (uint64_t)syscall(SYS_gettid);
}
#endif
*/
import "C"

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func say(s string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	for i := 0; i < 5; i++ {
		fmt.Printf("%s - Thread ID: %d\n", s, uint64(C.getThreadID()))
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		say("world")
	}()

	say("hello")
	wg.Wait()
}
