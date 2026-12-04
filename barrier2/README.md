# Reusable Barrier

This lab uses a barrier that can be used more than once.

In my code, 10 goroutines use two channels to wait at the barrier. They do this three times. `theChan` lets them continue after Part A. `secondChan` helps get the barrier ready for the next round.
## Run
From the main project folder, run:

`go run ./barrier2`