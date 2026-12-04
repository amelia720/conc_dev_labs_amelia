# Reader-Writer

This lab uses mutexes to control who can read or change shared data.

In my code, I start five readers. After starting reader 1 and reader 3, I start a writer and pause for one second. This gives the writer time to try to run, but it does not mean the writer runs next. Go chooses which goroutine runs.

Readers can read at the same time. The first reader locks the writer lock, and the last reader unlocks it. A writer waits for the writer lock before changing the data. Then it adds 1 and unlocks the writer lock.

There are two writers, and each adds 1, so the final data value should be `2`. The order of the messages can change each time the program runs.

## Run

From the main project folder, run:

`go run ./Reader-Writer`