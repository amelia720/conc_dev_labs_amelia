# Semaphore

This lab uses a buffered channel as a semaphore to limit how many tasks run at once.

In my code, I use a buffered channel as a semaphore with five slots. I start 20 tasks, but each task has to get a slot before running. If all five slots are in use, the next task waits.

## Run
From the main project folder, run:

`go run ./semaphore`