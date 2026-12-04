# Barrier Struct

This lab puts the barrier information in a struct.

In my code, `main` starts five goroutines. Each waits for a random amount of time, prints Part A, and calls the barrier's `wait` method. The first goroutines wait at the barrier. When the fifth arrives, they can all continue to Part B.

## Run

From the main project folder, run:

`go run ./barrierStruct`