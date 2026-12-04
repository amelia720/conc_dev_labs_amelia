# Dining Philosophers

This lab shows five philosophers sharing forks.

In my code, each philosopher keeps thinking, picking up two forks, eating, and putting the forks back. Channels represent the forks, so only one philosopher can use each fork at a time. Philosopher 0 picks up the forks in a different order from the others. This helps stop the philosophers from getting stuck waiting for forks.

## Run

From the main project folder, run:

`go run ./DiningPhilosophers`

The program keeps running. Stop it with **Control+C**.