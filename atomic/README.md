# Atomic Counter

This lab uses an atomic variable to let several goroutines safely increase the same counter.

In my code, the first loop starts 10 goroutines. Each goroutine runs another loop 1,000 times and adds 1 to the total each time. The atomic variable lets them safely share the counter. The final total is 10,000.

## Run
From the main project folder, run:

`go run ./atomic`

Ten goroutines each add 1,000 to the counter. The final total should be `10000`.