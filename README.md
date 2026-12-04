# Concurrent Development Labs

## Github Project Link
https://github.com/amelia720/conc_dev_labs_amelia

## How to run

Open the main project folder in terminal, then run one exercise at a time using the commands below.

| Exercise | Description | Command |
| --- | --- | --- |
| 1. Atomic | Uses an atomic variable so 10 goroutines can safely add to the same counter. | `go run ./atomic` |
| 2. Mutex | Uses a mutex so only one goroutine changes the counter at a time. | `go run ./mutex` |
| 3. Barrier | Makes 10 goroutines wait until they have all finished Part A before starting Part B. | `go run ./barrier` |
| 4. Reusable Barrier | Uses an atomic counter and two channels so all goroutines wait for each other. The loop does this three times. | `go run ./barrier2` |
| 5. Barrier Struct | Puts the barrier in a struct so five goroutines wait until all have arrived. | `go run ./barrierStruct` |
| 6. Rendezvous | Uses two channels so `main` waits for all five goroutines to finish Part A before letting them start Part B. | `go run ./rendezvous` |
| 7. Semaphore | Uses a buffered channel so only five of the 20 tasks can run at a time. | `go run ./semaphore` |
| 8. Signalling | Uses an unbuffered channel so two goroutines finish Part A before either starts Part B. | `go run ./signalling` |
| 9. Dining Philosophers | Shows five philosophers sharing forks while they think and eat. | `go run ./DiningPhilosophers` |
| 10. Collatz Conjecture | Uses a semaphore to calculate how many steps numbers 1 to 64 take to reach 1. | `go run ./sem-ex-collatz-conjecture` |
| 11. Producer-Consumer | Uses a channel to send events from a producer to a consumer. | `go run ./Producer-Consumer` |
| 12. Reader-Writer | Lets readers read together but makes writers wait until the readers finish. | `go run ./Reader-Writer` |

## Go Documentation
[View the Go documentation](https://amelia720.github.io/conc_dev_labs_amelia/)

## Credits

Template code by Dr. Joseph Kehoe.
Modified by Amelia Hamulewicz.

I worked with Mark Lambert, Dorian Nowacki and Adam Noonan on some of the exercises. Their help is noted in the code comments.

## Licence

GNU General Public License, version 3.
See the LICENSE file for licence details.
