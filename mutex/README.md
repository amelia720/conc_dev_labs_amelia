# Mutex

This lab uses a mutex so goroutines can safely change the same counter.

In my code, the loop in `main` starts 10 goroutines. Each goroutine adds 1 to the counter 1,000 times. It locks the mutex before changing the counter and unlocks it afterwards. The final total is `10000`.

## Run
From the main project folder, run:

`go run ./mutex`