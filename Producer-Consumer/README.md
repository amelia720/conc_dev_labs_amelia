# Producer-Consumer

This lab uses a channel to pass events from a producer to a consumer.

In my code, the producer sends the numbers 0 to 9 into the channel, then closes it. The consumer reads and prints the numbers until the channel is closed.

## Run
From the main project folder, run:

`go run ./Producer-Consumer`