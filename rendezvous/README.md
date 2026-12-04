# Rendezvous

This lab uses two channels to make goroutines wait for each other.

In my code, `main` starts five goroutines. After printing Part A, each goroutine sends a signal on `aArrived` to tell `main` it is done. It then waits for a signal on `bArrived`. After `main` receives all five `aArrived` signals, it sends a `bArrived` signal to each goroutine so they can continue to Part B.

## Run
From the main project folder, run:

`go run ./rendezvous`