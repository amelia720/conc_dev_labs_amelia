# Collatz Steps

This lab counts how many steps numbers take to reach 1.

In my code, goroutines calculate the steps for numbers 1 to 64. A semaphore limits how many calculations run at the same time.

For an even number, the program divides it by 2. For an odd number, it multiplies it by 3 and adds 1. It repeats these steps until the number reaches 1.

## Run
From the main project folder, run:

`go run ./sem-ex-collatz-conjecture`