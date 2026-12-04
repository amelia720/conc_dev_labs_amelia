# Barrier

This lab uses a barrier to make goroutines wait for each other.

In my code, `main` starts 10 goroutines. Each one prints Part A and waits at the barrier. A counter tracks how many have arrived. When all 10 have arrived, they can continue to Part B.

## Run
From the main project folder, run:

`go run ./barrier`